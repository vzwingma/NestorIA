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
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Durée de validité d'un jeton d'appareil (ADR-0005).
const Validite = 90 * 24 * time.Hour

// TypeAppareil est le type de jeton d'un téléphone appairé.
const TypeAppareil = "appareil"

// Rôles reconnus.
const (
	RoleAdmin  = "admin"
	RoleEnfant = "enfant"
)

// Revendications d'un jeton d'appareil. Ni nom, ni numéro, ni adresse MAC.
type Revendications struct {
	Type       string `json:"typ"`
	Role       string `json:"role"`
	Appareil   string `json:"app"`
	Generation int    `json:"gen"`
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
	f, err := os.OpenFile(chemin, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := pem.Encode(f, &pem.Block{Type: "PRIVATE KEY", Bytes: der}); err != nil {
		return nil, err
	}
	return &Cle{Privee: priv, Publique: pub, KID: KIDDe(pub)}, nil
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
	if d.Role != RoleAdmin && d.Role != RoleEnfant {
		return "", fmt.Errorf("rôle %q inconnu (admin ou enfant)", d.Role)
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
	t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, rev)
	t.Header["kid"] = e.Cle.KID
	return t.SignedString(e.Cle.Privee)
}

// ErrJeton regroupe les refus de jeton ; le motif détaillé est journalisé,
// jamais renvoyé au client.
var ErrJeton = errors.New("jeton invalide")

// Verifier contrôle un jeton : algorithme EdDSA seul, kid courant, signature,
// émetteur, type, expiration.
func (e *Emetteur) Verifier(brut string) (*Revendications, error) {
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
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(e.maintenant),
	)
	if err != nil {
		return nil, fmt.Errorf("%w : %v", ErrJeton, err)
	}
	if rev.Type != TypeAppareil {
		return nil, fmt.Errorf("%w : type %q refusé", ErrJeton, rev.Type)
	}
	if rev.Subject == "" || rev.Appareil == "" {
		return nil, fmt.Errorf("%w : sujet ou appareil manquant", ErrJeton)
	}
	if rev.Role != RoleAdmin && rev.Role != RoleEnfant {
		return nil, fmt.Errorf("%w : rôle %q refusé", ErrJeton, rev.Role)
	}
	return rev, nil
}
