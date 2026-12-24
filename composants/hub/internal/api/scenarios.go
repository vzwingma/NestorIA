package api

// Scénarios : consultation et activation (story 3.2, E03 AD-14 et AD-18).

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
)

// listerScenarios : une lecture suffit au synoptique (AD-18).
func (s *Serveur) listerScenarios(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	ecrireJSON(w, http.StatusOK, map[string]any{"phases": s.Phases.Cycle(), "scenarios": s.Scenarios.Lister()})
}

// choisirEtatScenario suit les règles du mode (AD-6) : chaque demande est
// journalisée, refus compris.
func (s *Serveur) choisirEtatScenario(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	id := r.PathValue("id")
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: "etat_scenario", ScenarioID: id,
		CommandeID: commandeDe(r),
	}
	refuser := s.refus(w, &entree)
	if rev.Role != jeton.RoleAdmin {
		refuser(http.StatusForbidden, "role_insuffisant", "Seul un administrateur active ou désactive un scénario.")
		return
	}
	if !s.Scenarios.Existe(id) {
		refuser(http.StatusNotFound, "introuvable", "Scénario inconnu.")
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
	// AD-14 d'E01 : rien ne change si la demande ne peut pas être journalisée.
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible : scénario inchangé", "scenario", s.Noms.De(id), "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; rien n'est changé.")
		return
	}
	// Une valeur non textuelle devient « », inconnue.
	valeur, _ := d.Valeur.(string)
	vue, err := s.Scenarios.Choisir(id, valeur)
	if errors.Is(err, scenarios.ErrValeur) {
		refuser(http.StatusUnprocessableEntity, "valeur_invalide", "Valeur attendue : « actif » ou « inactif ».")
		return
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(entree)
	ecrireJSON(w, http.StatusOK, vue)
}
