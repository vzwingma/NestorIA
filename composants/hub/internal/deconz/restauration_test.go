package deconz

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E01-REQ-23, AD-27 : état repris avec une disponibilité inconnue, deCONZ absent.
func TestRestaurer(t *testing.T) {
	h := time.Now()
	a, err := Nouveau(Options{URL: "http://127.0.0.1:1", Cle: "k",
		Initial: map[string]modele.Instantane{"a": {Etat: modele.Etat{modele.Niveau: 40}, MisAJour: h}}},
		[]modele.Equipement{{ID: "a"}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fermer()
	i := a.Etat("a")
	if i.Etat[modele.Niveau] != 40 || i.Disponibilite != modele.Inconnue || !i.MisAJour.Equal(h) {
		t.Fatalf("%+v", i)
	}
}
