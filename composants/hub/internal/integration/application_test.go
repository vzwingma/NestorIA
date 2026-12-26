package integration

import (
	"net/http"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// E06 AD-10 et AD-13 : profil de l'appelant et version du hub.
func TestProfilEtVersion(t *testing.T) {
	r := appeler(t, http.MethodGet, "/api/v1/profil", nil, jetonOK)
	if r.statut != http.StatusOK || r.json(t)["couleur"] != "bleu" || r.json(t)["role"] != jeton.RoleAdmin || r.json(t)["sujet"] != nil {
		t.Fatalf("profil : %d %s", r.statut, r.corps)
	}
	sansProfil, err := emetteur.Emettre(jeton.Demande{Sujet: "inconnu", Role: jeton.RoleAdmin, Appareil: "t"})
	if err != nil {
		t.Fatal(err)
	}
	if r = appeler(t, http.MethodGet, "/api/v1/profil", nil, sansProfil); r.statut != http.StatusOK || len(r.json(t)) != 1 || r.json(t)["role"] != jeton.RoleInvite {
		t.Fatalf("sans profil : %d %s", r.statut, r.corps)
	}
	if r = appeler(t, http.MethodGet, "/api/v1/hub", nil, jetonOK); r.statut != http.StatusOK || r.json(t)["version"] == nil {
		t.Fatalf("version : %d %s", r.statut, r.corps)
	}
}

// E06 AD-11 : la place des pièces vient de la configuration.
func TestPlanDesPieces(t *testing.T) {
	r := appeler(t, http.MethodGet, "/api/v1/pieces", nil, jetonOK)
	pieces, _ := r.json(t)["pieces"].([]any)
	avec, sans := 0, 0
	for _, p := range pieces {
		if p.(map[string]any)["plan"] != nil {
			avec++
		} else {
			sans++
		}
	}
	if avec == 0 || sans == 0 {
		t.Fatalf("plan attendu sur une pièce et absent sur une autre : %d et %d", avec, sans)
	}
}
