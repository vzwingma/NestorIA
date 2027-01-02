package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

const routeVolets, routeConfirmation = "/api/v1/assistant/volets", "/api/v1/assistant/volets/confirmation"

// E09 AD-29 : un appareil de la maison n'a pas ces routes.
func TestRoutesDAssistantEnLocal(t *testing.T) {
	for chemin, corps := range map[string]any{
		routeVolets:       map[string]any{"cibleId": voletSalon, "position": 40},
		routeConfirmation: map[string]any{"code": "0000"},
	} {
		exiger(t, appeler(t, "POST", chemin, corps, jetonOK), http.StatusForbidden, "assistant_seulement")
	}
}

// E09-REQ-25 : le volet ne bouge qu'avec le code reçu sur le téléphone.
func TestVoletConfirmeParCode(t *testing.T) {
	if interne == nil {
		t.Skip("mode interne seulement")
	}
	const tel = "/api/v1/notifications/appareils/01a2bb10-0000-7000-8000-00000000a009"
	exiger(t, appeler(t, "PUT", tel, map[string]any{"adresse": "adresse-assistant", "actives": true}, jetonOK), 200, "")
	t.Cleanup(func() {
		appeler(t, "PUT", tel, map[string]any{"adresse": "adresse-assistant", "actives": false}, jetonOK)
	})
	parAssistant := func(chemin string, corps any) reponse {
		brut, _ := json.Marshal(corps)
		statut, rep := interne.ServirDistante(context.Background(), api.Distante{Methode: "POST", Chemin: chemin, Corps: brut,
			Sujet: "admin-test", Role: jeton.RoleUtilisateur, CommandeID: uuid.Must(uuid.NewV7()).String(), Recu: time.Now(),
			Assistant: true, Droits: []string{api.DroitVolets}})
		return reponse{statut: statut, corps: rep}
	}
	placer(t, voletSalon, 40)
	demande := exiger(t, parAssistant(routeVolets, map[string]any{"cibleId": voletSalon, "position": 0}), 202, "")
	if v := demande["volets"].([]any)[0].(map[string]any); v["position"] != 40.0 || v["demandee"] != 0.0 {
		t.Errorf("impact annoncé : %v", v)
	}
	code := ""
	for _, m := range recusFirebase(t) {
		if c, ok := strings.CutPrefix(m.Notification["title"], "Code "); ok && m.Token == "adresse-assistant" {
			code = c
		}
	}
	if len(code) != 4 {
		t.Fatalf("code reçu : %q", code)
	}
	if e := derniereEntree(t); e["action"] != "demande_volets" || e["nature"] != "ia" || e["origine"].(map[string]any)["canal"] != "ia" {
		t.Errorf("journal : %v", e)
	}
	attendreVolet(t, voletSalon, 40)
	exiger(t, parAssistant(routeConfirmation, map[string]any{"code": code}), 202, "")
	attendreVolet(t, voletSalon, 0)
	exiger(t, parAssistant(routeConfirmation, map[string]any{"code": code}), 404, "demande_absente")
}
