package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"regexp"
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
		Sujet: "admin-test", Role: jeton.RoleAdmin, CommandeID: uuid.Must(uuid.NewV7()).String(), Recu: time.Now()})
	return reponse{statut: statut, corps: rep}
}

// E05-REQ-23, 12 : même corps qu'en local, et ni adresse ni jeton.
func TestLecturesDistantes(t *testing.T) {
	attendreGroupeDisponible(t)
	for _, r := range (&api.Serveur{}).Routes() {
		if r.Distante != api.Ouverte || r.Methode != http.MethodGet || strings.Contains(r.Chemin, "{") {
			continue
		}
		// L'état bouge entre deux lectures : quelques essais.
		var distant, local reponse
		chemin := r.Chemin
		switch chemin { // leurs paramètres sont obligatoires
		case "/api/v1/historique":
			chemin += "?periode=jour&date=2026-12-01&series=" + lumiereSalon + ".marche"
		case "/api/v1/energie":
			chemin += "?periode=mois&date=2026-11-30"
		}
		egal := false
		for range 20 {
			distant, local = aDistance(t, "GET", chemin, nil), appeler(t, "GET", chemin, nil, jetonOK)
			if egal = reflect.DeepEqual(sansHeure(distant.json(t)), sansHeure(local.json(t))); egal {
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

// E06-REQ-52, AD-30 : par AWS, ni adresse matérielle ni sujet ; en local, rien
// ne change.
func TestVuesTechniquesDistantesMasquees(t *testing.T) {
	attendre(t, "/api/v1/supervision/zigbee", func(m map[string]any) bool { return m["maillage"] != nil })
	mac := regexp.MustCompile(`(?i)(?:[0-9a-f]{2}:){7}[0-9a-f]{2}`)
	for _, chemin := range []string{"/api/v1/supervision/zigbee", "/api/v1/configuration"} {
		distant, local := aDistance(t, "GET", chemin, nil), appeler(t, "GET", chemin, nil, jetonOK)
		if distant.statut != http.StatusOK || mac.Match(distant.corps) {
			t.Errorf("%s à distance : %d %.300s", chemin, distant.statut, distant.corps)
		}
		if !mac.Match(local.corps) {
			t.Errorf("%s en local : les adresses ont disparu", chemin)
		}
	}
	// E06-REQ-99 : le journal, avec l'auteur par son alias.
	corps := string(aDistance(t, "GET", "/api/v1/journal?limite=100", nil).corps)
	for _, interdit := range []string{`"sujet"`, `"adresse"`, `"appareil"`} {
		if strings.Contains(corps, interdit) {
			t.Errorf("journal à distance : %s", interdit)
		}
	}
	if !strings.Contains(corps, `"alias":"admin-test"`) {
		t.Errorf("journal à distance sans alias : %.300s", corps)
	}
	// Les liens désignent toujours des nœuds de la carte.
	carte := aDistance(t, "GET", "/api/v1/supervision/zigbee", nil).json(t)
	maillage := carte["maillage"].(map[string]any)
	noeuds := map[any]bool{}
	for _, n := range maillage["noeuds"].([]any) {
		noeuds[n.(map[string]any)["id"]] = true
	}
	for _, l := range maillage["liens"].([]any) {
		if l := l.(map[string]any); !noeuds[l["source"]] || !noeuds[l["cible"]] {
			t.Errorf("lien sans nœud : %v", l)
		}
	}
	if m := aDistance(t, "GET", "/api/v1/maison", nil).json(t); m["techniqueADistance"] != true {
		t.Errorf("maison : techniqueADistance = %v", m["techniqueADistance"])
	}
}
