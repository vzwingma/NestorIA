// Package api expose l'API REST locale du hub (/api/v1), décrite par le
// contrat OpenAPI embarqué (E01-REQ-44). Toute route exige un jeton
// d'appareil valide (E01-REQ-07, INV-3) ; chaque commande et chaque refus
// d'identité sont journalisés (E01-REQ-08, INV-6).
package api

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/supervision"
)

// enTeteContentType est l'en-tête HTTP du type de contenu des réponses.
const enTeteContentType = "Content-Type"

// OpenAPI est le contrat de l'API locale, publié avec chaque version.
//
//go:embed openapi.yaml
var OpenAPI []byte

// Pilote commande les équipements, donne leur état et les équipements vus
// par les passerelles sans être déclarés (pilotage.Multi, AD-1).
type Pilote interface {
	Etat(id string) modele.Instantane
	Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error)
	HorsInventaire() []modele.Inconnu
}

// Surveillance donne la présence et les mesures techniques (presence.Moniteur).
type Surveillance interface {
	Statuts() []presence.Statut
	Mesures() []presence.Mesure
}

// Supervision des équipements (supervision.Superviseur).
type Supervision interface {
	Statuts() []modele.Statut
	Mesures() []modele.Mesure
	Carte() supervision.Carte
	Demander() error
}

// Machine donne la mesure du Raspberry Pi (machine.Releveur).
type Machine interface {
	Mesures() []modele.Mesure
}

// Sauvegarde donne la date de la dernière sauvegarde réussie (sauvegarde.Sauvegarde).
type Sauvegarde interface {
	Derniere() time.Time
}

// Serveur de l'API locale.
type Serveur struct {
	Config      *config.Config
	Pieces      []modele.Piece
	Equipements []modele.Equipement
	Groupes     []modele.Groupe
	Pilote      Pilote
	Jetons      *jeton.Emetteur
	Journal     *journal.Journal
	Log         *slog.Logger
	Version     string
	Maison      Surveillance
	Alertes     *alertes.Registre
	Phases      *phases.Moteur
	Supervision Supervision
	Machine     Machine
	Sauvegarde  Sauvegarde
}

// Route de l'API : méthode, chemin au format OpenAPI et ServeMux.
type Route struct {
	Methode string
	Chemin  string
	h       func(http.ResponseWriter, *http.Request, *jeton.Revendications)
}

// Routes renvoie la table des routes ; elle sert à l'enregistrement et aux
// tests de contrat (toute route doit figurer dans l'OpenAPI, dans Bruno et
// dans les tests d'intégration).
func (s *Serveur) Routes() []Route {
	return []Route{
		{"GET", "/api/v1/pieces", s.listerPieces},
		{"GET", "/api/v1/equipements", s.listerEquipements},
		{"GET", "/api/v1/equipements/hors-inventaire", s.listerHorsInventaire},
		{"GET", "/api/v1/equipements/{id}", s.lireEquipement},
		{"POST", "/api/v1/equipements/{id}/commandes", s.commander},
		{"GET", "/api/v1/groupes", s.listerGroupes},
		{"GET", "/api/v1/groupes/{id}", s.lireGroupe},
		{"POST", "/api/v1/groupes/{id}/commandes", s.commanderGroupe},
		{"GET", "/api/v1/statuts", s.listerStatuts},
		{"PUT", "/api/v1/statuts/mode", s.choisirMode},
		{"PUT", "/api/v1/statuts/ete", s.choisirEte},
		{"GET", "/api/v1/mesures-techniques", s.listerMesuresTechniques},
		{"GET", "/api/v1/alertes", s.listerAlertes},
		{"GET", "/api/v1/supervision/zigbee", s.lireCarte},
		{"POST", "/api/v1/supervision/zigbee/maillage", s.demanderMaillage},
		{"GET", "/api/v1/configuration", s.lireConfiguration},
		{"GET", "/api/v1/configuration/jours-feries", s.listerJoursFeries},
		{"GET", "/api/v1/journal", s.lireJournal},
		{"GET", "/api/v1/openapi.yaml", s.lireOpenAPI},
	}
}

