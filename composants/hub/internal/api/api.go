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
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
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

// Notifications des téléphones (notifications.Service).
type Notifications interface {
	Reglees() bool
	Appareils() []notifications.Appareil
	Inscrire(id, adresse string, actives bool, sujet string) (notifications.Appareil, error)
	Essayer(ctx context.Context, id string) error
	Mesures() []modele.Mesure
	Annoncer(ctx context.Context, a notifications.Annonce) int
}

// Historique des mesures (historique.Service).
type Historique interface {
	Lire(ctx context.Context, d modele.DemandeHistorique) (*modele.Historique, error)
	Mesures() []modele.Mesure
}

// Energie : consommation d'électricité (linky.Service).
type Energie interface {
	Lire(ctx context.Context, periode, date string) (*modele.Energie, error)
	Mesures() []modele.Mesure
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
	// LogCommandes et Noms : les lignes de commande des logs (AD-47).
	LogCommandes *slog.Logger
	Noms         modele.Noms
	Version      string
	Maison       Surveillance
	Alertes      *alertes.Registre
	Phases       *phases.Moteur
	Scenarios    *scenarios.Moteur
	Supervision  Supervision
	// Distant : mesure de la liaison avec AWS ; nil si elle n'est pas réglée.
	Distant interface{ Mesures() []modele.Mesure }
	// Notifications : nil si le hub n'en envoie pas (tests).
	Notifications Notifications
	Historique    Historique
	Energie       Energie
	Machine       Machine
	Sauvegarde    Sauvegarde
	Invites       *invites.Registre
	// Appareils : téléphones appairés (E05 AD-50 à AD-52) ; nil : aucun.
	Appareils *appareils.Registre

	// TechniqueADistance ouvre à distance les routes « selon le réglage » :
	// carte Zigbee, maillage et configuration (E06 AD-29).
	TechniqueADistance bool

	// DureeDemandes : temps laissé pour confirmer un volet ; zéro : 15 minutes.
	DureeDemandes time.Duration
	demandes      demandes

	routesDistantes sync.Once
	distantes       http.Handler
	assistants      http.Handler
}

// Route de l'API : méthode, chemin au format OpenAPI et ServeMux.
type Route struct {
	Methode string
	Chemin  string
	// Distante : ouverte aux requêtes venues d'AWS (E05 AD-20).
	Distante Ouverture
	// Role minimal (E06 AD-63) ; sans rôle déclaré, l'administrateur seul.
	Role modele.Role
	h    func(http.ResponseWriter, *http.Request, *jeton.Revendications)
}

// Ouverture d'une route à distance ; openapi.yaml le dit aussi (x-distante),
// et un test compare les deux.
type Ouverture int

const (
	Fermee Ouverture = iota
	Ouverte
	// SelonReglage : ouverte si TechniqueADistance (E06 AD-29).
	SelonReglage
	// Seulement : ouverte à distance et fermée en local (E05 AD-55).
	Seulement
	// Assistant : pour un assistant seul, jamais pour l'application (E09 AD-29).
	Assistant
)

