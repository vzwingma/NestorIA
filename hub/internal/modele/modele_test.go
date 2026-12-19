package modele

import "testing"

func TestNormaliserValeur(t *testing.T) {
	ok := []struct {
		c Capacite
		v any
	}{{Marche, true}, {Niveau, 0.0}, {Niveau, 100.0}, {Position, 50.0}, {Consigne, 19.5}}
	for _, k := range ok {
		if _, err := NormaliserValeur(k.c, k.v); err != nil {
			t.Errorf("%s=%v refusé : %v", k.c, k.v, err)
		}
	}
	ko := []struct {
		c Capacite
		v any
	}{{Marche, "on"}, {Niveau, 101.0}, {Niveau, 12.5}, {Niveau, -1.0}, {Consigne, 40.0}, {Temperature, 20.0}, {Ouverture, true}}
	for _, k := range ko {
		if _, err := NormaliserValeur(k.c, k.v); err == nil {
			t.Errorf("%s=%v accepté", k.c, k.v)
		}
	}
}

func TestCapacitesParType(t *testing.T) {
	for _, ty := range []Type{Lumiere, Prise, CapteurClimat, CapteurOuverture} {
		c, err := CapacitesDe(ty)
		if err != nil || len(c) == 0 {
			t.Errorf("%s : %v %v", ty, c, err)
		}
		for _, k := range c {
			if !k.Connue() {
				t.Errorf("%s : capacité %s hors des capacités communes", ty, k)
			}
		}
	}
	if _, err := CapacitesDe("volet"); err == nil {
		t.Error("type inconnu accepté")
	}
}
