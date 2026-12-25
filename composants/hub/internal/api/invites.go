package api

// Invités (E07) : créés, listés et retirés par un administrateur ; un code
// s'échange contre un pass. Ni l'un ni l'autre n'est journalisé.

import (
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
)

const (
	cheminEchange = "/api/v1/invites/echange"
	cheminCle     = "/api/v1/invites/cle"
	repereMax     = 30
)

// sansPass : ce qu'AWS demande pour un invité qui n'a pas encore de pass.
var sansPass = map[string]bool{cheminEchange: true, cheminCle: true}

type vueInvite struct {
	ID        string       `json:"id"`
	Repere    string       `json:"repere,omitempty"`
	CreeLe    time.Time    `json:"creeLe"`
	FinLe     time.Time    `json:"finLe"`
	Present   bool         `json:"present"`
	Etat      invites.Etat `json:"etat"`
	CodeFinLe *time.Time   `json:"codeFinLe,omitempty"` // code pas encore utilisé
}

func (s *Serveur) vueInvite(i invites.Invite) vueInvite {
	v := vueInvite{ID: i.ID, Repere: i.Repere, CreeLe: i.CreeLe, FinLe: i.FinLe, Present: i.Present, Etat: i.EtatA(s.Invites.Maintenant())}
	if i.Code != "" {
		v.CodeFinLe = &i.CodeFinLe
	}
	return v
}

func (s *Serveur) listerInvites(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	vues := []vueInvite{}
	for _, i := range s.Invites.Lister() {
		vues = append(vues, s.vueInvite(i))
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"invites": vues})
}

// entreeInvite : une ligne de journal par création, code, entrée et retrait.
func (s *Serveur) entreeInvite(r *http.Request, rev *jeton.Revendications, action string) *journal.Entree {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	return &journal.Entree{
		Heure: recu, Type: "securite", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: action, CommandeID: commandeDe(r),
	}
}

// lireCorps répond et journalise un corps refusé ; faux dans ce cas.
func (s *Serveur) lireCorps(w http.ResponseWriter, r *http.Request, entree *journal.Entree, d any, valide func() bool, attendu string) bool {
	err := lireObjet(w, r, d)
	var tropGrand *http.MaxBytesError
	switch {
	case errors.As(err, &tropGrand):
		s.refus(w, entree)(http.StatusRequestEntityTooLarge, "corps_trop_grand", "Corps de "+strconv.Itoa(corpsMax)+" octets au plus.")
	case err != nil || !valide():
		s.refus(w, entree)(http.StatusBadRequest, "requete_invalide", "Corps attendu : "+attendu+".")
	case s.Journal.Pret() != nil:
		// E03 AD-14 : rien ne change si la demande ne peut pas être journalisée.
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; rien n'est changé.")
	default:
		return true
	}
	return false
}

func (s *Serveur) refuserInvite(w http.ResponseWriter, entree *journal.Entree, err error) {
	refuser := s.refus(w, entree)
	switch {
	case errors.Is(err, invites.ErrInconnu):
		refuser(http.StatusNotFound, "introuvable", "Cet invité n'existe pas ou n'a plus accès.")
	case errors.Is(err, invites.ErrTrop):
		refuser(http.StatusConflict, "trop_d_invites", "Retirez d'abord un invité : "+strconv.Itoa(invites.Max)+" au plus.")
	case errors.Is(err, invites.ErrHorloge):
		refuser(http.StatusServiceUnavailable, "horloge_non_synchronisee", "Le hub n'est pas à l'heure : aucun accès ne peut être créé.")
	case errors.Is(err, invites.ErrCode):
		refuser(http.StatusUnauthorized, "code_invalide", "Ce code a déjà servi ou n'est plus valable.")
	default:
		s.Log.Error("invités non enregistrés", "erreur", err)
		refuser(http.StatusInternalServerError, "erreur_interne", "La demande n'a pas pu être enregistrée.")
	}
}

