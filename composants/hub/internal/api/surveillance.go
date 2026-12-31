package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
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
	if s.Historique != nil {
		mesures = append(mesures, s.Historique.Mesures()...)
	}
	if s.Energie != nil {
		mesures = append(mesures, s.Energie.Mesures()...)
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

// actionLaisserOuvert : la demande d'arrêt des rappels, au journal (AD-45).
const actionLaisserOuvert = "laisser_ouvert"

// arreterRappels : « laisser ouvert ». Mêmes règles que le mode (E03 AD-45) ;
// chaque demande est journalisée, refus compris, et aucun équipement n'est
// commandé.
func (s *Serveur) arreterRappels(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: actionLaisserOuvert, CommandeID: commandeDe(r),
	}
	id := r.PathValue("id")
	a, connue := s.Alertes.Lire(id)
	if connue && a.Cible != nil && a.Cible.Genre == alertes.GenreEquipement {
		entree.EquipementID = a.Cible.ID
	}
	refuser := s.refus(w, &entree)
	var d demandeValeur
	err := lireObjet(w, r, &d)
	if err == nil && d.Valeur == nil {
		err = errors.New("valeur absente")
	}
	var tropGrand *http.MaxBytesError
	if errors.As(err, &tropGrand) {
		refuser(http.StatusRequestEntityTooLarge, "corps_trop_grand", "Corps de "+strconv.Itoa(corpsMax)+" octets au plus.")
		return
	}
	if err != nil {
		refuser(http.StatusBadRequest, "requete_invalide", "Corps attendu : {\"valeur\": \"arretes\"}.")
		return
	}
	entree.Valeur = d.Valeur
	if d.Valeur != "arretes" {
		refuser(http.StatusUnprocessableEntity, "valeur_invalide", "Valeur attendue : « arretes ».")
		return
	}
	if err := s.Alertes.Arretable(id); err != nil {
		refuserArret(refuser, err)
		return
	}
	// AD-45 : rien ne change si la demande ne peut pas être journalisée.
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible : les rappels continuent", "alerte", id, "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; rien n'est changé.")
		return
	}
	a, err = s.Alertes.Arreter(id)
	if err != nil {
		refuserArret(refuser, err)
		return
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(entree)
	ecrireJSON(w, http.StatusOK, vuesAlertes([]alertes.Alerte{a})[0])
}

func refuserArret(refuser func(int, string, string), err error) {
	switch {
	case errors.Is(err, alertes.ErrInconnue):
		refuser(http.StatusNotFound, "introuvable", "Alerte inconnue.")
	case errors.Is(err, alertes.ErrResolue):
		refuser(http.StatusConflict, "alerte_resolue", "L'ouverture s'est refermée : l'alerte est résolue.")
	default:
		refuser(http.StatusUnprocessableEntity, "sans_rappel", "Cette alerte n'a pas de rappel.")
	}
}

// vueAlerte : l'alerte et sa gravité, déduite et jamais enregistrée (E06 AD-12).
type vueAlerte struct {
	alertes.Alerte
	Gravite string `json:"gravite"`
}
