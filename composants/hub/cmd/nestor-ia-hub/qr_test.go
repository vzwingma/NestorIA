package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// E06 AD-5 : avec --qr, le code est dessiné et le jeton n'est pas écrit.
func TestJetonEnQRCode(t *testing.T) {
	donnees := t.TempDir()
	if err := executer([]string{"cle", "generer", "--donnees", donnees}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	var sortie strings.Builder
	args := []string{"jeton", "emettre", "--donnees", filepath.Clean(donnees), "--sujet", "s", "--appareil", "a", "--qr"}
	if err := executer(args, &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if s := sortie.String(); !strings.Contains(s, "█") || strings.Contains(s, "eyJ") {
		t.Fatalf("sortie inattendue : %.200q", s)
	}
}
