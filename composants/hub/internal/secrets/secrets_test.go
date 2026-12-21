package secrets

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// E01-REQ-16 : le jeton gardé est illisible en clair.
func TestChiffrement(t *testing.T) {
	s, err := Generer()
	if err != nil {
		t.Fatal(err)
	}
	cle, err := Lire(s)
	if err != nil {
		t.Fatal(err)
	}
	chemin := filepath.Join(t.TempDir(), "jeton")
	if err := cle.Ecrire(chemin, []byte("jeton-secret")); err != nil {
		t.Fatal(err)
	}
	brut, _ := os.ReadFile(chemin)
	if bytes.Contains(brut, []byte("jeton-secret")) {
		t.Fatal("jeton lisible en clair")
	}
	info, _ := os.Stat(chemin)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("droits %v", info.Mode().Perm())
	}
	clair, err := cle.Dechiffrer(chemin)
	if err != nil || string(clair) != "jeton-secret" {
		t.Fatalf("%q %v", clair, err)
	}
	autre, _ := Generer()
	cle2, _ := Lire(autre)
	if _, err := cle2.Dechiffrer(chemin); err == nil {
		t.Fatal("déchiffré avec une autre clé")
	}
}

func TestCleInvalide(t *testing.T) {
	if _, err := Lire("courte"); err == nil {
		t.Fatal("clé invalide acceptée")
	}
	if c, err := Lire(""); err != nil || c != nil {
		t.Fatal("clé absente : nil attendu")
	}
}
