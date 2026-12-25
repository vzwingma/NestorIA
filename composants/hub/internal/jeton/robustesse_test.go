package jeton

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// E01-REQ-62, AD-16 : 5 minutes de tolérance sur l'émission, aucune sur
// l'expiration.
func TestToleranceHorloge(t *testing.T) {
	e := emetteur(t)
	for _, c := range []struct {
		nom                  string
		emission, expiration time.Duration
		accepte              bool
	}{
		{"émis dans 3 min", 3 * time.Minute, time.Hour, true},
		{"émis dans 10 min", 10 * time.Minute, time.Hour, false},
		{"expiré depuis 1 min", -time.Hour, -time.Minute, false},
	} {
		rev := revOK(e)
		rev.IssuedAt = jwt.NewNumericDate(time.Now().Add(c.emission))
		rev.ExpiresAt = jwt.NewNumericDate(time.Now().Add(c.expiration))
		_, err := e.Verifier(signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, rev))
		if (err == nil) != c.accepte || (err != nil && !errors.Is(err, ErrJeton)) {
			t.Errorf("%s : %v", c.nom, err)
		}
	}
}

// Revue de la story 1.1 : revendications obligatoires.
func TestRevendicationsObligatoires(t *testing.T) {
	e := emetteur(t)
	for nom, modif := range map[string]func(*Revendications){
		"sans sujet":    func(r *Revendications) { r.Subject = "" },
		"sans appareil": func(r *Revendications) { r.Appareil = "" },
		"rôle inconnu":  func(r *Revendications) { r.Role = "enfant" },
	} {
		rev := revOK(e)
		modif(&rev)
		if _, err := e.Verifier(signer(t, jwt.SigningMethodEdDSA, e.Cle.Privee, e.Cle.KID, rev)); !errors.Is(err, ErrJeton) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

// E01-REQ-68.
func TestValiditeNegative(t *testing.T) {
	d := demande
	d.Validite = -time.Hour
	if _, err := emetteur(t).Emettre(d); err == nil {
		t.Fatal("validité négative acceptée")
	}
}

// E01-REQ-66, AD-17 : écriture en échec, aucun fichier laissé ; clé existante
// intacte.
func TestCleAtomique(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "cle.pem")
	panne := errors.New("disque plein")
	err := poser(chemin, func(w io.Writer) error {
		_, _ = w.Write([]byte("-----BEGIN"))
		return panne
	})
	if !errors.Is(err, panne) {
		t.Fatalf("erreur %v", err)
	}
	if l, _ := os.ReadDir(dir); len(l) != 0 {
		t.Fatalf("fichier laissé : %v", l)
	}
	if _, err := Generer(chemin); err != nil {
		t.Fatal(err)
	}
	avant, _ := os.ReadFile(chemin)
	if _, err := Generer(chemin); !errors.Is(err, os.ErrExist) {
		t.Fatalf("clé existante : %v", err)
	}
	apres, _ := os.ReadFile(chemin)
	if l, _ := os.ReadDir(dir); len(l) != 1 || string(avant) != string(apres) {
		t.Fatalf("clé modifiée ou fichier laissé : %v", l)
	}
}
