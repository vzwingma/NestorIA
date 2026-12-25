package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestCommandeADistance : dans la pile de tests, une commande envoyée par le
// faux AWS allume une lumière et se lit au journal (E05-REQ-01, 02, 10, 18).
// En processus, ce chemin est couvert par les tests de internal/distant.
func TestCommandeADistance(t *testing.T) {
	aws := os.Getenv("NESTOR_IA_SIM_AWS_URL")
	if aws == "" {
		t.Skip("pile de tests seulement (NESTOR_IA_SIM_AWS_URL)")
	}
	mesure := func() string {
		var m struct {
			Mesures []struct{ Cle, Etat string } `json:"mesures"`
		}
		if err := json.Unmarshal(appeler(t, http.MethodGet, "/api/v1/mesures-techniques", nil, jetonOK).corps, &m); err != nil {
			t.Fatal(err)
		}
		for _, x := range m.Mesures {
			if x.Cle == "acces_distant" {
				return x.Etat
			}
		}
		return ""
	}
	for fin := time.Now().Add(90 * time.Second); mesure() != "normale"; time.Sleep(time.Second) {
		if time.Now().After(fin) {
			t.Fatalf("liaison avec le faux AWS jamais ouverte : %q", mesure())
		}
	}
	var liste struct {
		Equipements []struct{ ID, Type string } `json:"equipements"`
	}
	if err := json.Unmarshal(appeler(t, http.MethodGet, "/api/v1/equipements", nil, jetonOK).corps, &liste); err != nil {
		t.Fatal(err)
	}
	lumiere := ""
	for _, e := range liste.Equipements {
		if e.Type == "lumiere_switch" || e.Type == "lumiere" {
			lumiere = e.ID
			break
		}
	}
	commandeID := uuid.Must(uuid.NewV7()).String()
	corps, _ := json.Marshal(map[string]any{
		"version": 1, "commandeId": commandeID, "emiseLe": time.Now().UTC(), "expireLe": time.Now().UTC().Add(4 * time.Second),
		"auteur": map[string]any{"sujet": "sujet-e2e", "role": "admin"}, "nature": "humain",
		"equipementId": lumiere, "capacite": "marche", "valeur": true,
	})
	res, err := http.Post(aws+"/commandes/hub-e2e", "application/json", bytes.NewReader(corps))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	brut, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !strings.Contains(string(brut), `"resultat":"succes"`) {
		t.Fatalf("faux AWS : %d %s", res.StatusCode, brut)
	}
	journal := appeler(t, http.MethodGet, "/api/v1/journal?limite=20", nil, jetonOK).corps
	if !strings.Contains(string(journal), commandeID) || !strings.Contains(string(journal), `"canal":"distante"`) {
		t.Errorf("journal sans la commande distante : %s", journal)
	}

	// Version 2 : toute la maison, puis une route fermée (E05-REQ-23, AD-20).
	for chemin, attendu := range map[string]string{
		"/api/v1/maison": `"coupeesAuMur"`, "/api/v1/equipements/hors-inventaire": `"hors_perimetre_distant"`,
	} {
		corps, _ := json.Marshal(map[string]any{
			"version": 2, "commandeId": uuid.Must(uuid.NewV7()).String(),
			"emiseLe": time.Now().UTC(), "expireLe": time.Now().UTC().Add(4 * time.Second),
			"auteur": map[string]any{"sujet": "sujet-e2e", "role": "admin"}, "nature": "humain",
			"methode": http.MethodGet, "chemin": chemin,
		})
		res, err := http.Post(aws+"/commandes/hub-e2e", "application/json", bytes.NewReader(corps))
		if err != nil {
			t.Fatal(err)
		}
		brut, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(string(brut), attendu) {
			t.Errorf("%s : %d %.300s", chemin, res.StatusCode, brut)
		}
	}
}
