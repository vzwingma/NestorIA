package api

// Appareils (E05 AD-50 à AD-57) : un code affiché en QR code s'échange, sur le
// Wi-Fi et en HTTPS, contre le jeton d'un téléphone. Ni code ni jeton au journal.

import (
	"errors"
	"net/http"
	"net/mail"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	cheminAppairage   = "/api/v1/appareils/echange"
	cheminAssociation = "/api/v1/comptes/association"
	// CompteSansProfil : motif de refus d'un compte que le hub ne connaît pas.
	CompteSansProfil = "compte_sans_profil"
	// courrielMax : longueur d'une adresse de courriel, en caractères.
	courrielMax = 254
)

type vueProfilChoix struct {
	ID      string         `json:"id"`
	Alias   string         `json:"alias,omitempty"`
	Couleur modele.Couleur `json:"couleur"`
	Role    modele.Role    `json:"role"`
	// Courriel : à l'administrateur seulement (AD-83).
	Courriel string `json:"courriel,omitempty"`
}

type vueAppareil struct {
	ID        string         `json:"id"`
	ProfilID  string         `json:"profilId,omitempty"`
	Nom       string         `json:"nom,omitempty"`
	Etat      appareils.Etat `json:"etat"`
	CreeLe    time.Time      `json:"creeLe"`
	CodeFinLe *time.Time     `json:"codeFinLe,omitempty"`
	RelieLe   *time.Time     `json:"relieLe,omitempty"`
	VuLe      *time.Time     `json:"vuLe,omitempty"`
	FinLe     *time.Time     `json:"finLe,omitempty"`
	// Courriel de la personne, dans la liste de l'administrateur seulement.
	Courriel string `json:"courriel,omitempty"`
	// Reconnu : ce téléphone compte dans la présence (AD-80, AD-82).
	Reconnu bool `json:"reconnu,omitempty"`
}

func siPosee(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (s *Serveur) vueAppareil(a appareils.Appareil) vueAppareil {
	return vueAppareil{
		ID: a.ID, ProfilID: s.Config.Profils.De(a.Sujet).ID, Nom: a.Nom, Etat: a.EtatA(s.Appareils.Maintenant()),
		CreeLe: a.CreeLe, CodeFinLe: siPosee(a.CodeFinLe), RelieLe: siPosee(a.RelieLe), VuLe: siPosee(a.VuLe), FinLe: siPosee(a.FinLe),
	}
}

func (s *Serveur) listerProfils(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	vues := []vueProfilChoix{}
	for _, p := range s.Config.Profils {
		vues = append(vues, vueProfilChoix{p.ID, p.Alias, p.Couleur, p.Role, s.courriel(p.Sujet)})
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"profils": vues})
}

func (s *Serveur) listerAppareils(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	vues := []vueAppareil{}
	for _, a := range s.Appareils.Lister() {
		v := s.vueAppareil(a)
		v.Courriel = s.courriel(a.Sujet)
		v.Reconnu = v.Etat == appareils.Relie && s.Appareils.Reconnu(a) && a.Sujet != appareils.SujetTablette
		vues = append(vues, v)
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"appareils": vues})
}

func (s *Serveur) courriel(sujet string) string {
	if s.Appareils == nil {
		return ""
	}
	return s.Appareils.Courriel(sujet)
}

