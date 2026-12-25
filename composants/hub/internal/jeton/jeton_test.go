package jeton

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func emetteur(t *testing.T) *Emetteur {
	t.Helper()
	cle, err := Generer(filepath.Join(t.TempDir(), "cle.pem"))
	if err != nil {
		t.Fatal(err)
	}
	return &Emetteur{HubID: "hub-test", Cle: cle}
}

var demande = Demande{Sujet: "u-1", Role: RoleAdmin, Appareil: "tel-1"}

func TestEmettreVerifier(t *testing.T) {
	e := emetteur(t)
	j, err := e.Emettre(demande)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := e.Verifier(j)
	if err != nil {
		t.Fatal(err)
	}
	if rev.Subject != "u-1" || rev.Role != RoleAdmin || rev.Appareil != "tel-1" || rev.Type != TypeAppareil || rev.Issuer != "hub-test" || rev.Generation != 1 {
		t.Fatalf("revendications %+v", rev)
	}
	if d := rev.ExpiresAt.Sub(rev.IssuedAt.Time); d != Validite {
		t.Fatalf("validité %v", d)
	}
}

func signer(t *testing.T, m jwt.SigningMethod, cle any, kid string, rev Revendications) string {
	t.Helper()
	tok := jwt.NewWithClaims(m, rev)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	s, err := tok.SignedString(cle)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func revOK(e *Emetteur) Revendications {
	now := time.Now()
	return Revendications{Type: TypeAppareil, Role: RoleAdmin, Appareil: "tel-1", Generation: 1,
		RegisteredClaims: jwt.RegisteredClaims{Issuer: e.HubID, Subject: "u-1",
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}
}

// E01-REQ-07, INV-3 : jetons refusés.
func TestJetonsRefuses(t *testing.T) {
	e := emetteur(t)
	_, autrePriv, _ := ed25519.GenerateKey(rand.Reader)

	expire := revOK(e)
	expire.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	sansExp := revOK(e)
	sansExp.ExpiresAt = nil
	autreHub := revOK(e)
	autreHub.Issuer = "autre-hub"
	invite := revOK(e)
	invite.Type = "invite"
	futur := revOK(e)
	futur.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour))

	// alg none : en-tête et corps valides, signature vide.
	none := signer(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, e.Cle.KID, revOK(e))
	// HS256 avec la clé publique comme secret (confusion d'algorithme).
	hs := signer(t, jwt.SigningMethodHS256, []byte(e.Cle.Publique), e.Cle.KID, revOK(e))
	valide, _ := e.Emettre(demande)
	parts := strings.Split(valide, ".")
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sig[0] ^= 1
	altere := parts[0] + "." + parts[1] + "." + base64.RawURLEncoding.EncodeToString(sig)

	cas := map[string]string{
		"vide":               "",
		"illisible":          "abc.def.ghi",
		"alg none":           none,
		"HS256":              hs,
		"kid inconnu":        signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, "inconnu", revOK(e)),
		"sans kid":           signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, "", revOK(e)),
		"autre clé":          signer(t, jwt.SigningMethodEdDSA, autrePriv, e.Cle.KID, revOK(e)),
		"expiré":             signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, expire),
		"sans expiration":    signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, sansExp),
		"autre émetteur":     signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, autreHub),
		"type invité":        signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, invite),
		"émis dans le futur": signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, futur),
		"signature altérée":  altere,
	}
	for nom, j := range cas {
		t.Run(nom, func(t *testing.T) {
			if _, err := e.Verifier(j); !errors.Is(err, ErrJeton) {
				t.Fatalf("jeton accepté ou mauvaise erreur : %v", err)
			}
		})
	}
}

func TestEmettreRefuse(t *testing.T) {
	e := emetteur(t)
	for _, d := range []Demande{{Role: RoleAdmin, Appareil: "a"}, {Sujet: "s", Role: RoleAdmin}, {Sujet: "s", Role: "enfant", Appareil: "a"}} {
		if _, err := e.Emettre(d); err == nil {
			t.Errorf("demande %+v acceptée", d)
		}
	}
}

func TestCleFichier(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "cle.pem")
	c1, err := Generer(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Generer(chemin); err == nil {
		t.Fatal("une clé existante ne doit pas être écrasée")
	}
	c2, err := Charger(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if c1.KID != c2.KID {
		t.Fatal("kid différent après rechargement")
	}
	if err := os.Chmod(chemin, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(chemin); err == nil {
		t.Fatal("clé lisible par tous acceptée")
	}
}

// E07 AD-2 : un code, un pass et un jeton d'appareil ne se remplacent jamais.
func TestTypesJamaisInterchangeables(t *testing.T) {
	e := emetteur(t)
	fin := time.Now().Add(time.Hour)
	code, err := e.EmettreInvite(TypeInvitation, "i-1", "c-1", fin)
	if err != nil {
		t.Fatal(err)
	}
	pass, err := e.EmettreInvite(TypePass, "i-1", "", fin)
	if err != nil {
		t.Fatal(err)
	}
	appareil, err := e.Emettre(demande)
	if err != nil {
		t.Fatal(err)
	}
	jetons := map[string]string{TypeInvitation: code, TypePass: pass, TypeAppareil: appareil}
	for typ, j := range jetons {
		for attendu := range jetons {
			if _, err := e.VerifierType(j, attendu); (err == nil) != (typ == attendu) {
				t.Errorf("%s présenté comme %s : %v", typ, attendu, err)
			}
		}
		if _, err := e.Verifier(j); (err == nil) != (typ == TypeAppareil) {
			t.Errorf("%s accepté comme jeton d'appareil : %v", typ, err)
		}
	}
}
