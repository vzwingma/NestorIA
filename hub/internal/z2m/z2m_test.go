package z2m

import (
	"encoding/json"
	"testing"

	"github.com/vzwingma/nestoria/hub/internal/modele"
)

func eq(t modele.Type) modele.Equipement {
	c, _ := modele.CapacitesDe(t)
	return modele.Equipement{ID: "x", Type: t, Capacites: c}
}

// E01-REQ-04 : le niveau commun (0-100 %) fait l'aller-retour par la luminosité Zigbee (0-254).
func TestNiveauAllerRetour(t *testing.T) {
	for n := 0; n <= 100; n++ {
		charge, err := VersZ2M(modele.Niveau, n)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		_ = json.Unmarshal(charge, &m)
		got := DepuisZ2M(eq(modele.Lumiere), m)[modele.Niveau]
		if got != n {
			t.Fatalf("niveau %d -> %v -> %v", n, m["brightness"], got)
		}
	}
}

func TestMarche(t *testing.T) {
	charge, _ := VersZ2M(modele.Marche, true)
	if string(charge) != `{"state":"ON"}` {
		t.Fatalf("charge %s", charge)
	}
	if _, err := VersZ2M(modele.Temperature, 20.0); err == nil {
		t.Fatal("la température ne se commande pas")
	}
}

// Parité dzVents (E01-REQ-34) : Devices_TempHumidity.lua fusionnait température et
// humidité d'un capteur Xiaomi en un dispositif par pièce ; ici le capteur porte
// les deux mesures, et la pression est ignorée.
func TestCapteurClimatDevicesTempHumidityLua(t *testing.T) {
	e := DepuisZ2M(eq(modele.CapteurClimat), map[string]any{"temperature": 19.5, "humidity": 48.0, "pressure": 1013.0, "battery": 90.0})
	if len(e) != 2 || e[modele.Temperature] != 19.5 || e[modele.Humidite] != 48.0 {
		t.Fatalf("état %v", e)
	}
}

func TestOuvertureInverseContact(t *testing.T) {
	if DepuisZ2M(eq(modele.CapteurOuverture), map[string]any{"contact": true})[modele.Ouverture] != false {
		t.Fatal("contact fermé = fenêtre fermée")
	}
	if DepuisZ2M(eq(modele.CapteurOuverture), map[string]any{"contact": false})[modele.Ouverture] != true {
		t.Fatal("contact ouvert = fenêtre ouverte")
	}
}

func TestCapacitesHorsEquipementIgnorees(t *testing.T) {
	e := DepuisZ2M(eq(modele.Prise), map[string]any{"state": "ON", "brightness": 100.0, "power": 42.0})
	if len(e) != 1 || e[modele.Marche] != true {
		t.Fatalf("état %v", e)
	}
}

func TestDisponibilite(t *testing.T) {
	cas := map[string]modele.Disponibilite{
		`{"state":"online"}`: modele.Disponible, `{"state":"offline"}`: modele.Injoignable,
		"online": modele.Disponible, "offline": modele.Injoignable, "???": modele.Inconnue,
	}
	for p, attendu := range cas {
		if got := lireDispo([]byte(p)); got != attendu {
			t.Errorf("%s -> %s, attendu %s", p, got, attendu)
		}
	}
}