// donnerCode répond l'invité et le code de son QR code.
func (s *Serveur) donnerCode(w http.ResponseWriter, entree *journal.Entree, statut int, i invites.Invite, code string) {
	entree.Valeur, entree.Resultat = i.ID, journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, statut, map[string]any{"invite": s.vueInvite(i), "code": code, "codeFinLe": i.CodeFinLe})
}

func (s *Serveur) creerInvite(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeInvite(r, rev, "invite_cree")
	var d struct {
		Repere  string `json:"repere"`
		Jours   int    `json:"jours"`
		Present *bool  `json:"present"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool {
		d.Repere = strings.TrimSpace(d.Repere)
		return d.Present != nil && slices.Contains(invites.Durees, d.Jours) && utf8.RuneCountInString(d.Repere) <= repereMax
	}, `{"jours": 1, 3, 7 ou 30, "present": true, "repere": 30 caractères au plus}`) {
		return
	}
	i, code, err := s.Invites.Creer(d.Repere, rev.Subject, d.Jours, *d.Present)
	if err != nil {
		s.refuserInvite(w, entree, err)
		return
	}
	s.donnerCode(w, entree, http.StatusCreated, i, code)
}

func (s *Serveur) renouvelerCode(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeInvite(r, rev, "invite_code")
	entree.Valeur = r.PathValue("id")
	if !s.lireCorps(w, r, entree, &struct{}{}, func() bool { return true }, "{}") {
		return
	}
	i, code, err := s.Invites.Recoder(r.PathValue("id"))
	if err != nil {
		s.refuserInvite(w, entree, err)
		return
	}
	s.donnerCode(w, entree, http.StatusOK, i, code)
}

func (s *Serveur) retirerInvite(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeInvite(r, rev, "invite_retire")
	entree.Valeur = r.PathValue("id")
	var d struct {
		Etat string `json:"etat"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool { return d.Etat == string(invites.Retire) }, `{"etat": "retire"}`) {
		return
	}
	i, err := s.Invites.Retirer(r.PathValue("id"))
	if err != nil {
		s.refuserInvite(w, entree, err)
		return
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, http.StatusOK, s.vueInvite(i))
}

// echangerCode rend le pass d'un invité (E07-REQ-03) : le code fait foi, quel
// que soit l'appelant.
func (s *Serveur) echangerCode(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeInvite(r, rev, "invite_relie")
	var d struct {
		Code string `json:"code"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool { return d.Code != "" }, `{"code": "…"}`) {
		return
	}
	i, pass, err := s.Invites.Echanger(d.Code)
	if err != nil {
		s.refuserInvite(w, entree, err)
		return
	}
	entree.Auteur = &journal.Auteur{Sujet: i.ID, Role: jeton.RoleInvite}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, http.StatusOK, map[string]any{"pass": pass, "finLe": i.FinLe})
}

// lireCle : la clé publique des codes et des pass, pour qu'AWS écarte les faux
// sans déranger la maison (E07 AD-3).
func (s *Serveur) lireCle(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	cle := s.Jetons.Cle
	ecrireJSON(w, http.StatusOK, map[string]any{"kid": cle.KID, "cle": base64.StdEncoding.EncodeToString(cle.Publique), "emetteur": s.Jetons.HubID})
}

// refuserPass : comme pour un rôle insuffisant, une lecture refusée ne va que
// dans les logs, car la page d'un invité retiré peut la répéter.
func (s *Serveur) refuserPass(w http.ResponseWriter, r *http.Request, d *Distante) {
	if r.Method == http.MethodGet {
		s.Log.Warn("lecture refusée : pass invité terminé ou retiré", "chemin", r.URL.Path)
	} else {
		s.journaliser(journal.Entree{
			Heure: d.Recu, Type: "securite", Origine: origine(r, nil), Nature: journal.NatureHumain,
			Action: "requete_refusee " + r.Method + " " + r.URL.Path, CommandeID: d.CommandeID,
			Resultat: journal.ResultatRefus, Motif: "pass_termine",
		})
	}
	probleme(w, http.StatusUnauthorized, "pass_termine", "Cet accès invité est terminé.")
}
