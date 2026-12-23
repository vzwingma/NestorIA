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
	}{{Marche, "on"}, {Niveau, 101.0}, {Niveau, 12.5}, {Niveau, -1.0}, {Consigne, 40.0}, {Consigne, 9.5}, {Temperature, 20.0}, {Humidite, 50.0}, {Ouvert, 1.0}, {Position, 100.5}, {Consigne, 19.3}}
	for _, k := range ko {
		if _, err := NormaliserValeur(k.c, k.v); err == nil {
			t.Errorf("%s=%v accepté", k.c, k.v)
		}
	}
}

func TestCapacitesParType(t *testing.T) {
	for _, ty := range TypesConnus {
		c, err := CapacitesDe(ty)
		if err != nil || c == nil || (len(c) == 0) != (ty == Bouton) {
			t.Errorf("%s : %v %v", ty, c, err)
		}
		for _, k := range c {
			if !k.Connue() {
				t.Errorf("%s : capacité %s hors des capacités communes", ty, k)
			}
		}
	}
	if _, err := CapacitesDe("inconnu"); err == nil {
		t.Error("type inconnu accepté")
	}
}

func TestCommandable(t *testing.T) {
	c, _ := CapacitesDe(CapteurOuverture)
	fenetre := Equipement{Type: CapteurOuverture, Capacites: c}
	if !fenetre.A(Ouvert) || fenetre.Commandable(Ouvert) {
		t.Fatal("un capteur d'ouverture se lit mais ne se commande pas")
	}
	c, _ = CapacitesDe(LumiereSwitch)
	plafonnier := Equipement{Type: LumiereSwitch, Capacites: c}
	if !plafonnier.Commandable(Marche) || plafonnier.A(Niveau) {
		t.Fatal("une lumiere_switch se commande en marche seulement")
	}
}

func TestEstUUID(t *testing.T) {
	if !EstUUID("01a28e1d-9f65-79de-990e-9a89139f2dbb") {
		t.Error("UUID v7 refusé")
	}
	for _, s := range []string{"salon", "01A28E1D-9F65-79DE-990E-9A89139F2DBB", "01a28e1d9f6579de990e9a89139f2dbb", ""} {
		if EstUUID(s) {
			t.Errorf("%q accepté", s)
		}
	}
}
