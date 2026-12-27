package integration

// Story 3.4 : les scénarios visent les volets, sur la fausse box. Parité
// dzVents : Device_Mode_Domicile.lua (l'Été activé agit tout de suite).

import (
	"net/http"
	"testing"
)

const (
	scenarioVolet = "01a2a300-0030-7000-8000-000000000030"
	voletDeLEte   = "01a29b0c-9000-7000-8000-000000000002"
)

func regler(t *testing.T, cle, valeur string) {
	t.Helper()
	if r := appeler(t, "PUT", "/api/v1/statuts/"+cle, map[string]any{"valeur": valeur}, jetonOK); r.statut != http.StatusOK {
		t.Fatalf("%s : %d %s", cle, r.statut, r.corps)
	}
}

func valeurRetenue(t *testing.T) any {
	t.Helper()
	return scenario(t, scenarioVolet)["actions"].([]any)[0].(map[string]any)["valeurRetenue"]
}

// E03-REQ-45, 61 : valeur retenue publiée, et volet baissé quand l'Été change.
func TestScenarioVoletRejeuEte(t *testing.T) {
	if len(appeler(t, "GET", "/api/v1/scenarios", nil, jetonOK).json(t)["phases"].([]any)) == 0 {
		t.Skip("horloge jamais synchronisée : aucun rejeu (AD-16)")
	}
	t.Cleanup(func() { regler(t, "ete", "inactif") })
	regler(t, "ete", "inactif")
	placer(t, voletDeLEte, 60)
	if v := valeurRetenue(t); v != nil {
		t.Fatalf("conditions fausses : %v", v)
	}
	regler(t, "ete", "actif")
	if v := valeurRetenue(t); v != 10.0 {
		t.Fatalf("valeur retenue : %v", v)
	}
	attendreVolet(t, voletDeLEte, 10)
	attendre(t, "/api/v1/journal?type=scenario&limite=1", func(j map[string]any) bool {
		e := j["entrees"].([]any)
		return len(e) == 1 && e[0].(map[string]any)["declencheur"] == "rejeu:ete" && e[0].(map[string]any)["resultat"] == "succes"
	})
	// E03-REQ-85 : l'ordre envoyé se lit sur le scénario.
	ordres, _ := scenario(t, scenarioVolet)["derniere"].(map[string]any)["actions"].([]any)
	if len(ordres) != 1 || ordres[0].(map[string]any)["valeur"] != 10.0 {
		t.Fatalf("ordre envoyé : %v", ordres)
	}
}
