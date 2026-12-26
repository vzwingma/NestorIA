// Package jeton émet et vérifie les jetons d'identité du hub au format de
// l'ADR-0005 : JWT (JWS compact) signé Ed25519, `alg: EdDSA` seul accepté,
// `kid` obligatoire (E01-REQ-07, INV-3).
//
// Story 1.1 : clé, émission par commande et vérification. Le registre des
// appareils, l'appairage, le renouvellement, le rejeu et la révocation
// arrivent en E05.
package jeton

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Durée de validité d'un jeton d'appareil (ADR-0005).
const Validite = 90 * 24 * time.Hour

// toleranceHorloge : retard admis de l'horloge du Raspberry Pi (sans pile)
// sur l'émission d'un jeton ; l'expiration reste stricte (E01-REQ-62, AD-16).
const toleranceHorloge = 5 * time.Minute

// Types de jeton : un type n'est jamais accepté à la place d'un autre.
const (
	// TypeAppareil : téléphone appairé.
	TypeAppareil = "appareil"
	// TypeInvitation : code du QR code d'un invité, à usage unique (E07 AD-2).
	TypeInvitation = "invitation"
	// TypePass : accès d'un invité, par AWS seulement (E07 AD-2).
	TypePass = "invite"
	// TypeAppairage : code d'appairage d'un téléphone, à usage unique (E05 AD-50).
	TypeAppairage = "appairage"
	// TypeTelephone : jeton d'un téléphone inscrit au registre (E05 AD-51).
	TypeTelephone = "telephone"
	// TypeAssociation : ticket qui associe un compte Google, à usage unique (E05 AD-55).
	TypeAssociation = "association"
)

// Rôles reconnus.
const (
	RoleAdmin       = "admin"
	RoleUtilisateur = "utilisateur"
	RoleInvite      = "invite"
)

func roleConnu(r string) bool {
	return r == RoleAdmin || r == RoleUtilisateur || r == RoleInvite
}

// Revendications d'un jeton d'appareil. Ni nom, ni numéro, ni adresse MAC.
type Revendications struct {
	Type       string `json:"typ"`
	Role       string `json:"role"`
	Appareil   string `json:"app,omitempty"`
	Generation int    `json:"gen,omitempty"`
	jwt.RegisteredClaims
}

// Cle est la clé Ed25519 du hub et son identifiant.
type Cle struct {
	Privee   ed25519.PrivateKey
	Publique ed25519.PublicKey
	KID      string
}

// KIDDe calcule l'identifiant d'une clé publique : empreinte SHA-256 tronquée.
func KIDDe(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return base64.RawURLEncoding.EncodeToString(h[:12])
}

// Generer crée une clé et l'écrit au format PEM PKCS#8, lisible par le seul
// propriétaire (0600). Refuse d'écraser un fichier existant.
func Generer(chemin string) (*Cle, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	err = poser(chemin, func(w io.Writer) error {
		return pem.Encode(w, &pem.Block{Type: "PRIVATE KEY", Bytes: der})
	})
	if err != nil {
		return nil, err
	}
	return &Cle{Privee: priv, Publique: pub, KID: KIDDe(pub)}, nil
}

// poser écrit un fichier entier ou rien (E01-REQ-66, AD-17) : fichier
// temporaire (0600) du même dossier, synchronisé, puis mis en place par un
// lien, qui échoue si le fichier existe déjà.
func poser(chemin string, ecrire func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(chemin), filepath.Base(chemin)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = ecrire(f)
	if err == nil {
		err = f.Sync()
	}
	if errFermeture := f.Close(); err == nil {
		err = errFermeture
	}
	if err != nil {
		return err
	}
	return os.Link(f.Name(), chemin)
}

// Charger lit la clé du hub. Refuse un fichier lisible par d'autres que son
// propriétaire.
func Charger(chemin string) (*Cle, error) {
	info, err := os.Stat(chemin)
	if err != nil {
		return nil, err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s : permissions %v trop larges (attendu 0600)", chemin, info.Mode().Perm())
	}
	data, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	bloc, _ := pem.Decode(data)
	if bloc == nil || bloc.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("%s : clé PEM PKCS#8 attendue", chemin)
	}
	k, err := x509.ParsePKCS8PrivateKey(bloc.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	priv, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%s : clé Ed25519 attendue", chemin)
	}
	pub := priv.Public().(ed25519.PublicKey)
	return &Cle{Privee: priv, Publique: pub, KID: KIDDe(pub)}, nil
}

// Emetteur émet et vérifie les jetons d'un hub.
type Emetteur struct {
	HubID      string
	Cle        *Cle
	Maintenant func() time.Time
}

func (e *Emetteur) maintenant() time.Time {
	if e.Maintenant != nil {
		return e.Maintenant()
	}
	return time.Now()
}

// Demande d'émission d'un jeton d'appareil.
type Demande struct {
	Sujet    string // identifiant de la personne (Cognito en E05)
	Role     string
	Appareil string
	Validite time.Duration // 0 = Validite
}

