package integration

// Story 3.2 : consultation et activation des scénarios.

import (
	"net/http"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

const (
	scenarioDepart = "01a2a300-0001-7000-8000-000000000001"
	scenarioSoir   = "01a2a300-0002-7000-8000-000000000002"
)

func scenario(t *testing.T, id string) map[string]any {
	t.Helper()
	r := appeler(t, "GET", "/api/v1/scenarios", nil, jetonOK)
	if r.statut != http.StatusOK {
		t.Fatalf("lecture : %d %s", r.statut, r.corps)
	}
	for _, v := range r.json(t)["scenarios"].([]any) {
		if s := v.(map[string]any); s["id"] == id {
			return s
		}
	}
	t.Fatalf("scénario %s absent : %s", id, r.corps)
	return nil
}

func choisirEtat(t *testing.T, id string, valeur any, j string) reponse {
	t.Helper()
	return appeler(t, "PUT", "/api/v1/scenarios/"+id+"/etat", map[string]any{"valeur": valeur}, j)
}

// E03-REQ-50, 57 : définition, prochaine heure et phases du cycle.
func TestScenariosPublies(t *testing.T) {
	s := scenario(t, scenarioSoir)
	if s["nom"] != "Lampes du soir" || s["etat"] != "actif" || len(s["quand"].([]any)) != 2 || len(s["actions"].([]any)) != 1 {
		t.Fatalf("scénario : %v", s)
	}
	phases := appeler(t, "GET", "/api/v1/scenarios", nil, jetonOK).json(t)["phases"].([]any)
	// Liste vide seulement si la machine n'a pas synchronisé son horloge.
	if len(phases) != 0 {
		if len(phases) != 5 || s["prochaine"] == nil {
			t.Fatalf("phases %v, prochaine %v", phases, s["prochaine"])
		}
	}
}

// E03-REQ-51, 52 : le choix est appliqué et journalisé.
func TestChoisirEtatDUnScenario(t *testing.T) {
	t.Cleanup(func() { choisirEtat(t, scenarioDepart, "actif", jetonOK) })
	r := choisirEtat(t, scenarioDepart, "inactif", jetonOK)
	if r.statut != http.StatusOK || r.json(t)["etat"] != "inactif" || r.json(t)["prochaine"] != nil {
		t.Fatalf("désactivation : %d %s", r.statut, r.corps)
	}
	if s := scenario(t, scenarioDepart); s["etat"] != "inactif" {
		t.Fatalf("état non conservé : %v", s)
	}
	e := appeler(t, "GET", "/api/v1/journal?type=commande&limite=1", nil, jetonOK).json(t)["entrees"].([]any)[0].(map[string]any)
	if e["action"] != "etat_scenario" || e["scenarioId"] != scenarioDepart || e["resultat"] != "succes" || e["valeur"] != "inactif" {
		t.Fatalf("journal : %v", e)
	}
}

// E03-REQ-53 : refus journalisés, état inchangé.
func TestChoisirEtatRefuse(t *testing.T) {
	enfant, err := emetteur.Emettre(jeton.Demande{Sujet: "enfant-test", Role: jeton.RoleEnfant, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id, jeton string
		valeur    any
		statut    int
		motif     string
	}{
		{scenarioDepart, enfant, "inactif", http.StatusForbidden, "role_insuffisant"},
		{scenarioDepart, jetonOK, "non", http.StatusUnprocessableEntity, "valeur_invalide"},
		{"01a2a300-0009-7000-8000-000000000009", jetonOK, "inactif", http.StatusNotFound, "introuvable"},
	} {
		r := choisirEtat(t, c.id, c.valeur, c.jeton)
		if r.statut != c.statut || r.json(t)["motif"] != c.motif {
			t.Errorf("%s : %d %s", c.motif, r.statut, r.corps)
		}
	}
	if s := scenario(t, scenarioDepart); s["etat"] != "actif" {
		t.Errorf("état changé : %v", s)
	}
	if r := appeler(t, "GET", "/api/v1/journal?type=autre", nil, jetonOK); r.statut != http.StatusBadRequest {
		t.Errorf("type inconnu : %d", r.statut)
	}
}
