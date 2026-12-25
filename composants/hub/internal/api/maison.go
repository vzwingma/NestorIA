package api

import (
	"net/http"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// lireMaison réunit ce que montre l'accueil, dans la forme des routes
// séparées : une seule lecture suffit à distance (E05 story 3).
func (s *Serveur) lireMaison(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	ecrireJSON(w, http.StatusOK, map[string]any{
		"version": s.Version, "statuts": s.statuts(), "pieces": s.vuesPieces(), "equipements": s.vuesEquipements(""),
		"groupes": s.vuesGroupes(), "alertes": vuesAlertes(s.Alertes.Lister(alertes.Ouverte, alertesParDefaut)),
		"coupeesAuMur": s.coupeesAuMur(), "techniqueADistance": s.TechniqueADistance,
	})
}

func (s *Serveur) coupeesAuMur() []string {
	ids := []string{}
	for _, p := range s.Supervision.Carte().Pieces {
		for _, e := range p.Equipements {
			if e.CoupeAuMur {
				ids = append(ids, e.EquipementID)
			}
		}
	}
	return ids
}