// Routes renvoie la table des routes ; elle sert à l'enregistrement et aux
// tests de contrat (toute route doit figurer dans l'OpenAPI, dans Bruno et
// dans les tests d'intégration).
func (s *Serveur) Routes() []Route {
	return []Route{
		{"GET", "/api/v1/hub", Ouverte, modele.Invite, s.lireHub},
		{"GET", "/api/v1/profil", Ouverte, modele.Invite, s.lireProfil},
		{"PUT", "/api/v1/profil/courriel", Ouverte, modele.Utilisateur, s.noterCourriel},
		{"GET", "/api/v1/maison", Ouverte, modele.Invite, s.lireMaison},
		{"GET", "/api/v1/pieces", Ouverte, modele.Invite, s.listerPieces},
		{"GET", "/api/v1/equipements", Ouverte, modele.Invite, s.listerEquipements},
		{"GET", "/api/v1/equipements/hors-inventaire", Fermee, modele.Administrateur, s.listerHorsInventaire},
		{"GET", "/api/v1/equipements/{id}", Ouverte, modele.Invite, s.lireEquipement},
		{"POST", "/api/v1/equipements/{id}/commandes", Ouverte, modele.Invite, s.commander},
		{"GET", "/api/v1/groupes", Ouverte, modele.Invite, s.listerGroupes},
		{"GET", "/api/v1/groupes/{id}", Ouverte, modele.Invite, s.lireGroupe},
		{"POST", "/api/v1/groupes/{id}/commandes", Ouverte, modele.Invite, s.commanderGroupe},
		{"GET", "/api/v1/statuts", Ouverte, modele.Invite, s.listerStatuts},
		{"PUT", "/api/v1/statuts/mode", Ouverte, modele.Utilisateur, s.choisirMode},
		{"PUT", "/api/v1/statuts/ete", Ouverte, modele.Utilisateur, s.choisirEte},
		{"GET", "/api/v1/scenarios", Ouverte, modele.Invite, s.listerScenarios},
		{"PUT", "/api/v1/scenarios/{id}/etat", Ouverte, modele.Utilisateur, s.choisirEtatScenario},
		{"GET", "/api/v1/mesures-techniques", Ouverte, modele.Invite, s.listerMesuresTechniques},
		{"GET", "/api/v1/historique", Ouverte, modele.Utilisateur, s.lireHistorique},
		{"GET", "/api/v1/energie", Ouverte, modele.Utilisateur, s.lireEnergie},
		{"GET", "/api/v1/alertes", Ouverte, modele.Utilisateur, s.listerAlertes},
		{"GET", "/api/v1/notifications", Ouverte, modele.Utilisateur, s.lireNotifications},
		{"PUT", "/api/v1/notifications/appareils/{id}", Ouverte, modele.Utilisateur, s.inscrireAppareil},
		{"POST", "/api/v1/notifications/appareils/{id}/essai", Ouverte, modele.Utilisateur, s.essayerNotification},
		{"PUT", "/api/v1/alertes/{id}/rappels", Ouverte, modele.Utilisateur, s.arreterRappels},
		{"GET", "/api/v1/supervision/zigbee", SelonReglage, modele.Administrateur, s.lireCarte},
		{"POST", "/api/v1/supervision/zigbee/maillage", SelonReglage, modele.Administrateur, s.demanderMaillage},
		{"GET", "/api/v1/configuration", SelonReglage, modele.Administrateur, s.lireConfiguration},
		{"GET", "/api/v1/configuration/jours-feries", Ouverte, modele.Invite, s.listerJoursFeries},
		{"GET", "/api/v1/profils", Ouverte, modele.Administrateur, s.listerProfils},
		{"GET", "/api/v1/appareils", Ouverte, modele.Administrateur, s.listerAppareils},
		{"POST", "/api/v1/appareils", Ouverte, modele.Utilisateur, s.creerAppareil},
		{"POST", cheminAppairage, Fermee, modele.Invite, s.echangerAppairage},
		{"POST", "/api/v1/appareils/moi/jeton", Fermee, modele.Invite, s.renouvelerJeton},
		{"POST", "/api/v1/appareils/moi/association", Fermee, modele.Utilisateur, s.creerTicket},
		{"POST", cheminAssociation, Seulement, modele.Invite, s.associerCompte},
		{"GET", "/api/v1/invites", Ouverte, modele.Administrateur, s.listerInvites},
		{"POST", "/api/v1/invites", Ouverte, modele.Administrateur, s.creerInvite},
		{"POST", "/api/v1/invites/{id}/code", Ouverte, modele.Administrateur, s.renouvelerCode},
		{"PUT", "/api/v1/invites/{id}/etat", Ouverte, modele.Administrateur, s.retirerInvite},
		{"POST", cheminEchange, Ouverte, modele.Invite, s.echangerCode},
		{"GET", cheminCle, Ouverte, modele.Invite, s.lireCle},
		{"POST", "/api/v1/assistant/volets", Assistant, modele.Utilisateur, s.demanderVolets},
		{"POST", "/api/v1/assistant/volets/confirmation", Assistant, modele.Utilisateur, s.confirmerVolets},
		{"GET", "/api/v1/journal", SelonReglage, modele.Administrateur, s.lireJournal},
		{"GET", "/api/v1/openapi.yaml", Fermee, modele.Administrateur, s.lireOpenAPI},
	}
}