// Handler construit le routeur HTTP.
func (s *Serveur) Handler() http.Handler {
	mux := http.NewServeMux()
	methodes := map[string][]string{}
	for _, r := range s.Routes() {
		mux.Handle(r.Methode+" "+r.Chemin, s.authentifier(r.h))
		methodes[r.Chemin] = append(methodes[r.Chemin], r.Methode)
		if r.Methode == http.MethodGet { // ServeMux sert aussi HEAD
			methodes[r.Chemin] = append(methodes[r.Chemin], http.MethodHead)
		}
	}
	// Chemins sans méthode, dans un second routeur : ServeMux refuse
	// « /equipements/hors-inventaire » à côté de « GET /equipements/{id} ».
	autres := http.NewServeMux()
	for chemin, m := range methodes {
		autres.Handle(chemin, s.authentifier(methodeNonPrevue(strings.Join(m, ", "))))
	}
	autres.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		probleme(w, http.StatusNotFound, "introuvable", "Route inconnue.")
	})
	mux.Handle("/", autres)
	return mux
}

// methodeNonPrevue répond 405 à une requête identifiée sur une route existante
// (E01-REQ-69) ; sans jeton, authentifier a déjà répondu 401.
func methodeNonPrevue(permises string) func(http.ResponseWriter, *http.Request, *jeton.Revendications) {
	return func(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
		w.Header().Set("Allow", permises)
		probleme(w, http.StatusMethodNotAllowed, "methode_non_prevue", "Méthodes permises : "+permises+".")
	}
}

type cleRecu struct{}

// authentifier refuse toute requête sans jeton valide, sans rien exécuter, et
// journalise le refus.
func (s *Serveur) authentifier(h func(http.ResponseWriter, *http.Request, *jeton.Revendications)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recu := time.Now()
		brut, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		var rev *jeton.Revendications
		var err error
		if !ok || brut == "" {
			err = errors.New("jeton absent")
		} else {
			rev, err = s.Jetons.Verifier(strings.TrimSpace(brut))
		}
		if err != nil {
			s.journaliser(journal.Entree{
				Heure: recu, Type: "securite", Origine: origine(r, nil), Nature: journal.NatureHumain,
				Action: "requete_refusee " + r.Method + " " + r.URL.Path, Resultat: journal.ResultatRefus, Motif: err.Error(),
			})
			w.Header().Set("WWW-Authenticate", `Bearer realm="nestor-ia"`)
			probleme(w, http.StatusUnauthorized, "non_authentifie", "Jeton absent ou invalide.")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), cleRecu{}, recu)), rev)
	})
}

func origine(r *http.Request, rev *jeton.Revendications) journal.Origine {
	o := journal.Origine{Canal: "locale"}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		o.Adresse = host
	}
	if rev != nil {
		o.Appareil = rev.Appareil
	}
	return o
}

func (s *Serveur) journaliser(e journal.Entree) {
	if err := s.Journal.Ecrire(e); err != nil {
		s.Log.Error("écriture du journal impossible", "erreur", err, "action", e.Action)
	}
}

// Vues JSON.

type vueEquipement struct {
	ID            string               `json:"id"`
	Alias         string               `json:"alias,omitempty"`
	Nom           string               `json:"nom"`
	PieceID       string               `json:"pieceId"`
	Type          modele.Type          `json:"type"`
	Protocole     string               `json:"protocole"`
	Capacites     []modele.Capacite    `json:"capacites"`
	Disponibilite modele.Disponibilite `json:"disponibilite"`
	Etat          modele.Etat          `json:"etat"`
	MisAJour      *time.Time           `json:"misAJour,omitempty"`
}

func (s *Serveur) vue(e modele.Equipement) vueEquipement {
	inst := s.Pilote.Etat(e.ID)
	if inst.Etat == nil {
		inst.Etat = modele.Etat{}
	}
	v := vueEquipement{e.ID, e.Alias, e.Nom, e.PieceID, e.Type, e.Protocole, e.Capacites, inst.Disponibilite, inst.Etat, nil}
	if !inst.MisAJour.IsZero() {
		t := inst.MisAJour.UTC()
		v.MisAJour = &t
	}
	return v
}

func (s *Serveur) trouver(id string) (modele.Equipement, bool) {
	for _, e := range s.Equipements {
		if e.ID == id {
			return e, true
		}
	}
	return modele.Equipement{}, false
}

// Gestionnaires.

// vuePiece : la pièce et, si elle a un capteur climat, sa mesure (E01-REQ-51).
type vuePiece struct {
	modele.Piece
	Mesure *vueMesure `json:"mesure,omitempty"`
}

type vueMesure struct {
	EquipementID string     `json:"equipementId"`
	Temperature  any        `json:"temperature,omitempty"`
	Humidite     any        `json:"humidite,omitempty"`
	MisAJour     *time.Time `json:"misAJour,omitempty"`
}

