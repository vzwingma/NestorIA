package alertes

import "testing"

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
