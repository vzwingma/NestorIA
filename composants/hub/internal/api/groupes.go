package api

import (
	"net/http"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type vueGroupe struct {
	modele.Groupe
	Etat          modele.EtatGroupe `json:"etat"`
	Indisponibles []string          `json:"indisponibles"`
}

type vueResultat struct {
	EquipementID string            `json:"equipementId"`
	Resultat     string            `json:"resultat"`
	Motif        string            `json:"motif,omitempty"`
	DelaiMs      *float64          `json:"delaiMs,omitempty"`
	Mouvement    *modele.Mouvement `json:"mouvement,omitempty"`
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
	ecrireJSON(w, http.StatusOK, map[string]any{"groupes": s.vuesGroupes()})
}

func (s *Serveur) vuesGroupes() []vueGroupe {
	out := make([]vueGroupe, 0, len(s.Groupes))
	for _, g := range s.Groupes {
		out = append(out, s.vueGroupe(g))
	}
	return out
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
		CommandeID: commandeDe(r),
	}
	g, ok := s.trouverGroupe(id)
	if !ok {
		repondreRefus(w, s.commandes().Refuser(&entree, commandes.Introuvable, "Groupe inconnu."))
		return
	}
	d, v, ok := s.validerDemande(w, r, &entree, g.Commandable, "Le groupe n'a pas cette capacité commandable.")
	if !ok {
		return
	}
	equipements := make([]modele.Equipement, 0, len(g.EquipementIDs))
	for _, eqID := range g.EquipementIDs {
		if e, ok := s.trouver(eqID); ok {
			equipements = append(equipements, e)
		}
	}
	res, refus := s.commandes().ExecuterGroupe(r.Context(), &entree, equipements, d.Capacite, v, recu)
	if refus != nil {
		repondreRefus(w, refus)
		return
	}
	statut := http.StatusOK
	switch {
	case res.EnEchec:
		statut = http.StatusMultiStatus
	case res.EnMouvement:
		statut = http.StatusAccepted
	}
	vues := make([]vueResultat, 0, len(res.Membres))
	for _, m := range res.Membres {
		vues = append(vues, vueResultat(m))
	}
	ecrireJSON(w, statut, map[string]any{
		"commandeId": entree.CommandeID, "groupe": s.vueGroupe(g), "resultats": vues, "delaiMs": res.DelaiMs,
	})
}