// mesure de la pièce : celle du premier capteur climat déclaré qui a publié
// une valeur, sinon le premier capteur climat ; nil sans capteur climat.
func (s *Serveur) mesure(pieceID string) *vueMesure {
	var m *vueMesure
	for _, e := range s.Equipements {
		if e.PieceID != pieceID || e.Type != modele.CapteurClimat {
			continue
		}
		inst := s.Pilote.Etat(e.ID)
		v := &vueMesure{EquipementID: e.ID, Temperature: inst.Etat[modele.Temperature], Humidite: inst.Etat[modele.Humidite]}
		if !inst.MisAJour.IsZero() {
			t := inst.MisAJour.UTC()
			v.MisAJour = &t
		}
		if v.Temperature != nil || v.Humidite != nil {
			return v
		}
		if m == nil {
			m = v
		}
	}
	return m
}

func (s *Serveur) listerPieces(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	out := make([]vuePiece, 0, len(s.Pieces))
	for _, p := range s.Pieces {
		out = append(out, vuePiece{Piece: p, Mesure: s.mesure(p.ID)})
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"pieces": out})
}

// listerHorsInventaire : équipements présentés par une passerelle sans
// entrée dans la configuration (E01-REQ-39) ; aucune commande possible.
func (s *Serveur) listerHorsInventaire(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	elements := s.Pilote.HorsInventaire()
	if elements == nil {
		elements = []modele.Inconnu{}
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"elements": elements})
}

func (s *Serveur) listerEquipements(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	piece := r.URL.Query().Get("pieceId")
	if piece != "" && !modele.EstUUID(piece) {
		probleme(w, http.StatusBadRequest, "requete_invalide", "« pieceId » attend un UUID.")
		return
	}
	out := make([]vueEquipement, 0, len(s.Equipements))
	for _, e := range s.Equipements {
		if piece == "" || e.PieceID == piece {
			out = append(out, s.vue(e))
		}
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"equipements": out})
}

func (s *Serveur) lireEquipement(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	e, ok := s.trouver(r.PathValue("id"))
	if !ok {
		probleme(w, http.StatusNotFound, "introuvable", "Équipement inconnu.")
		return
	}
	ecrireJSON(w, http.StatusOK, s.vue(e))
}

type demandeCommande struct {
	Capacite modele.Capacite `json:"capacite"`
	Valeur   any             `json:"valeur"`
}

// corpsMax est la taille maximale du corps d'une commande, en octets.
const corpsMax = 4096

// lireObjet lit un corps fait d'un seul objet JSON, sans champ inconnu ni
// reste (E01-REQ-71), de taille bornée (E01-REQ-70, *http.MaxBytesError).
func lireObjet(w http.ResponseWriter, r *http.Request, d any) error {
	// Lu en entier d'abord : la taille passe avant la forme (413, pas 400).
	corps, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpsMax))
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(corps))
	dec.DisallowUnknownFields()
	if err := dec.Decode(d); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("données après l'objet JSON")
		}
		return err
	}
	return nil
}

// lireDemande lit le corps d'une commande.
func lireDemande(w http.ResponseWriter, r *http.Request) (d demandeCommande, err error) {
	if err = lireObjet(w, r, &d); err == nil && d.Valeur == nil {
		err = errors.New("valeur absente")
	}
	return d, err
}

func (s *Serveur) commander(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
	recu, _ := r.Context().Value(cleRecu{}).(time.Time)
	id := r.PathValue("id")
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
		Origine: origine(r, rev), Nature: journal.NatureHumain, Action: "commande", EquipementID: id,
	}
	refuser := s.refus(w, &entree)

	e, ok := s.trouver(id)
	if !ok {
		refuser(http.StatusNotFound, "introuvable", "Équipement inconnu.")
		return
	}
	d, v, ok := validerDemande(w, r, &entree, refuser, e.Commandable, "L'équipement n'a pas cette capacité commandable.")
	if !ok || !s.journalPret(w, "equipement", e.ID, d.Capacite) {
		return
	}
	etat, err := s.Pilote.Commander(r.Context(), e.ID, d.Capacite, v)
	switch {
	case errors.Is(err, modele.ErrInjoignable):
		refuser(http.StatusServiceUnavailable, "injoignable", "L'équipement est injoignable.")
		return
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		// Le client est parti : ce n'est pas l'équipement qui est en cause.
		refuser(http.StatusServiceUnavailable, "annulee", "Requête annulée par le client avant l'accusé.")
		return
	case errors.Is(err, modele.ErrRemplacee):
		refuser(http.StatusConflict, "remplacee", "Une commande plus récente a remplacé celle-ci.")
		return
	case errors.Is(err, modele.ErrSansAccuse):
		refuser(http.StatusGatewayTimeout, "sans_accuse", "L'équipement n'a pas confirmé la commande.")
		return
	case err != nil:
		refuser(http.StatusServiceUnavailable, "injoignable", "Commande impossible.")
		s.Log.Error("commande en échec", "equipement", e.ID, "erreur", err)
		return
	}
	delai := millisecondes(time.Since(recu))
	entree.Resultat, entree.DelaiMs = journal.ResultatSucces, &delai
	s.journaliser(entree)
	vue := s.vue(e)
	vue.Etat = etat
	ecrireJSON(w, http.StatusOK, map[string]any{"equipement": vue, "delaiMs": delai})
}

