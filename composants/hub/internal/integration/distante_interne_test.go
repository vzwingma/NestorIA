package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// aDistance fait la requête par le canal distant, sur la maison simulée.
func aDistance(t *testing.T, methode, chemin string, corps any) reponse {
	t.Helper()
	if interne == nil {
		t.Skip("mode interne seulement ; la pile de tests passe par le faux AWS")
	}
	brut, _ := json.Marshal(corps)
	statut, rep := interne.ServirDistante(context.Background(), api.Distante{Methode: methode, Chemin: chemin, Corps: brut,
		Sujet: "sujet-cognito", Role: jeton.RoleAdmin, CommandeID: uuid.Must(uuid.NewV7()).String(), Recu: time.Now()})
	return reponse{statut: statut, corps: rep}
}

// E05-REQ-23, 12 : même corps qu'en local, et ni adresse ni jeton.
func TestLecturesDistantes(t *testing.T) {
	attendreGroupeDisponible(t)
	for _, r := range (&api.Serveur{}).Routes() {
		if !r.Distante || r.Methode != http.MethodGet || strings.Contains(r.Chemin, "{") {
			continue
		}
		// L'état bouge entre deux lectures : quelques essais.
		var distant, local reponse
		egal := false
		for range 20 {
			distant, local = aDistance(t, "GET", r.Chemin, nil), appeler(t, "GET", r.Chemin, nil, jetonOK)
			// Le profil dépend du sujet, vide pour celui-ci.
			if egal = r.Chemin == "/api/v1/profil" || reflect.DeepEqual(sansHeure(distant.json(t)), sansHeure(local.json(t))); egal {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if distant.statut != http.StatusOK || !egal {
			t.Errorf("%s : %d %.300s\nen local : %.300s", r.Chemin, distant.statut, distant.corps, local.corps)
		}
		bas := strings.ToLower(string(distant.corps))
		for _, interdit := range []string{telephone, "sim_", "adresse", strings.ToLower(jetonOK), "192.168."} {
			if strings.Contains(bas, interdit) {
				t.Errorf("%s contient « %.20s »", r.Chemin, interdit)
			}
		}
	}
}

// sansHeure retire « misAJour », que certains statuts calculent à la lecture.
func sansHeure(v any) any {
	switch x := v.(type) {
	case map[string]any:
		delete(x, "misAJour")
		for _, e := range x {
			sansHeure(e)
		}
	case []any:
		for _, e := range x {
			sansHeure(e)
		}
	}
	return v
}

// E05-REQ-24 : une panne se lit de loin, avec sa gravité.
func TestAlerteADistance(t *testing.T) {
	present := map[string]any{"stations": map[string]string{strings.ToUpper(telephone): "telephone-simule"},
		"connexion": "up", "appareils": map[string]bool{"Freebox Player POP": true, "NAS-CS-VZ": true}}
	t.Cleanup(func() { simulerFreebox(t, present) })
	simulerFreebox(t, map[string]any{"connexion": "down"})
	attendre(t, "/api/v1/alertes?etat=ouverte", alerte(alertes.InternetCoupe, alertes.Ouverte))
	for _, v := range aDistance(t, "GET", "/api/v1/maison", nil).json(t)["alertes"].([]any) {
		if a := v.(map[string]any); a["type"] == alertes.InternetCoupe && a["gravite"] == alertes.Gravite(alertes.InternetCoupe) {
			return
		}
	}
	t.Fatal("alerte absente à distance")
}

// E05-REQ-25 : un membre en échec donne 207, avec son résultat et une ligne
// de journal par membre plus une pour le groupe.
func TestGroupeADistance(t *testing.T) {
	attendreGroupeDisponible(t)
	couper(t, lumiereSalon, "sim_lumiere_salon")
	r := aDistance(t, "POST", commandesToutes, map[string]any{"capacite": "marche", "valeur": true})
	res := resultats(t, r)
	if r.statut != http.StatusMultiStatus || len(res) != 3 || res[lumiereSalon]["motif"] != "injoignable" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	id := r.json(t)["commandeId"]
	for _, v := range appeler(t, "GET", "/api/v1/journal?limite=4", nil, jetonOK).json(t)["entrees"].([]any) {
		e := v.(map[string]any)
		if e["commandeId"] != id || e["origine"].(map[string]any)["canal"] != "distante" {
			t.Errorf("journal : %v", e)
		}
	}
}

// E05-REQ-25 : un groupe de volets, dont un en erreur.
func TestVoletsADistance(t *testing.T) {
	placer(t, voletSalon, 40)
	controlerTydom(t, "/volets/"+adrVoletChambre, map[string]any{"erreur": 1})
	t.Cleanup(func() {
		controlerTydom(t, "/volets/"+adrVoletChambre, map[string]any{"erreur": 0})
		attendreDispo(t, voletChambre, "disponible")
	})
	attendreDispo(t, voletChambre, "injoignable")
	r := aDistance(t, "POST", commandesTous, map[string]any{"capacite": "ouvert", "valeur": false})
	if res := resultats(t, r); r.statut != http.StatusMultiStatus || res[voletChambre]["motif"] != "injoignable" || res[voletSalon]["resultat"] != "succes" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreVolet(t, voletSalon, 0)
}