// Handler construit le routeur HTTP.
func (s *Serveur) Handler() http.Handler {
	mux := http.NewServeMux()
	methodes := map[string][]string{}
	for _, r := range s.Routes() {
		if r.Distante == Assistant {
			r.h = assistantSeulement
		}
		if r.Distante == Seulement {
			mux.Handle(r.Methode+" "+r.Chemin, s.authentifier(distanceSeulement))
		} else if r.Chemin == cheminAppairage {
			mux.Handle(r.Methode+" "+r.Chemin, s.sansJeton(r.h))
		} else {
			mux.Handle(r.Methode+" "+r.Chemin, s.authentifier(s.reserver(r)))
		}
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

// RoleApplique : le plus bas entre le rôle donné par le jeton, ou par AWS, et
// celui du profil (E06 AD-62).
func (s *Serveur) RoleApplique(sujet, role string) string {
	return string(modele.PlusBas(modele.Role(role), s.Config.Profils.De(sujet).Role))
}

// reserver applique le rôle de la personne et refuse les routes qui en
// demandent un plus élevé, en local comme à distance (AD-63). Une lecture
// refusée ne va que dans les logs : elle peut se répéter, et chaque ligne du
// journal s'écrit sur la carte SD.
func (s *Serveur) reserver(route Route) func(http.ResponseWriter, *http.Request, *jeton.Revendications) {
	return func(w http.ResponseWriter, r *http.Request, rev *jeton.Revendications) {
		rev.Role = s.RoleApplique(rev.Subject, rev.Role)
		if modele.Role(rev.Role).Suffit(route.Role) {
			route.h(w, r, rev)
			return
		}
		if route.Methode == http.MethodGet {
			s.Log.Warn("lecture refusée : rôle insuffisant", "chemin", r.URL.Path, "role", rev.Role)
		} else {
			recu, _ := r.Context().Value(cleRecu{}).(time.Time)
			s.journaliser(journal.Entree{
				Heure: recu, Type: "securite", Auteur: &journal.Auteur{Sujet: rev.Subject, Role: rev.Role},
				Origine: origine(r, rev), Nature: nature(r), Action: "requete_refusee " + r.Method + " " + r.URL.Path,
				CommandeID: commandeDe(r), Resultat: journal.ResultatRefus, Motif: "role_insuffisant",
			})
		}
		probleme(w, http.StatusForbidden, "role_insuffisant", "Votre profil ne permet pas cette demande.")
	}
}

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
			brut = strings.TrimSpace(brut)
			if jeton.TypeDe(brut) != jeton.TypeTelephone || s.Appareils == nil {
				rev, err = s.Jetons.Verifier(brut)
			} else if r.TLS == nil {
				// E05 AD-51 : le jeton d'un téléphone ne passe qu'en HTTPS.
				s.refuserHTTP(w, r, recu)
				return
			} else {
				if rev, err = s.Appareils.Verifier(brut); err == nil {
					s.releverTelephone(r, rev.Appareil)
				}
			}
		}
		if err != nil {
			entree := journal.Entree{
				Heure: recu, Type: "securite", Origine: origine(r, rev), Nature: journal.NatureHumain,
				Action: "requete_refusee " + r.Method + " " + r.URL.Path, Resultat: journal.ResultatRefus, Motif: err.Error(),
			}
			// Un téléphone refusé, mais bien signé : la personne est connue.
			if rev != nil {
				entree.Auteur = &journal.Auteur{Sujet: rev.Subject, Role: s.RoleApplique(rev.Subject, rev.Role)}
			}
			s.journaliser(entree)
			w.Header().Set("WWW-Authenticate", `Bearer realm="nestor-ia"`)
			probleme(w, http.StatusUnauthorized, "non_authentifie", "Jeton absent ou invalide.")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), cleRecu{}, recu)), rev)
	})
}

