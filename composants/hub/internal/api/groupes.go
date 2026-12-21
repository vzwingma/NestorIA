package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
)

// motifCoupeeAuMur : lumière murale injoignable dans un groupe (AD-21).
const motifCoupeeAuMur = "coupee_au_mur"

type vueGroupe struct {
	modele.Groupe
	Etat          modele.EtatGroupe `json:"etat"`
	Indisponibles []string          `json:"indisponibles"`
}

type vueResultat struct {
	EquipementID string   `json:"equipementId"`
	Resultat     string   `json:"resultat"`
	Motif        string   `json:"motif,omitempty"`
	DelaiMs      *float64 `json:"delaiMs,omitempty"`
}

func (s *Serveur) vueGroupe(g modele.Groupe) vueGroupe {
	etat, indisponibles := modele.CalculerEtatGroupe(g, s.Pilote.Etat)
	return vueGroupe{g, etat, indisponibles}
}

func (s *Serveur) trouverGroupe(id string) (modele.Groupe, bool) {
	for _, g := range s.Groupes {
		if g.ID == id {
			return g, true
		}
	}
	return modele.Groupe{}, false
}

func (s *Serveur) listerGroupes(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	out := make([]vueGroupe, 0, len(s.Groupes))
	for _, g := range s.Groupes {
		out = append(out, s.vueGroupe(g))
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"groupes": out})
}

func (s *Serveur) lireGroupe(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	g, ok := s.trouverGroupe(r.PathValue("id"))
	if !ok {
		probleme(w, http.StatusNotFound, "introuvable", "Groupe inconnu.")
		return
	}
	ecrireJSON(w, http.StatusOK, s.vueGroupe(g))
}

// commanderGroupe commande chaque équipement final du groupe et journalise une
// ligne par équipement puis une pour le groupe (E01-REQ-12, E01-REQ-15, AD-22).
func (s *Serveur) commanderGroupe(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	id := r.PathValue("id")
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: "commande_groupe", GroupeID: id,
	}
	refuser := s.refus(w, &entree)
	g, ok := s.trouverGroupe(id)
	if !ok {
		refuser(http.StatusNotFound, "introuvable", "Groupe inconnu.")
		return
	}
	d, v, ok := validerDemande(w, r, &entree, refuser, g.Commandable, "Le groupe n'a pas cette capacité commandable.")
	if !ok || !s.journalPret(w, "groupe", g.ID, d.Capacite) {
		return
	}
	equipements := make([]modele.Equipement, 0, len(g.EquipementIDs))
	for _, eqID := range g.EquipementIDs {
		if e, ok := s.trouver(eqID); ok {
			equipements = append(equipements, e)
		}
	}
	commandeID, err := uuid.NewV7()
	if err != nil {
		refuser(http.StatusInternalServerError, "erreur_interne", "Commande impossible.")
		return
	}
	entree.CommandeID, entree.Capacite, entree.Valeur = commandeID.String(), string(d.Capacite), v

	resultats := pilotage.Diffuser(r.Context(), s.Pilote, pilotage.Ordres(equipements, d.Capacite, v))
	statut := http.StatusOK
	vues := make([]vueResultat, 0, len(resultats))
	for _, res := range resultats {
		vue := s.resultatMembre(res, recu)
		vues = append(vues, vue)
		if vue.Resultat != journal.ResultatSucces && vue.Motif != motifCoupeeAuMur {
			statut = http.StatusMultiStatus
		}
		membre := entree
		membre.Action, membre.GroupeID, membre.EquipementID = "commande", "", vue.EquipementID
		membre.Capacite, membre.Valeur = string(res.Capacite), res.Valeur
		membre.Resultat, membre.Motif, membre.DelaiMs = vue.Resultat, vue.Motif, vue.DelaiMs
		s.journaliser(membre)
	}
	delai := millisecondes(time.Since(recu))
	entree.Resultat, entree.DelaiMs = journal.ResultatSucces, &delai
	if statut == http.StatusMultiStatus {
		entree.Resultat, entree.Motif, entree.DelaiMs = journal.ResultatEchec, "membres_en_echec", nil
	}
	s.journaliser(entree)
	ecrireJSON(w, statut, map[string]any{
		"commandeId": entree.CommandeID, "groupe": s.vueGroupe(g), "resultats": vues, "delaiMs": delai,
	})
}

// resultatMembre traduit la réponse d'une passerelle en résultat de membre ;
// une lumière murale injoignable est coupée au mur, pas en échec (AD-21).
func (s *Serveur) resultatMembre(res pilotage.Resultat, recu time.Time) vueResultat {
	v := vueResultat{EquipementID: res.Equipement.ID, Resultat: journal.ResultatEchec}
	switch {
	case res.Err == nil:
		delai := millisecondes(res.Fin.Sub(recu))
		v.Resultat, v.DelaiMs = journal.ResultatSucces, &delai
	// Une passerelle qui refuse la commande d'une lumière qu'elle dit joignable
	// reste un échec.
	case errors.Is(res.Err, modele.ErrInjoignable) && res.Equipement.Murale &&
		s.Pilote.Etat(res.Equipement.ID).Disponibilite == modele.Injoignable:
		v.Resultat, v.Motif = journal.ResultatRefus, motifCoupeeAuMur
	case errors.Is(res.Err, modele.ErrRemplacee):
		v.Resultat, v.Motif = journal.ResultatRefus, "remplacee"
	case errors.Is(res.Err, modele.ErrSansAccuse):
		v.Motif = "sans_accuse"
	default:
		v.Motif = "injoignable"
		if !errors.Is(res.Err, modele.ErrInjoignable) {
			s.Log.Error("commande en échec", "equipement", res.Equipement.ID, "erreur", res.Err)
		}
	}
	return v
}