// Emettre signe un jeton d'appareil.
func (e *Emetteur) Emettre(d Demande) (string, error) {
	if d.Sujet == "" || d.Appareil == "" {
		return "", errors.New("sujet et appareil obligatoires")
	}
	if !roleConnu(d.Role) {
		return "", fmt.Errorf("rôle %q inconnu (admin, utilisateur ou invite)", d.Role)
	}
	if d.Validite < 0 {
		return "", fmt.Errorf("validité %v négative", d.Validite)
	}
	if d.Validite == 0 {
		d.Validite = Validite
	}
	now := e.maintenant()
	rev := Revendications{
		Type: TypeAppareil, Role: d.Role, Appareil: d.Appareil, Generation: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    e.HubID,
			Subject:   d.Sujet,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(d.Validite)),
		},
	}
	return e.signer(rev)
}

// EmettreInvite signe le code ou le pass d'un invité (E07 AD-2) ; id est
// l'identifiant du code, vide pour un pass.
func (e *Emetteur) EmettreInvite(typ, sujet, id string, fin time.Time) (string, error) {
	return e.signer(Revendications{
		Type: typ, Role: RoleInvite,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: e.HubID, Subject: sujet, ID: id,
			IssuedAt: jwt.NewNumericDate(e.maintenant()), ExpiresAt: jwt.NewNumericDate(fin),
		},
	})
}

// EmettreAppairage signe le code d'appairage du futur appareil id (E05 AD-50).
func (e *Emetteur) EmettreAppairage(sujet, id string, fin time.Time) (string, error) {
	return e.signer(Revendications{
		Type: TypeAppairage, Role: RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: e.HubID, Subject: sujet, ID: id,
			IssuedAt: jwt.NewNumericDate(e.maintenant()), ExpiresAt: jwt.NewNumericDate(fin),
		},
	})
}

// EmettreAssociation signe le ticket id qui associe un compte à sujet (E05
// AD-55). Le ticket ne donne aucun rôle.
func (e *Emetteur) EmettreAssociation(sujet, id string, fin time.Time) (string, error) {
	return e.signer(Revendications{
		Type: TypeAssociation, Role: RoleInvite,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: e.HubID, Subject: sujet, ID: id,
			IssuedAt: jwt.NewNumericDate(e.maintenant()), ExpiresAt: jwt.NewNumericDate(fin),
		},
	})
}

// EmettreTelephone signe le jeton d'un téléphone inscrit (E05 AD-51). Le rôle
// du jeton n'est qu'un plafond : le profil décide (ADR-0021).
func (e *Emetteur) EmettreTelephone(sujet, appareil string, generation int, fin time.Time) (string, error) {
	return e.signer(Revendications{
		Type: TypeTelephone, Role: RoleAdmin, Appareil: appareil, Generation: generation,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: e.HubID, Subject: sujet,
			IssuedAt: jwt.NewNumericDate(e.maintenant()), ExpiresAt: jwt.NewNumericDate(fin),
		},
	})
}

// TypeDe lit le type annoncé par un jeton, sans rien vérifier : il ne sert qu'à
// choisir la vérification, qui contrôle ensuite signature et type.
func TypeDe(brut string) string {
	var annonce struct {
		Type string `json:"typ"`
	}
	parties := strings.Split(brut, ".")
	if len(parties) != 3 {
		return ""
	}
	data, err := base64.RawURLEncoding.DecodeString(parties[1])
	if err != nil || json.Unmarshal(data, &annonce) != nil {
		return ""
	}
	return annonce.Type
}

func (e *Emetteur) signer(rev Revendications) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, rev)
	t.Header["kid"] = e.Cle.KID
	return t.SignedString(e.Cle.Privee)
}

// ErrJeton regroupe les refus de jeton ; le motif détaillé est journalisé,
// jamais renvoyé au client.
var ErrJeton = errors.New("jeton invalide")

// Verifier contrôle un jeton d'appareil.
func (e *Emetteur) Verifier(brut string) (*Revendications, error) {
	rev, err := e.VerifierType(brut, TypeAppareil)
	if err != nil {
		return nil, err
	}
	if rev.Appareil == "" {
		return nil, fmt.Errorf("%w : appareil manquant", ErrJeton)
	}
	return rev, nil
}

// VerifierType contrôle un jeton : algorithme EdDSA seul, kid courant,
// signature, émetteur, type, expiration.
func (e *Emetteur) VerifierType(brut, typ string) (*Revendications, error) {
	rev := &Revendications{}
	_, err := jwt.ParseWithClaims(brut, rev, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodEdDSA.Alg() {
			return nil, fmt.Errorf("algorithme %q refusé", t.Method.Alg())
		}
		kid, _ := t.Header["kid"].(string)
		if kid != e.Cle.KID {
			return nil, fmt.Errorf("kid %q inconnu", kid)
		}
		return e.Cle.Publique, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(e.HubID),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(e.maintenant),
	)
	if err != nil {
		return nil, fmt.Errorf("%w : %v", ErrJeton, err)
	}
	// Pas de jwt.WithLeeway : il assouplirait aussi l'expiration.
	if rev.IssuedAt != nil && rev.IssuedAt.After(e.maintenant().Add(toleranceHorloge)) {
		return nil, fmt.Errorf("%w : émis dans le futur", ErrJeton)
	}
	if rev.Type != typ {
		return nil, fmt.Errorf("%w : type %q refusé", ErrJeton, rev.Type)
	}
	if rev.Subject == "" {
		return nil, fmt.Errorf("%w : sujet manquant", ErrJeton)
	}
	if !roleConnu(rev.Role) {
		return nil, fmt.Errorf("%w : rôle %q refusé", ErrJeton, rev.Role)
	}
	return rev, nil
}
