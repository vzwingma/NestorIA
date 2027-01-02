package api

// Demandes d'un assistant, aujourd'hui Muse (E09 AD-25 à AD-31) : il n'ouvre
// que les routes de cette page, selon les droits que la personne lui a donnés.
// Les lumières partent tout de suite ; les volets attendent le code que le hub
// envoie sur le téléphone de la personne, et que l'assistant ne voit jamais.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
)

// Droits d'un assistant, un par famille de commandes (E09 AD-25).
const (
	DroitLumieres = "lumieres"
	DroitVolets   = "volets"
)

const (
	canalIA            = "ia"
	actionDemande      = "demande_volets"
	motifCodeFaux      = "code_faux"
	motifDemandeEchue  = "expiree"
	dureeDemandeDefaut = 15 * time.Minute
	essaisMax          = 3
	// Un message piégé ne fait pas clignoter la maison (E09 AD-26).
	commandesMax     = 20
	fenetreCommandes = 10 * time.Minute
	attenteCode      = 5 * time.Second
	attenteAnnonce   = 30 * time.Second
)

// routesAssistant : les routes ordinaires ouvertes à un assistant, et le
// gestionnaire qui en contrôle la cible. Les autres sont marquées « Assistant ».
func (s *Serveur) routesAssistant() map[string]func(http.ResponseWriter, *http.Request, *jeton.Revendications) {
	return map[string]func(http.ResponseWriter, *http.Request, *jeton.Revendications){
		"GET /api/v1/maison":                      s.lireMaison,
		"POST /api/v1/equipements/{id}/commandes": s.commanderLumieres(s.commander),
		"POST /api/v1/groupes/{id}/commandes":     s.commanderLumieres(s.commanderGroupe),
	}
}

// demandeVolets attend son code. Elle est figée : confirmer n'en change rien.
type demandeVolets struct {
	entree journal.Entree
	cible  cible
	valeur any // telle que demandée ; contrôlée à nouveau à l'exécution
	code   string
	essais int
	expire *time.Timer
}

// demandes en attente, une par personne, et rythme des commandes.
type demandes struct {
	mu       sync.Mutex
	attente  map[string]*demandeVolets
	recentes []time.Time
}

// cible d'une commande : un équipement, ou ceux d'un groupe.
type cible struct {
	nom, famille string
	groupe       bool
	membres      []modele.Equipement
}

// trouverCible cherche un équipement, puis un groupe ; sa famille est vide si
// aucun droit ne l'ouvre.
func (s *Serveur) trouverCible(id string) (cible, bool) {
	if e, ok := s.trouver(id); ok {
		c := cible{nom: e.Nom, membres: []modele.Equipement{e}}
		switch e.Type {
		case modele.Lumiere, modele.LumiereSwitch:
			c.famille = DroitLumieres
		case modele.Volet:
			c.famille = DroitVolets
		}
		return c, true
	}
	g, ok := s.trouverGroupe(id)
	if !ok {
		return cible{}, false
	}
	c := cible{nom: g.Nom, groupe: true}
	if f := string(g.Famille); f == DroitLumieres || f == DroitVolets {
		c.famille = f
	}
	for _, membre := range g.EquipementIDs {
		if e, ok := s.trouver(membre); ok {
			c.membres = append(c.membres, e)
		}
	}
	return c, true
}

// accorder dit si l'assistant peut agir sur une cible de cette famille, et
// répond le refus sinon.
func (s *Serveur) accorder(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications, c cible, famille string) bool {
	refus := s.refus(w, s.entreeAssistant(r, rev, "requete_refusee "+r.Method+" "+r.URL.Path))
	switch {
	case c.famille != famille || !slices.Contains(distanteDe(r).Droits, famille):
		refus(http.StatusForbidden, "hors_perimetre_distant", "Cette commande n'est pas accordée à l'assistant.")
	case !s.demandes.admettre(time.Now()):
		refus(http.StatusTooManyRequests, "trop_de_commandes", "Trop de commandes en dix minutes ; réessayez plus tard.")
	default:
		return true
	}
	return false
}