func origine(r *http.Request, rev *jeton.Revendications) journal.Origine {
	if d := distanteDe(r); d != nil {
		return journal.Origine{Canal: d.canal()}
	}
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
	commandes.Annoncer(s.LogCommandes, s.Noms, e)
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
	Mouvement     *modele.Mouvement    `json:"mouvement,omitempty"` // volet en route (E02 AD-5)
	Demande       *modele.Demande      `json:"demande,omitempty"`   // consigne non confirmée (E02 AD-14)
	Limites       *modele.Limites      `json:"limites,omitempty"`   // thermostat (E06 AD-54)
}

func (s *Serveur) vue(e modele.Equipement) vueEquipement {
	inst := s.Pilote.Etat(e.ID)
	if inst.Etat == nil {
		inst.Etat = modele.Etat{}
	}
	v := vueEquipement{e.ID, e.Alias, e.Nom, e.PieceID, e.Type, e.Protocole, e.Capacites, inst.Disponibilite, inst.Etat, nil, inst.Mouvement, inst.Demande, modele.LimitesDe(e.Type)}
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

// lireHub donne la version en service (E06 AD-13).
func (s *Serveur) lireHub(w http.ResponseWriter, _ *http.Request, _ *jeton.Revendications) {
	ecrireJSON(w, http.StatusOK, map[string]any{"version": s.Version})
}

// vueProfil ne porte jamais le sujet ; sans profil, seulement le rôle appliqué
// (E06 AD-10, AD-62).
type vueProfil struct {
	ID      string         `json:"id,omitempty"`
	Alias   string         `json:"alias,omitempty"`
	Couleur modele.Couleur `json:"couleur,omitempty"`
	Role    string         `json:"role"`
}

// lireProfil donne le profil de l'appelant, jamais celui d'un autre.
func (s *Serveur) lireProfil(w http.ResponseWriter, _ *http.Request, rev *jeton.Revendications) {
	p := s.Config.Profils.De(rev.Subject)
	ecrireJSON(w, http.StatusOK, vueProfil{p.ID, p.Alias, p.Couleur, rev.Role})
}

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
	ecrireJSON(w, http.StatusOK, map[string]any{"pieces": s.vuesPieces()})
}

func (s *Serveur) vuesPieces() []vuePiece {
	out := make([]vuePiece, 0, len(s.Pieces))
	for _, p := range s.Pieces {
		out = append(out, vuePiece{Piece: p, Mesure: s.mesure(p.ID)})
	}
	return out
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
	ecrireJSON(w, http.StatusOK, map[string]any{"equipements": s.vuesEquipements(piece)})
}

// vuesEquipements : ceux de la pièce, ou tous si elle est vide.
func (s *Serveur) vuesEquipements(piece string) []vueEquipement {
	out := make([]vueEquipement, 0, len(s.Equipements))
	for _, e := range s.Equipements {
		if piece == "" || e.PieceID == piece {
			out = append(out, s.vue(e))
		}
	}
	return out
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
		Origine: origine(r, rev), Nature: nature(r), Action: "commande", EquipementID: id,
		CommandeID: commandeDe(r),
	}
	e, ok := s.trouver(id)
	if !ok {
		repondreRefus(w, s.commandes().Refuser(&entree, commandes.Introuvable, "Équipement inconnu."))
		return
	}
	d, v, ok := s.validerDemande(w, r, &entree, e.Commandable, "L'équipement n'a pas cette capacité commandable.")
	if !ok {
		return
	}
	etat, issue, delai, refus := s.commandes().Executer(r.Context(), &entree, e, d.Capacite, v, recu)
	if refus != nil {
		repondreRefus(w, refus)
		return
	}
	vue := s.vue(e)
	statut := http.StatusAccepted
	if issue == commandes.Confirmee {
		statut, vue.Etat = http.StatusOK, etat
	}
	ecrireJSON(w, statut, map[string]any{"equipement": vue, "delaiMs": delai})
}

