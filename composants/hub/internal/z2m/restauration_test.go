package z2m

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E01-REQ-23, AD-27 : état et niveau mémorisé repris au démarrage.
func TestRestaurer(t *testing.T) {
	a := nouvelAdaptateur(time.Second, []modele.Equipement{{ID: "a", Adresse: "lampe"}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := time.Now()
	a.restaurer(map[string]modele.Instantane{"a": {Etat: modele.Etat{modele.Niveau: 40}, MisAJour: h}, "inconnu": {}})
	i := a.Etat("a")
	if i.Etat[modele.Niveau] != 40 || !i.MisAJour.Equal(h) {
		t.Fatalf("%+v", i)
	}
}