// noterCourriel garde l'adresse Google qu'un appareil déclare pour sa personne
// (AD-83) : affichage seulement, jamais les droits. Ni au journal ni dans les
// logs.
func (s *Serveur) noterCourriel(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAppareil(r, rev, "profil_courriel")
	var d struct {
		Courriel string `json:"courriel"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool { return courrielValide(d.Courriel) }, `{"courriel": "…"}, 254 caractères au plus`) {
		return
	}
	change, err := s.Appareils.NoterCourriel(rev.Subject, d.Courriel)
	if err != nil {
		s.refuserAppareil(w, entree, err)
		return
	}
	// L'application le renvoie souvent : seul un changement va au journal.
	if change {
		entree.Resultat = journal.ResultatSucces
		s.journaliser(*entree)
	}
	w.WriteHeader(http.StatusNoContent)
}

// courrielValide : une adresse seule, sans nom ni chevrons.
func courrielValide(c string) bool {
	a, err := mail.ParseAddress(c)
	return err == nil && a.Address == c && utf8.RuneCountInString(c) <= courrielMax
}

// releverTelephone prend, à part, l'empreinte d'un téléphone qui vient de faire
// une requête sur le Wi-Fi (AD-81).
func (s *Serveur) releverTelephone(r *http.Request, id string) {
	if adresse, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		s.Appareils.Relever(id, adresse.Addr())
	}
}

func (s *Serveur) entreeAppareil(r *http.Request, rev *jeton.Revendications, action string) *journal.Entree {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	e := &journal.Entree{
		Heure: recu, Type: "securite", Origine: origine(r, rev), Nature: journal.NatureHumain,
		Action: action, CommandeID: commandeDe(r),
	}
	if rev != nil {
		e.Auteur = &journal.Auteur{Sujet: rev.Subject, Role: rev.Role}
	}
	return e
}

func (s *Serveur) refuserAppareil(w http.ResponseWriter, entree *journal.Entree, err error) {
	refuser := s.refus(w, entree)
	switch {
	case errors.Is(err, appareils.ErrTrop):
		refuser(http.StatusConflict, "trop_d_appareils", strconv.Itoa(appareils.Max)+" appareils au plus.")
	case errors.Is(err, appareils.ErrHorloge):
		refuser(http.StatusServiceUnavailable, "horloge_non_synchronisee", "Le hub n'est pas à l'heure : aucun accès ne peut être créé.")
	case errors.Is(err, appareils.ErrTicket):
		refuser(http.StatusUnauthorized, "code_invalide", "Ce ticket a déjà servi ou n'est plus valable.")
	case errors.Is(err, appareils.ErrCode):
		refuser(http.StatusUnauthorized, "code_invalide", "Ce code a déjà servi ou n'est plus valable.")
	default:
		s.Log.Error("appareils non enregistrés", "erreur", err)
		refuser(http.StatusInternalServerError, "erreur_interne", "La demande n'a pas pu être enregistrée.")
	}
}

// refuserHTTP : un jeton ou un code de téléphone présenté sans HTTPS.
func (s *Serveur) refuserHTTP(w http.ResponseWriter, r *http.Request, recu time.Time) {
	s.journaliser(journal.Entree{
		Heure: recu, Type: "securite", Origine: origine(r, nil), Nature: journal.NatureHumain,
		Action: "requete_refusee " + r.Method + " " + r.URL.Path, Resultat: journal.ResultatRefus, Motif: "https_obligatoire",
	})
	probleme(w, http.StatusForbidden, "https_obligatoire", "Un téléphone ne parle au hub qu'en HTTPS.")
}

// sansJeton sert la route où le code fait foi.
func (s *Serveur) sansJeton(h func(http.ResponseWriter, *http.Request, *jeton.Revendications)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h(w, r, nil)
	})
}

// creerAppareil crée un code, pour soi ou, pour un administrateur, pour autrui.
func (s *Serveur) creerAppareil(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAppareil(r, rev, "appareil_code")
	var d struct {
		ProfilID string `json:"profilId"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool { return true }, `{"profilId": "…"}, ou {} pour soi`) {
		return
	}
	sujet := rev.Subject
	if d.ProfilID == "" {
		if s.Config.Profils.De(sujet).ID == "" {
			s.refus(w, entree)(http.StatusNotFound, "introuvable", "Aucun profil pour cette personne.")
			return
		}
	} else {
		sujet = ""
		for _, p := range s.Config.Profils {
			if p.ID == d.ProfilID {
				sujet = p.Sujet
			}
		}
		if sujet != rev.Subject && !modele.Role(rev.Role).Suffit(modele.Administrateur) {
			s.refus(w, entree)(http.StatusForbidden, "role_insuffisant", "Seul un administrateur appaire le téléphone d'une autre personne.")
			return
		}
		if sujet == "" {
			s.refus(w, entree)(http.StatusNotFound, "introuvable", "Ce profil n'existe pas.")
			return
		}
	}
	a, code, err := s.Appareils.Creer(sujet, rev.Subject)
	if err != nil {
		s.refuserAppareil(w, entree, err)
		return
	}
	entree.Valeur, entree.Resultat = a.ID, journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, http.StatusCreated, map[string]any{"appareil": s.vueAppareil(a), "code": code, "codeFinLe": a.CodeFinLe})
}

