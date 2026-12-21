package etats

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var muet = slog.New(slog.NewTextHandler(io.Discard, nil))

// E01-REQ-23 : l'état relu garde le niveau mémorisé en entier.
func TestRelecture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "etats.json")
	Ouvrir(chemin, muet).Modifier(func(c *Contenu) {
		c.Presence.Valeur = "absents"
		c.Equipements["a"] = Equipement{Etat: modele.Etat{modele.Niveau: 40, modele.Marche: false}}
	})
	Ouvrir(chemin, muet).Lire(func(c *Contenu) {
		if c.Presence.Valeur != "absents" || c.Equipements["a"].Etat[modele.Niveau] != 40 {
			t.Fatalf("%+v", c)
		}
	})
}

func TestFichierIllisible(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "etats.json")
	if err := os.WriteFile(chemin, []byte("{abîmé"), 0o600); err != nil {
		t.Fatal(err)
	}
	Ouvrir(chemin, muet)
	if _, err := os.Stat(chemin + ".illisible"); err != nil {
		t.Fatal(err)
	}
}