func (d *demandes) admettre(maintenant time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.recentes = slices.DeleteFunc(d.recentes, func(t time.Time) bool { return maintenant.Sub(t) >= fenetreCommandes })
	if len(d.recentes) >= commandesMax {
		return false
	}
	d.recentes = append(d.recentes, maintenant)
	return true
}

func (s *Serveur) entreeAssistant(r *http.Request, rev *jeton.Revendications, action string) *journal.Entree {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	return &journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: nature(r), Action: action, CommandeID: commandeDe(r),
	}
}

// commanderLumieres laisse passer une commande de lumières vers la route
// ordinaire, puis l'annonce aux adultes (E09 AD-28, AD-30).
func (s *Serveur) commanderLumieres(commander func(http.ResponseWriter, *http.Request, *jeton.Revendications)) func(http.ResponseWriter, *http.Request, *jeton.Revendications) {
	return func(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
		c, ok := s.trouverCible(r.PathValue("id"))
		if !ok {
			repondreRefus(w, s.commandes().Refuser(s.entreeAssistant(r, rev, "commande"), commandes.Introuvable, "Équipement ou groupe inconnu."))
			return
		}
		if !s.accorder(w, r, rev, c, DroitLumieres) {
			return
		}
		rep := &reponseDistante{entetes: w.Header(), statut: http.StatusOK}
		commander(rep, r, rev)
		w.WriteHeader(rep.statut)
		_, _ = w.Write(rep.corps.Bytes())
		// Une demande mal formée n'a rien touché : rien à annoncer.
		if rep.statut < http.StatusBadRequest || rep.statut >= http.StatusInternalServerError {
			var d demandeCommande
			_ = json.Unmarshal(distanteDe(r).Corps, &d)
			s.annoncer(rev.Subject, commandeDe(r), c.nom+" : "+resultatLumieres(c, d, rep.statut)+".")
		}
	}
}

func resultatLumieres(c cible, d demandeCommande, statut int) string {
	pluriel := ""
	if c.groupe {
		pluriel = "s"
	}
	texte := fmt.Sprintf("réglée%s à %v %%", pluriel, d.Valeur)
	switch d.Valeur {
	case true:
		texte = "allumée" + pluriel
	case false:
		texte = "éteinte" + pluriel
	}
	return avecIssue(texte, statut)
}

func avecIssue(texte string, statut int) string {
	switch {
	case statut >= http.StatusInternalServerError:
		return "commande non confirmée"
	case statut == http.StatusMultiStatus:
		return texte + ", mais un équipement au moins n'a pas suivi"
	}
	return texte
}

// annoncer prévient les adultes d'une action de l'assistant, sans retenir la
// réponse : une notification perdue n'annule rien, le journal la garde.
func (s *Serveur) annoncer(sujet, etiquette, texte string) {
	if s.Notifications == nil {
		return
	}
	go func() {
		ctx, annuler := context.WithTimeout(context.Background(), attenteAnnonce)
		defer annuler()
		for titre, pour := range map[string]func(string) bool{
			"Muse, à votre demande":                func(t string) bool { return t == sujet },
			"Muse, à la demande de l'autre adulte": func(t string) bool { return t != sujet },
		} {
			s.Notifications.Annoncer(ctx, notifications.Annonce{Titre: titre, Corps: texte, Etiquette: etiquette, Pour: pour})
		}
	}()
}

type vueDemande struct {
	ID       string         `json:"id"`
	ExpireLe time.Time      `json:"expireLe"`
	Volets   []voletDemande `json:"volets"`
}

type voletDemande struct {
	EquipementID string `json:"equipementId"`
	Nom          string `json:"nom"`
	// Position actuelle, absente si elle est inconnue.
	Position any `json:"position,omitempty"`
	Demandee any `json:"demandee"`
}