// echangerAppairage rend le jeton d'un téléphone : le code fait foi.
func (s *Serveur) echangerAppairage(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	recu := time.Now()
	if distanteDe(r) == nil && r.TLS == nil {
		s.refuserHTTP(w, r, recu)
		return
	}
	entree := s.entreeAppareil(r, nil, "appareil_relie")
	entree.Heure = recu
	var d struct {
		Code string `json:"code"`
		Nom  string `json:"nom"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool {
		d.Nom = strings.TrimSpace(d.Nom)
		return d.Code != "" && utf8.RuneCountInString(d.Nom) <= appareils.NomMax
	}, `{"code": "…", "nom": 40 caractères au plus}`) {
		return
	}
	a, j, err := s.Appareils.Echanger(d.Code, d.Nom, func(sujet string) bool { return s.Config.Profils.De(sujet).ID != "" })
	if err != nil {
		s.refuserAppareil(w, entree, err)
		return
	}
	entree.Auteur = &journal.Auteur{Sujet: a.Sujet, Role: s.RoleApplique(a.Sujet, jeton.RoleAdmin)}
	entree.Origine.Appareil = a.ID
	// Un code du Pi n'a pas pu être journalisé à sa création : « appareil
	// inviter » n'écrit pas dans le journal du hub en service.
	if a.CreePar == appareils.ParLePi {
		cree := *entree
		cree.Action, cree.Valeur, cree.Resultat = "appareil_code", a.ID, journal.ResultatSucces
		s.journaliser(cree)
	}
	entree.Valeur, entree.Resultat = a.ID, journal.ResultatSucces
	s.journaliser(*entree)
	if distanteDe(r) == nil {
		s.releverTelephone(r, a.ID)
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"jeton": j, "id": a.ID, "finLe": a.FinLe})
}

// renouvelerJeton remet un nouveau jeton s'il reste moins de 30 jours, 204
// sinon (AD-52).
func (s *Serveur) renouvelerJeton(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	// L'accès provisoire n'est pas inscrit : rien à renouveler.
	if rev.Type != jeton.TypeTelephone {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	entree := s.entreeAppareil(r, rev, "appareil_jeton")
	if !s.lireCorps(w, r, entree, &struct{}{}, func() bool { return true }, "{}") {
		return
	}
	j, fin, err := s.Appareils.Renouveler(rev)
	switch {
	case err != nil:
		s.refuserAppareil(w, entree, err)
	case j == "":
		w.WriteHeader(http.StatusNoContent)
	default:
		entree.Valeur, entree.Resultat = rev.Appareil, journal.ResultatSucces
		s.journaliser(*entree)
		ecrireJSON(w, http.StatusOK, map[string]any{"jeton": j, "id": rev.Appareil, "finLe": fin})
	}
}

// creerTicket remet à un téléphone appairé le ticket qui associera un compte
// Google à sa personne (AD-55).
func (s *Serveur) creerTicket(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAppareil(r, rev, "compte_ticket")
	if !s.lireCorps(w, r, entree, &struct{}{}, func() bool { return true }, "{}") {
		return
	}
	if rev.Type != jeton.TypeTelephone || s.Config.Profils.De(rev.Subject).ID == "" {
		s.refus(w, entree)(http.StatusForbidden, "role_insuffisant", "Seul un téléphone appairé associe un compte Google.")
		return
	}
	// La tablette, partagée, n'a pas de compte Google (AD-56).
	if rev.Subject == appareils.SujetTablette {
		s.refus(w, entree)(http.StatusForbidden, "role_insuffisant", "La tablette n'associe pas de compte Google.")
		return
	}
	t, fin, err := s.Appareils.Ticket(rev.Subject, rev.Appareil)
	if err != nil {
		s.refuserAppareil(w, entree, err)
		return
	}
	entree.Valeur, entree.Resultat = rev.Appareil, journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, http.StatusCreated, map[string]any{"ticket": t, "finLe": fin})
}

// associerCompte : le compte connecté devient la personne du ticket, qui fait
// seul foi. Ouverte à distance seulement.
func (s *Serveur) associerCompte(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	entree := s.entreeAppareil(r, rev, "compte_associe")
	var d struct {
		Ticket string `json:"ticket"`
	}
	if !s.lireCorps(w, r, entree, &d, func() bool { return d.Ticket != "" }, `{"ticket": "…"}`) {
		return
	}
	dist := distanteDe(r)
	if dist == nil || dist.Compte == "" {
		s.refus(w, entree)(http.StatusForbidden, "role_insuffisant", "Aucun compte connecté.")
		return
	}
	// Le premier compte, rattaché dans la configuration, ne change pas.
	if s.Config.Profils.De(dist.Compte).Sujet != "" {
		s.refus(w, entree)(http.StatusConflict, "compte_deja_rattache", "Ce compte est déjà celui d'une personne de la maison.")
		return
	}
	sujet, appareil, err := s.Appareils.Associer(d.Ticket, dist.Compte, func(sujet string) bool { return s.Config.Profils.De(sujet).ID != "" })
	if err != nil {
		s.refuserAppareil(w, entree, err)
		return
	}
	entree.Auteur = &journal.Auteur{Sujet: sujet, Role: s.RoleApplique(sujet, jeton.RoleAdmin)}
	// Quel téléphone a permis l'association (AD-57).
	entree.Valeur, entree.Resultat = appareil, journal.ResultatSucces
	s.journaliser(*entree)
	ecrireJSON(w, http.StatusCreated, map[string]any{"profilId": s.Config.Profils.De(sujet).ID})
}

// distanceSeulement refuse en local une route réservée à AWS.
func distanceSeulement(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	probleme(w, http.StatusForbidden, "a_distance_seulement", "Cette route ne s'appelle qu'avec un compte Google, hors du Wi-Fi.")
}
