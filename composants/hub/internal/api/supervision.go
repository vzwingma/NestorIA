package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/supervision"
)

func (s *Serveur) lireCarte(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	carte := s.Supervision.Carte()
	if distanteDe(r) != nil && carte.Maillage != nil {
		carte.Maillage = masquerMaillage(carte.Maillage)
	}
	ecrireJSON(w, http.StatusOK, carte)
}

// demanderMaillage répond sans attendre le relevé (AD-34).
func (s *Serveur) demanderMaillage(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: "releve_maillage",
	}
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible : relevé refusé", "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; relevé non demandé.")
		return
	}
	refuser := s.refus(w, &entree)
	switch err := s.Supervision.Demander(); {
	case errors.Is(err, supervision.ErrReleveEnCours):
		refuser(http.StatusConflict, "releve_en_cours", "Un relevé du maillage est déjà en cours.")
	case err != nil:
		refuser(http.StatusServiceUnavailable, "injoignable", "La passerelle Zigbee ne répond pas.")
	default:
		entree.Resultat = journal.ResultatSucces
		s.journaliser(entree)
		w.WriteHeader(http.StatusAccepted)
	}
}
