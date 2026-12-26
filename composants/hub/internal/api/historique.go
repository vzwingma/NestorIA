package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// parametresHistorique admis par la route.
var parametresHistorique = []string{"series", "periode", "date", "pas"}

// statutsHistorique : statut HTTP de chaque refus.
var statutsHistorique = map[string]int{
	modele.HistoriqueInvalide:    http.StatusBadRequest,
	modele.HistoriqueInterdit:    http.StatusForbidden,
	modele.SerieInconnue:         http.StatusUnprocessableEntity,
	modele.HistoriqueInjoignable: http.StatusServiceUnavailable,
}

// lireHistorique résume une période (E05 AD-70, AD-75) ; le rôle appliqué
// décide des séries techniques.
func (s *Serveur) lireHistorique(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	q := r.URL.Query()
	for nom, valeurs := range q {
		if !slices.Contains(parametresHistorique, nom) || len(valeurs) != 1 {
			probleme(w, http.StatusBadRequest, modele.HistoriqueInvalide, "Paramètres attendus, une fois chacun : series, periode, date et pas.")
			return
		}
	}
	h, err := s.Historique.Lire(r.Context(), modele.DemandeHistorique{
		Series: strings.Split(q.Get("series"), ","), Periode: q.Get("periode"), Date: q.Get("date"), Pas: q.Get("pas"),
		Role: modele.Role(rev.Role),
	})
	var refus *modele.RefusHistorique
	switch {
	case errors.As(err, &refus):
		probleme(w, statutsHistorique[refus.Motif], refus.Motif, refus.Detail)
	case err != nil:
		s.Log.Error("historique : erreur inattendue", "erreur", err)
		probleme(w, http.StatusServiceUnavailable, modele.HistoriqueInjoignable, "L'historique ne répond pas pour le moment.")
	default:
		ecrireJSON(w, http.StatusOK, h)
	}
}
