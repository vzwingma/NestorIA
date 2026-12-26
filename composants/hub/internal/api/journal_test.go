package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E06-REQ-99 : à distance, ni adresse, ni appareil, ni sujet ; en local, tout
// reste et l'alias s'ajoute.
func TestVuesJournal(t *testing.T) {
	lues := []journal.Entree{
		{
			Action: "requete_refusee PUT /api/v1/notifications/appareils/telephone-1", Resultat: journal.ResultatRefus,
			Auteur:  &journal.Auteur{Sujet: "compte-1", Role: "admin"},
			Origine: journal.Origine{Canal: "locale", Appareil: "appareil-1", Adresse: "192.168.1.20"},
		},
		{Action: "commande", Auteur: &journal.Auteur{Sujet: "compte-2", Role: "invite"}},
		{Action: "execution"},
		{Action: "invite_retire", Valeur: "pass-1"},
		{Action: "requete_refusee POST /api/v1/invites/01a2-pass-2/code"},
		{Action: "requete_refusee POST /api/v1/invites/echange"},
	}
	profils := modele.Profils{{Sujet: "compte-1", Alias: "adulte-v"}}
	rendre := func(distante bool) string {
		brut, err := json.Marshal(vuesJournal(lues, profils, distante))
		if err != nil {
			t.Fatal(err)
		}
		return string(brut)
	}
	prives := []string{"telephone-1", "compte-1", "compte-2", "appareil-1", "pass-1", "pass-2", "192.168.1.20"}
	local, distant := rendre(false), rendre(true)
	for _, p := range prives {
		if !strings.Contains(local, p) {
			t.Errorf("« %s » absent en local : %s", p, local)
		}
		if strings.Contains(distant, p) {
			t.Errorf("« %s » sort à distance : %s", p, distant)
		}
	}
	for _, rendu := range []string{local, distant} {
		if !strings.Contains(rendu, "/invites/echange") {
			t.Errorf("chemin sans identifiant masqué : %s", rendu)
		}
		if strings.Count(rendu, `"alias"`) != 1 || !strings.Contains(rendu, `"alias":"adulte-v"`) || strings.Count(rendu, `"auteur"`) != 2 {
			t.Errorf("auteurs : %s", rendu)
		}
	}
	if lues[0].Origine.Adresse == "" || lues[0].Auteur.Sujet == "" {
		t.Error("l'entrée d'origine a été modifiée")
	}
}