func millisecondes(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// refus répond à une commande refusée ou en échec et la journalise.
func (s *Serveur) refus(w http.ResponseWriter, entree *journal.Entree) func(int, string, string) {
	return func(statut int, motif, detail string) {
		entree.Resultat, entree.Motif = journal.ResultatRefus, motif
		if statut >= 500 {
			entree.Resultat = journal.ResultatEchec
		}
		s.journaliser(*entree)
		probleme(w, statut, motif, detail)
	}
}

// validerDemande lit et contrôle le corps d'une commande, d'équipement comme de
// groupe ; ok est faux quand le refus est déjà répondu.
func validerDemande(w http.ResponseWriter, r *http.Request, entree *journal.Entree, refuser func(int, string, string),
	commandable func(modele.Capacite) bool, refusCapacite string) (d demandeCommande, v any, ok bool) {
	d, err := lireDemande(w, r)
	var tropGrand *http.MaxBytesError
	if errors.As(err, &tropGrand) {
		refuser(http.StatusRequestEntityTooLarge, "corps_trop_grand", "Corps de "+strconv.Itoa(corpsMax)+" octets au plus.")
		return d, nil, false
	}
	if err != nil {
		refuser(http.StatusBadRequest, "requete_invalide", "Corps attendu : {\"capacite\": ..., \"valeur\": ...}.")
		return d, nil, false
	}
	entree.Capacite, entree.Valeur = string(d.Capacite), d.Valeur
	if !d.Capacite.Connue() {
		refuser(http.StatusBadRequest, "requete_invalide", "Capacité inconnue.")
		return d, nil, false
	}
	if !commandable(d.Capacite) {
		refuser(http.StatusUnprocessableEntity, "capacite_absente", refusCapacite)
		return d, nil, false
	}
	if v, err = modele.NormaliserValeur(d.Capacite, d.Valeur); err != nil {
		refuser(http.StatusUnprocessableEntity, "valeur_invalide", err.Error())
		return d, nil, false
	}
	entree.Valeur = v
	return d, v, true
}

// journalPret : rien n'est envoyé si la commande ne peut pas être journalisée
// (AD-14).
func (s *Serveur) journalPret(w http.ResponseWriter, cible, id string, c modele.Capacite) bool {
	if err := s.Journal.Pret(); err != nil {
		s.Log.Error("journal indisponible : commande refusée", cible, id, "capacite", c, "erreur", err)
		probleme(w, http.StatusServiceUnavailable, "journal_indisponible", "Le journal ne peut pas être écrit ; commande non envoyée.")
		return false
	}
	return true
}

func (s *Serveur) lireConfiguration(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	ecrireJSON(w, http.StatusOK, map[string]any{"empreinte": s.Config.Empreinte, "fichiers": s.Config.Fichiers})
}

func (s *Serveur) lireJournal(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	n := 50
	if q := r.URL.Query().Get("limite"); q != "" {
		v, err := strconv.Atoi(q)
		if err != nil || v < 1 || v > 500 {
			probleme(w, http.StatusBadRequest, "requete_invalide", "« limite » attend un entier de 1 à 500.")
			return
		}
		n = v
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"entrees": s.Journal.Dernieres(n)})
}

func (s *Serveur) lireOpenAPI(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	w.Header().Set(enTeteContentType, "application/yaml")
	_, _ = w.Write(OpenAPI)
}

// Réponses.

func ecrireJSON(w http.ResponseWriter, statut int, v any) {
	w.Header().Set(enTeteContentType, "application/json")
	w.WriteHeader(statut)
	_ = json.NewEncoder(w).Encode(v)
}

// probleme écrit une erreur au format Problem Details (RFC 9457).
func probleme(w http.ResponseWriter, statut int, motif, detail string) {
	w.Header().Set(enTeteContentType, "application/problem+json")
	w.WriteHeader(statut)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type": "https://github.com/vzwingma/NestorIA/blob/main/docs/hub/api.md#erreurs", "title": http.StatusText(statut),
		"status": statut, "motif": motif, "detail": detail,
	})
}
