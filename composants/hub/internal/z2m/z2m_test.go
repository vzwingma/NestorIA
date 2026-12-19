package z2m

import (
	"encoding/json"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

func eq(t modele.Type) modele.Equipement {
	c, _ := modele.CapacitesDe(t)
	return modele.Equipement{ID: "x", Type: t, Capacites: c}
}

func commande(t *testing.T, e modele.Equipement, c modele.Capacite, v any, memoire int) (map[string]any, modele.Capacite, any) {
	t.Helper()
	charge, ca, va, err := VersZ2M(e, c, v, memoire)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(charge, &m); err != nil {
		t.Fatal(err)
	}
	return m, ca, va
}

// E01-REQ-04 : le niveau commun (1-100 %) fait l'aller-retour par la luminosité Zigbee (0-254).
func TestNiveauAllerRetour(t *testing.T) {
	for n := 1; n <= 100; n++ {
		m, ca, va := commande(t, eq(modele.Lumiere), modele.Niveau, n, 0)
		if m["state"] != "ON" || ca != modele.Niveau || va != n {
			t.Fatalf("niveau %d : charge %v, accusé %s=%v", n, m, ca, va)
		}
		got := DepuisZ2M(eq(modele.Lumiere), m)[modele.Niveau]
		if got != n {
			t.Fatalf("niveau %d -> %v -> %v", n, m["brightness"], got)
		}
	}
}

// Règle de l'état binaire et du niveau mémorisé (docs/hub/modele-donnees.md), reprise
// de getLevelFromState (global_data.lua) : éteindre garde le niveau, allumer y
// revient, 100 % sans mémoire, un niveau 0 vaut éteindre.
func TestNiveauMemoriseGlobalDataLua(t *testing.T) {
	lampe := eq(modele.Lumiere)
	m, ca, va := commande(t, lampe, modele.Marche, false, 40)
	if len(m) != 1 || m["state"] != "OFF" || ca != modele.Marche || va != false {
		t.Fatalf("éteindre : %v, accusé %s=%v", m, ca, va)
	}
	m, ca, va = commande(t, lampe, modele.Marche, true, 40)
	if m["state"] != "ON" || m["brightness"] != float64(versLuminosite(40)) || ca != modele.Marche || va != true {
		t.Fatalf("allumer avec 40 %% en mémoire : %v, accusé %s=%v", m, ca, va)
	}
	m, _, _ = commande(t, lampe, modele.Marche, true, 0)
	if m["brightness"] != 254.0 {
		t.Fatalf("allumer sans mémoire : %v", m)
	}
	m, ca, va = commande(t, lampe, modele.Niveau, 0, 40)
	if len(m) != 1 || m["state"] != "OFF" || ca != modele.Marche || va != false {
		t.Fatalf("niveau 0 : %v, accusé %s=%v", m, ca, va)
	}
	// Un message OFF avec une luminosité nulle n'efface pas le niveau mémorisé.
	e := DepuisZ2M(lampe, map[string]any{"state": "OFF", "brightness": 0.0})
	if _, ok := e[modele.Niveau]; ok || e[modele.Marche] != false {
		t.Fatalf("état %v", e)
	}
}

func TestMarche(t *testing.T) {
	for _, ty := range []modele.Type{modele.Prise, modele.LumiereSwitch} {
		charge, _, _, _ := VersZ2M(eq(ty), modele.Marche, true, 50)
		if string(charge) != `{"state":"ON"}` {
			t.Fatalf("%s : charge %s", ty, charge)
		}
	}
	if _, _, _, err := VersZ2M(eq(modele.CapteurClimat), modele.Temperature, 20.0, 0); err == nil {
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
	if DepuisZ2M(eq(modele.CapteurOuverture), map[string]any{"contact": true})[modele.Ouvert] != false {
		t.Fatal("contact fermé = fenêtre fermée")
	}
	if DepuisZ2M(eq(modele.CapteurOuverture), map[string]any{"contact": false})[modele.Ouvert] != true {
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
