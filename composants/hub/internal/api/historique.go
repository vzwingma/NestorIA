package api

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Paramètres admis par chaque route.
var (
	parametresHistorique = []string{"series", "periode", "date", "pas"}
	parametresEnergie    = []string{"periode", "date"}
)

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
	q, ok := lireParametres(w, r, parametresHistorique)
	if !ok {
		return
	}
	h, err := s.Historique.Lire(r.Context(), modele.DemandeHistorique{
		Series: strings.Split(q.Get("series"), ","), Periode: q.Get("periode"), Date: q.Get("date"), Pas: q.Get("pas"),
		Role: modele.Role(rev.Role),
	})
	s.rendreHistorique(w, h, err)
}

// lireEnergie additionne la consommation d'une période (E08 AD-5).
func (s *Serveur) lireEnergie(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	q, ok := lireParametres(w, r, parametresEnergie)
	if !ok {
		return
	}
	e, err := s.Energie.Lire(r.Context(), q.Get("periode"), q.Get("date"))
	s.rendreHistorique(w, e, err)
}

// lireParametres refuse un paramètre inconnu ou répété.
func lireParametres(w http.ResponseWriter, r *http.Request, admis []string) (url.Values, bool) {
	q := r.URL.Query()
	for nom, valeurs := range q {
		if !slices.Contains(admis, nom) || len(valeurs) != 1 {
			probleme(w, http.StatusBadRequest, modele.HistoriqueInvalide, "Paramètres attendus, une fois chacun : "+strings.Join(admis, ", ")+".")
			return nil, false
		}
	}
	return q, true
}

func (s *Serveur) rendreHistorique(w http.ResponseWriter, corps any, err error) {
	var refus *modele.RefusHistorique
	switch {
	case errors.As(err, &refus):
		probleme(w, statutsHistorique[refus.Motif], refus.Motif, refus.Detail)
	case err != nil:
		s.Log.Error("historique : erreur inattendue", "erreur", err)
		probleme(w, http.StatusServiceUnavailable, modele.HistoriqueInjoignable, "L'historique ne répond pas pour le moment.")
	default:
		ecrireJSON(w, http.StatusOK, corps)
	}
}
