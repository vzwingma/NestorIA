package api

import (
	"net/http"
	"strconv"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

func (s *Serveur) listerStatuts(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	ecrireJSON(w, http.StatusOK, map[string]any{"statuts": s.statuts()})
}

func (s *Serveur) statuts() []modele.Statut {
	return append(append(s.Maison.Statuts(), s.Supervision.Statuts()...), s.Phases.Statuts()...)
}

func (s *Serveur) listerMesuresTechniques(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	mesures := append(s.Maison.Mesures(), s.Supervision.Mesures()...)
	if le := s.Sauvegarde.Derniere(); !le.IsZero() {
		for i := range mesures {
			if mesures[i].Cle == modele.MesureNas {
				mesures[i].SauvegardeLe = &le
			}
		}
	}
	mesures = append(mesures, s.Machine.Mesures()...)
	if s.Distant != nil {
		mesures = append(mesures, s.Distant.Mesures()...)
	}
	if s.Notifications != nil {
		mesures = append(mesures, s.Notifications.Mesures()...)
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"mesures": mesures})
}

func (s *Serveur) listerAlertes(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	q := r.URL.Query()
	etat := q.Get("etat")
	if etat != "" && etat != alertes.Ouverte && etat != alertes.Resolue {
		probleme(w, http.StatusBadRequest, "requete_invalide", "« etat » attend ouverte ou resolue.")
		return
	}
	n := alertesParDefaut
	if l := q.Get("limite"); l != "" {
		v, err := strconv.Atoi(l)
		if err != nil || v < 1 || v > 200 {
			probleme(w, http.StatusBadRequest, "requete_invalide", "« limite » attend un entier de 1 à 200.")
			return
		}
		n = v
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"alertes": vuesAlertes(s.Alertes.Lister(etat, n))})
}

// alertesParDefaut : alertes rendues sans « limite ».
const alertesParDefaut = 50

func vuesAlertes(liste []alertes.Alerte) []vueAlerte {
	vues := make([]vueAlerte, len(liste))
	for i, a := range liste {
		vues[i] = vueAlerte{a, alertes.Gravite(a.Type)}
	}
	return vues
}

// vueAlerte : l'alerte et sa gravité, déduite et jamais enregistrée (E06 AD-12).
type vueAlerte struct {
	alertes.Alerte
	Gravite string `json:"gravite"`
}
