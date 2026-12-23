package alertes

import (
	"log/slog"
	"strings"
	"testing"
)

// E01-REQ-24 : une seule alerte par condition, résolue quand elle disparaît.
func TestUneAlerteParCondition(t *testing.T) {
	r := Nouveau(nil)
	n := 0
	r.AChaqueChangement(func() { n++ })
	c := &Cible{Genre: GenreMesure, ID: "freebox"}
	r.Ouvrir(InternetCoupe, c, "coupée")
	r.Ouvrir(InternetCoupe, c, "coupée")
	if len(r.Lister(Ouverte, 10)) != 1 || n != 1 {
		t.Fatalf("doublon : %v", r.Toutes())
	}
	r.Resoudre(InternetCoupe, c)
	r.Resoudre(InternetCoupe, c)
	a := r.Toutes()
	if len(a) != 1 || a[0].Etat != Resolue || a[0].ResolueLe == nil || n != 2 {
		t.Fatalf("résolution : %v", a)
	}
}

func TestElagage(t *testing.T) {
	r := Nouveau(nil)
	for range resoluesGardees + 5 {
		r.Ouvrir(FreeboxMuette, nil, "x")
		r.Resoudre(FreeboxMuette, nil)
	}
	r.Ouvrir(InternetCoupe, nil, "y")
	if got := len(r.Toutes()); got != resoluesGardees+1 {
		t.Fatalf("%d alertes", got)
	}
}

// E01-REQ-82 : ouverture en WARN, rien à la répétition, résolution en INFO ;
// la cible est nommée si le message ne la cite pas.
func TestLogs(t *testing.T) {
	var sortie strings.Builder
	r := Nouveau(nil)
	r.Journaliser(slog.New(slog.NewTextHandler(&sortie, nil)), func(string) string { return "Box Tydom" })
	cible := &Cible{Genre: GenreMesure, ID: "tydom"}
	r.Ouvrir(PasserelleMuette, cible, "La passerelle tydom ne répond plus.")
	r.Ouvrir(PasserelleMuette, cible, "La passerelle tydom ne répond plus.")
	r.RappelerOuvertes()
	r.Resoudre(PasserelleMuette, cible)
	r.Resoudre(PasserelleMuette, cible)
	lignes := strings.Split(strings.TrimSpace(sortie.String()), "\n")
	attendu := []string{
		`level=WARN msg="ouverte : La passerelle tydom ne répond plus. (Box Tydom)"`,
		`level=WARN msg="toujours ouverte : La passerelle tydom ne répond plus. (Box Tydom)"`,
		`level=INFO msg="résolue : La passerelle tydom ne répond plus. (Box Tydom)"`,
	}
	if len(lignes) != len(attendu) {
		t.Fatal(sortie.String())
	}
	for i, l := range lignes {
		if !strings.Contains(l, attendu[i]) {
			t.Errorf("ligne %d : %s", i, l)
		}
	}
}
