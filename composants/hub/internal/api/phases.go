package api

// Mode, réglage Été et jours fériés (story 3.1, E03 AD-3 et AD-6).

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
)

// Années dont les jours fériés sont publiés.
const (
	anneeMin = 2000
	anneeMax = 2099
)

type demandeValeur struct {
	Valeur any `json:"valeur"`
}

func (s *Serveur) choisirMode(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	s.choisir(w, r, rev, phases.CleMode)
}

func (s *Serveur) choisirEte(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	s.choisir(w, r, rev, phases.CleEte)
}

// choisir applique une demande d'administrateur ; chaque demande est
// journalisée, refus compris (E03-REQ-17, INV-6). Aucun équipement n'est
// commandé.
func (s *Serveur) choisir(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications, cle string) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: cle, CommandeID: commandeDe(r),
	}
	refuser := s.refus(w, &entree)
	if rev.Role != jeton.RoleAdmin {
		refuser(http.StatusForbidden, "role_insuffisant", "Seul un administrateur change le mode ou l'Été.")
		return
	}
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
		refuser(http.StatusBadRequest, "requete_invalide", "Corps attendu : {\"valeur\": ...}.")
		return
	}
	entree.Valeur = d.Valeur
	// Une valeur non textuelle devient « », inconnue.
	valeur, _ := d.Valeur.(string)
	// AD-14 : rien ne change si la demande ne peut pas être journalisée.
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible : réglage inchangé", "cle", cle, "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; rien n'est changé.")
		return
	}
	statut, err := s.Phases.Choisir(cle, valeur)
	if err != nil {
		attendu := "« normal » ou « vacances »"
		if cle == phases.CleEte {
			attendu = "« actif » ou « inactif »"
		}
		refuser(http.StatusUnprocessableEntity, "valeur_invalide", "Valeur attendue : "+attendu+".")
		return
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(entree)
	ecrireJSON(w, http.StatusOK, statut)
}

func (s *Serveur) listerJoursFeries(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	q := r.URL.Query()
	var annee int
	if q.Has("annee") {
		v, err := strconv.Atoi(q.Get("annee"))
		if err != nil || v < anneeMin || v > anneeMax {
			probleme(w, http.StatusUnprocessableEntity, "valeur_invalide", "« annee » attend une année de 2000 à 2099.")
			return
		}
		annee = v
	} else {
		annee = s.Phases.AnneeEnCours()
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"annee": annee, "joursFeries": phases.JoursFeries(annee)})
}