// commandes est le chemin de commande commun aux deux canaux (E05 AD-4).
func (s *Serveur) commandes() *commandes.Service {
	log := s.LogCommandes
	if log == nil {
		log = s.Log
	}
	return &commandes.Service{Pilote: s.Pilote, Journal: s.Journal, Log: log, Noms: s.Noms}
}

// statuts HTTP des motifs de commande.
var statuts = map[string]int{
	commandes.Introuvable:         http.StatusNotFound,
	commandes.RequeteInvalide:     http.StatusBadRequest,
	"corps_trop_grand":            http.StatusRequestEntityTooLarge,
	commandes.CapaciteAbsente:     http.StatusUnprocessableEntity,
	commandes.ValeurInvalide:      http.StatusUnprocessableEntity,
	commandes.Injoignable:         http.StatusServiceUnavailable,
	commandes.Annulee:             http.StatusServiceUnavailable,
	commandes.JournalIndisponible: http.StatusServiceUnavailable,
	commandes.Remplacee:           http.StatusConflict,
	commandes.SansAccuse:          http.StatusGatewayTimeout,
	commandes.ErreurInterne:       http.StatusInternalServerError,
}

func repondreRefus(w http.ResponseWriter, r *commandes.Refus) {
	probleme(w, statuts[r.Motif], r.Motif, r.Detail)
}

// refus répond à une action refusée ou en échec et la journalise (mode, Été,
// maillage ; les commandes d'équipement passent par « commandes »).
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
func (s *Serveur) validerDemande(w http.ResponseWriter, r *http.Request, entree *journal.Entree,
	commandable func(modele.Capacite) bool, refusCapacite string) (d demandeCommande, v any, ok bool) {
	d, err := lireDemande(w, r)
	var tropGrand *http.MaxBytesError
	var refus *commandes.Refus
	switch {
	case errors.As(err, &tropGrand):
		refus = s.commandes().Refuser(entree, "corps_trop_grand", "Corps de "+strconv.Itoa(corpsMax)+" octets au plus.")
	case err != nil:
		refus = s.commandes().Refuser(entree, commandes.RequeteInvalide, "Corps attendu : {\"capacite\": ..., \"valeur\": ...}.")
	default:
		v, refus = s.commandes().Controler(entree, d.Capacite, d.Valeur, commandable, refusCapacite)
	}
	if refus != nil {
		repondreRefus(w, refus)
		return d, nil, false
	}
	return d, v, true
}

func (s *Serveur) lireConfiguration(w http.ResponseWriter, r *http.Request, _ *jeton.Revendications) {
	fichiers := s.Config.Fichiers
	if distanteDe(r) != nil {
		fichiers = masquerFichiers(fichiers)
	}
	ecrireJSON(w, http.StatusOK, map[string]any{"empreinte": s.Config.Empreinte, "fichiers": fichiers})
}

// typesDeJournal que « ?type= » accepte.
var typesDeJournal = []string{"commande", "securite", "scenario"}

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
	typ := r.URL.Query().Get("type")
	if r.URL.Query().Has("type") && !slices.Contains(typesDeJournal, typ) {
		probleme(w, http.StatusBadRequest, "requete_invalide", "« type » attend commande, securite ou scenario.")
		return
	}
	entrees := vuesJournal(s.Journal.DernieresDeType(typ, n), s.Config.Profils, distanteDe(r) != nil)
	ecrireJSON(w, http.StatusOK, map[string]any{"entrees": entrees})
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