// demanderVolets prépare un mouvement et envoie son code à la personne ; rien
// ne bouge (E09 AD-29).
func (s *Serveur) demanderVolets(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAssistant(r, rev, actionDemande)
	var d struct {
		CibleID  string `json:"cibleId"`
		Position any    `json:"position"`
	}
	if err := lireObjet(w, r, &d); err != nil || d.Position == nil {
		repondreRefus(w, s.commandes().Refuser(entree, commandes.RequeteInvalide, "Corps attendu : {\"cibleId\": ..., \"position\": ...}."))
		return
	}
	c, ok := s.trouverCible(d.CibleID)
	if !ok {
		repondreRefus(w, s.commandes().Refuser(entree, commandes.Introuvable, "Volet ou groupe inconnu."))
		return
	}
	if !s.accorder(w, r, rev, c, DroitVolets) {
		return
	}
	entree.EquipementID = d.CibleID
	if c.groupe {
		entree.EquipementID, entree.GroupeID = "", d.CibleID
	}
	v, refus := s.commandes().Controler(entree, modele.Position, d.Position, func(modele.Capacite) bool { return true }, "")
	if refus != nil {
		repondreRefus(w, refus)
		return
	}
	code, err := tirerCode()
	if err != nil {
		repondreRefus(w, s.commandes().Refuser(entree, commandes.ErreurInterne, "Demande impossible."))
		return
	}
	duree := s.DureeDemandes
	if duree == 0 {
		duree = dureeDemandeDefaut
	}
	if !s.envoyerCode(r.Context(), rev.Subject, commandeDe(r), c.nom, v, code) {
		s.refus(w, entree)(http.StatusServiceUnavailable, "notification_impossible", "Le code n'a pu être envoyé à aucun téléphone de cette personne.")
		return
	}
	vue := vueDemande{ID: commandeDe(r), ExpireLe: time.Now().Add(duree).UTC().Truncate(time.Second)}
	for _, e := range c.membres {
		vue.Volets = append(vue.Volets, voletDemande{e.ID, e.Nom, s.Pilote.Etat(e.ID).Etat[modele.Position], v})
	}
	entree.Resultat = journal.ResultatSucces
	s.journaliser(*entree)
	s.retenir(rev.Subject, &demandeVolets{entree: *entree, cible: c, valeur: d.Position, code: code}, duree)
	ecrireJSON(w, http.StatusAccepted, vue)
}

func tirerCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(10_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%04d", n), nil
}

// envoyerCode : ni l'assistant, ni le journal, ni les logs ne voient le code.
func (s *Serveur) envoyerCode(ctx context.Context, sujet, etiquette, nom string, position any, code string) bool {
	if s.Notifications == nil {
		return false
	}
	ctx, annuler := context.WithTimeout(ctx, attenteCode)
	defer annuler()
	return s.Notifications.Annoncer(ctx, notifications.Annonce{
		Titre: "Code " + code, Corps: nom + " : " + textePosition(position) + ". Donnez ce code à Muse pour confirmer.",
		Etiquette: etiquette, Sonore: true, Pour: func(t string) bool { return t == sujet },
	}) > 0
}

func textePosition(v any) string {
	switch fmt.Sprint(v) {
	case "0":
		return "fermer"
	case "100":
		return "ouvrir"
	}
	return fmt.Sprintf("mettre à %v %%", v)
}

// retenir remplace la demande précédente de la même personne.
func (s *Serveur) retenir(sujet string, d *demandeVolets, duree time.Duration) {
	s.demandes.mu.Lock()
	defer s.demandes.mu.Unlock()
	if s.demandes.attente == nil {
		s.demandes.attente = map[string]*demandeVolets{}
	}
	if ancienne := s.demandes.attente[sujet]; ancienne != nil {
		ancienne.expire.Stop()
		s.clore(ancienne, commandes.Remplacee)
	}
	s.demandes.attente[sujet] = d
	d.expire = time.AfterFunc(duree, func() {
		s.demandes.mu.Lock()
		defer s.demandes.mu.Unlock()
		if s.demandes.attente[sujet] == d {
			delete(s.demandes.attente, sujet)
			s.clore(d, motifDemandeEchue)
		}
	})
}

