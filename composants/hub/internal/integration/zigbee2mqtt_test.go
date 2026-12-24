package integration

// Story 4.1, lot 1 : bouton, hors inventaire, mesures et panne de Zigbee2MQTT,
// sur le simulateur. Les délais de 5 min sont testés dans internal/supervision.

import (
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/simulateur"
)

const (
	veilleuse       = "01a2a300-0011-7000-8000-000000000011"
	boutonChambre   = "01a2a300-0012-7000-8000-000000000012"
	adresseBouton   = "sim_bouton_chambre"
	scenarioSimple  = "01a2a300-0004-7000-8000-000000000004"
	groupeDeChevet  = "01a2a300-0021-7000-8000-000000000021"
	commandesChevet = "/api/v1/groupes/" + groupeDeChevet + "/commandes"
)

func attendreMarche(t *testing.T, id string, allumee bool) {
	t.Helper()
	attendre(t, "/api/v1/equipements/"+id, func(m map[string]any) bool { return m["etat"].(map[string]any)["marche"] == allumee })
}

// E04-REQ-06, 07 : un appui inverse la veilleuse ; deux appuis éteignent le
// groupe si une lumière est allumée, sinon l'allument.
func TestBoutonDeLaVeilleuse(t *testing.T) {
	for _, id := range []string{lampeLecture, veilleuse, boutonChambre} {
		attendreDispo(t, id, "disponible")
	}
	if r := appeler(t, "POST", commandesChevet, map[string]any{"capacite": "marche", "valeur": false}, jetonOK); r.statut != 200 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	appuyer := func(genre string) { piloterSimulateur(t, adresseBouton, map[string]any{"appui": genre}) }
	appuyer("single")
	attendreMarche(t, veilleuse, true)
	attendreMarche(t, lampeLecture, false)
	attendre(t, "/api/v1/scenarios", func(map[string]any) bool { return scenario(t, scenarioSimple)["derniere"] != nil })
	if d := scenario(t, scenarioSimple)["derniere"].(map[string]any); d["declencheur"] != "bouton:simple" || d["resultat"] != "succes" {
		t.Fatalf("dernière exécution : %v", d)
	}
	appuyer("double")
	attendreMarche(t, veilleuse, false)
	appuyer("double")
	attendreMarche(t, veilleuse, true)
	attendreMarche(t, lampeLecture, true)
	appuyer("double")
	attendreMarche(t, veilleuse, false)
	attendreMarche(t, lampeLecture, false)
}

// E04-REQ-13.
func TestZigbeeHorsInventaire(t *testing.T) {
	attendre(t, "/api/v1/equipements/hors-inventaire", func(m map[string]any) bool {
		for _, v := range m["elements"].([]any) {
			if v := v.(map[string]any); v["protocole"] == "zigbee2mqtt" {
				return v["uniqueid"] == simulateur.NonDeclare && v["modele"] == "WSDCGQ11LM"
			}
		}
		return false
	})
}

// E04-REQ-11, 12 : les deux services sont publiés ; Zigbee2MQTT arrêté, ses
// équipements sont injoignables, un volet se commande encore, et tout revient seul.
func TestZigbee2MQTTArrete(t *testing.T) {
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("mosquitto", "normale"))
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("zigbee2mqtt", "normale"))
	piloterSimulateur(t, "bridge", map[string]any{"disponible": false})
	t.Cleanup(func() {
		piloterSimulateur(t, "bridge", map[string]any{"disponible": true})
		attendreDispo(t, veilleuse, "disponible")
	})
	attendreDispo(t, veilleuse, "injoignable")
	// Les autres passerelles restent commandables (E04-REQ-04).
	placer(t, voletSalon, 80)
	if r := commander(t, voletSalon, "position", 40); r.statut != 202 {
		t.Fatalf("volet : %d %s", r.statut, r.corps)
	}
	attendreVolet(t, voletSalon, 40)
	if r := commander(t, veilleuse, "marche", true); r.statut != 503 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
}
