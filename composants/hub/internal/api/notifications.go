package api

// Notifications des téléphones (E06 AD-41 à AD-46) : réservées aux
// administrateurs. L'adresse d'envoi n'est jamais relue ni journalisée.

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
)

// adresseMax : longueur d'une adresse d'envoi.
const adresseMax = 1024

const (
	motifNonReglees  = "notifications_non_reglees"
	detailNonReglees = "La clé Firebase n'est pas réglée sur le hub."
)

// reserve refuse tout autre rôle qu'administrateur.
func reserve(w http.ResponseWriter, rev *jeton.Revendications) bool {
	if rev.Role != jeton.RoleAdmin {
		probleme(w, http.StatusForbidden, "role_insuffisant", "Les notifications sont réservées aux administrateurs.")
		return false
	}
	return true
}

func (s *Serveur) notificationsReglees() bool {
	return s.Notifications != nil && s.Notifications.Reglees()
}

func (s *Serveur) lireNotifications(w http.ResponseWriter, _ *http.Request, rev *jeton.Revendications) {
	if !reserve(w, rev) {
		return
	}
	appareils := []notifications.Appareil{}
	if s.Notifications != nil {
		appareils = s.Notifications.Appareils()
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"reglees": s.notificationsReglees(), "appareils": appareils})
}

// inscrireAppareil inscrit, renouvelle ou coupe un téléphone ; la demande est
// journalisée, sans l'adresse (INV-6).
func (s *Serveur) inscrireAppareil(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: "notifications", CommandeID: commandeDe(r),
	}
	refuser := s.refus(w, &entree)
	if rev.Role != jeton.RoleAdmin {
		refuser(http.StatusForbidden, "role_insuffisant", "Les notifications sont réservées aux administrateurs.")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		refuser(http.StatusBadRequest, "requete_invalide", "L'identifiant du téléphone est un UUID.")
		return
	}
	var d struct {
		Adresse *string `json:"adresse"`
		Actives *bool   `json:"actives"`
	}
	err = lireObjet(w, r, &d)
	var tropGrand *http.MaxBytesError
	if errors.As(err, &tropGrand) {
		refuser(http.StatusRequestEntityTooLarge, "corps_trop_grand", "Corps de "+strconv.Itoa(corpsMax)+" octets au plus.")
		return
	}
	if err != nil || d.Adresse == nil || d.Actives == nil || *d.Adresse == "" || len(*d.Adresse) > adresseMax {
		refuser(http.StatusBadRequest, "requete_invalide", "Corps attendu : {\"adresse\": \"…\", \"actives\": true}.")
		return
	}
	if !s.notificationsReglees() {
		refuser(http.StatusServiceUnavailable, motifNonReglees, detailNonReglees)
		return
	}
	entree.Valeur = *d.Actives
	// E03 AD-14 : rien ne change si la demande ne peut pas être journalisée.
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible", "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; rien n'est changé.")
		return
	}
	a, err := s.Notifications.Inscrire(id.String(), *d.Adresse, *d.Actives, rev.Subject)
	if err != nil {
		s.Log.Error("inscription d'un téléphone non enregistrée", "erreur", err)
		refuser(http.StatusInternalServerError, "erreur_interne", "L'inscription n'a pas pu être enregistrée.")
		return
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(entree)
	ecrireJSON(w, http.StatusOK, a)
}

func (s *Serveur) essayerNotification(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	if !reserve(w, rev) {
		return
	}
	if !s.notificationsReglees() {
		probleme(w, http.StatusServiceUnavailable, motifNonReglees, detailNonReglees)
		return
	}
	err := s.Notifications.Essayer(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, notifications.ErrNonInscrit):
		probleme(w, http.StatusNotFound, "introuvable", "Ce téléphone n'est pas inscrit.")
	case err != nil:
		probleme(w, http.StatusBadGateway, "envoi_refuse", "Firebase a refusé la notification d'essai.")
	default:
		ecrireJSON(w, http.StatusOK, map[string]bool{"envoye": true})
	}
}