// clore journalise la fin d'une demande qui n'a rien fait bouger.
func (s *Serveur) clore(d *demandeVolets, motif string) {
	e := d.entree
	e.Heure, e.Resultat, e.Motif = time.Now(), journal.ResultatRefus, motif
	s.journaliser(e)
}

// confirmerVolets exécute la demande en attente, une seule fois.
func (s *Serveur) confirmerVolets(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAssistant(r, rev, actionDemande)
	var corps struct {
		Code string `json:"code"`
	}
	if err := lireObjet(w, r, &corps); err != nil || corps.Code == "" {
		repondreRefus(w, s.commandes().Refuser(entree, commandes.RequeteInvalide, "Corps attendu : {\"code\": \"...\"}."))
		return
	}
	if !slices.Contains(distanteDe(r).Droits, DroitVolets) {
		s.refus(w, entree)(http.StatusForbidden, "hors_perimetre_distant", "Cette commande n'est pas accordée à l'assistant.")
		return
	}
	d, trouvee := s.demandes.prendre(rev.Subject, corps.Code)
	switch {
	case !trouvee:
		s.refus(w, entree)(http.StatusNotFound, "demande_absente", "Aucune demande en attente : elle a expiré, ou a déjà servi. Refaites la demande.")
		return
	case d.code != corps.Code:
		// Même identifiant que la demande, pour les relier au journal.
		*entree = d.entree
		entree.Heure = time.Now()
		s.refus(w, entree)(http.StatusUnprocessableEntity, motifCodeFaux, "Code faux. Après trois essais, la demande est annulée.")
		return
	}
	s.executerDemande(w, r, rev, d)
}

// prendre rend la demande de la personne. Elle la retire si le code est juste
// ou si les essais sont épuisés.
func (d *demandes) prendre(sujet, code string) (demandeVolets, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	a := d.attente[sujet]
	if a == nil {
		return demandeVolets{}, false
	}
	a.essais++
	if a.code == code || a.essais >= essaisMax {
		a.expire.Stop()
		delete(d.attente, sujet)
	}
	return *a, true
}

func (s *Serveur) executerDemande(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications, d demandeVolets) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	entree := d.entree
	entree.Heure, entree.Action, entree.Resultat = recu, "commande", ""
	// Un journal plein entre-temps arrête tout, comme pour une commande directe.
	v, refus := s.commandes().Controler(&entree, modele.Position, d.valeur, func(modele.Capacite) bool { return true }, "")
	if refus != nil {
		repondreRefus(w, refus)
		return
	}
	statut, resultats := http.StatusAccepted, []vueResultat{}
	if d.cible.groupe {
		entree.Action = "commande_groupe"
		res, refus := s.commandes().ExecuterGroupe(r.Context(), &entree, d.cible.membres, modele.Position, v, recu)
		if refus != nil {
			repondreRefus(w, refus)
			return
		}
		if res.EnEchec {
			statut = http.StatusMultiStatus
		}
		for _, m := range res.Membres {
			resultats = append(resultats, vueResultat(m))
		}
	} else {
		e := d.cible.membres[0]
		_, _, delai, refus := s.commandes().Executer(r.Context(), &entree, e, modele.Position, v, recu)
		if refus != nil {
			s.annoncer(rev.Subject, entree.CommandeID, d.cible.nom+" : "+avecIssue("", http.StatusServiceUnavailable)+".")
			repondreRefus(w, refus)
			return
		}
		resultats = append(resultats, vueResultat{EquipementID: e.ID, Resultat: journal.ResultatSucces, DelaiMs: &delai, Mouvement: s.Pilote.Etat(e.ID).Mouvement})
	}
	s.annoncer(rev.Subject, entree.CommandeID, d.cible.nom+" : "+avecIssue(textePosition(v)+", confirmé par code", statut)+".")
	ecrireJSON(w, statut, map[string]any{"id": entree.CommandeID, "resultats": resultats})
}

// assistantSeulement répond à une route d'assistant appelée autrement.
func assistantSeulement(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	probleme(w, http.StatusForbidden, "assistant_seulement", "Cette route ne sert qu'à un assistant ; commandez le volet directement.")
}
