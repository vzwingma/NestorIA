package deconz

import (
	"net/http"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var httptestClient = http.Client{Timeout: time.Second}

func TestValiderAdresse(t *testing.T) {
	for _, ok := range []string{"00:15:8d:00:07:05:03:ec-01", "00:17:88:01:09:ae:9a:8c-0b"} {
		if err := ValiderAdresse(ok); err != nil {
			t.Errorf("%s refusée : %v", ok, err)
		}
	}
	for _, ko := range []string{"", "00:15:8d:00:07:05:03:ec-01-0402", "00:15:8D:00:07:05:03:EC-01", "00:15:8d:00:07:05:03-01", "sim_lumiere"} {
		if ValiderAdresse(ko) == nil {
			t.Errorf("%q acceptée", ko)
		}
	}
}

// AD-2 : rattachement par uniqueid exact ou préfixe suivi de « - ».
func TestRattachement(t *testing.T) {
	adr := "00:15:8d:00:07:05:03:ec-01"
	for u, attendu := range map[string]bool{
		adr: true, adr + "-0402": true, adr + "-0405": true,
		"00:15:8d:00:07:05:03:ec-010": false, "00:15:8d:00:07:05:03:ec-02-0402": false,
	} {
		if rattachee(u, adr) != attendu {
			t.Errorf("%s : %v attendu", u, attendu)
		}
	}
	if adresseDe(adr+"-0012") != adr || adresseDe("00:17:88:01:09:ae:9a:8c-0b") != "00:17:88:01:09:ae:9a:8c-0b" {
		t.Error("adresse d'équipement mal déduite")
	}
}

func TestConversions(t *testing.T) {
	lum := equipement("l", modele.Lumiere, "")
	e := depuisDeconz(lum, genreLumieres, map[string]any{"on": true, "bri": 102.0, "reachable": true})
	if e[modele.Marche] != true || e[modele.Niveau] != 40 {
		t.Fatalf("lumière %v", e)
	}
	if e := depuisDeconz(lum, genreLumieres, map[string]any{"bri": 0.0}); len(e) != 0 {
		t.Fatalf("bri 0 ne doit pas effacer le niveau : %v", e)
	}
	if e := depuisDeconz(lum, genreLumieres, map[string]any{"bri": 1.0}); e[modele.Niveau] != 1 {
		t.Fatalf("bri 1 : %v", e)
	}
	cl := equipement("c", modele.CapteurClimat, "")
	e = depuisDeconz(cl, genreCapteurs, map[string]any{"temperature": 2153.0, "humidity": 4810.0, "pressure": 1013.0})
	if e[modele.Temperature] != 21.53 || e[modele.Humidite] != 48.1 || len(e) != 2 {
		t.Fatalf("climat %v", e)
	}
	if j, ok := joignable(genreCapteurs, map[string]any{"reachable": true}, map[string]any{"reachable": false}); !ok || j {
		t.Fatal("capteur : config.reachable attendu")
	}
	for n := 1; n <= 100; n++ {
		if versNiveau(float64(versLuminosite(n))) != n {
			t.Fatalf("aller-retour du niveau %d", n)
		}
	}
	corps, attendu, _ := versDeconz(lum, modele.Marche, true, 0)
	if corps["bri"] != 254 || attendu[modele.Marche] != true {
		t.Fatalf("allumer sans mémoire : %v", corps)
	}
	corps, attendu, _ = versDeconz(lum, modele.Niveau, 0, 40)
	if corps["on"] != false || len(corps) != 1 || attendu[modele.Marche] != false {
		t.Fatalf("niveau 0 : %v", corps)
	}
	if _, _, err := versDeconz(lum, modele.Consigne, 20.0, 0); err == nil {
		t.Fatal("consigne acceptée")
	}
	if h, ok := heureDeconz("2026-12-19T10:42:07.123"); !ok || h.Hour() != 10 || h.Location() != time.UTC {
		t.Fatalf("lastupdated %v", h)
	}
	if _, ok := heureDeconz("2026-12-19T10:42Z"); !ok {
		t.Fatal("lastseen illisible")
	}
}
