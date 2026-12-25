// Package api est l'API distante (E05) : elle contrôle l'auteur, relaie sa
// requête au hub et rend sa réponse sans la changer (AD-19). Elle ne connaît
// aucune route de la maison et ne garde rien.
package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

const (
	// Echeance d'une requête et Attente de sa réponse : avec les 5 s laissées à
	// la box Tydom, les trois valeurs changent ensemble (AD-3, AD-21).
	Echeance = 4 * time.Second
	Attente  = 10 * time.Second

	racine    = "/api/v1/"
	corpsMax  = 4096
	cheminMax = 512
)

// Erreurs du canal vers le hub.
var (
	// ErrHubAbsent : le hub n'est pas connecté, rien n'est gardé.
	ErrHubAbsent = errors.New("hub non connecté")
	// ErrNonEnvoyee : la requête n'est pas partie.
	ErrNonEnvoyee = errors.New("commande non envoyée")
	// ErrSansReponse : la requête est peut-être arrivée, état inconnu.
	ErrSansReponse = errors.New("aucune réponse du hub")
)

// Canal envoie une requête au hub et rend sa réponse.
type Canal interface {
	Commander(ctx context.Context, commandeID string, commande []byte) ([]byte, error)
}

// Handler traite les requêtes d'API Gateway.
type Handler struct {
	Canal  Canal
	Groupe string // groupe Cognito admis
	Log    *slog.Logger
	// Attente remplace le délai d'attente dans les tests.
	Attente time.Duration
}

// statuts HTTP des refus de l'API distante. Ceux du hub arrivent avec sa réponse.
var statuts = map[string]int{
	"requete_invalide":    http.StatusBadRequest,
	"role_insuffisant":    http.StatusForbidden,
	"corps_trop_grand":    http.StatusRequestEntityTooLarge,
	"erreur_interne":      http.StatusInternalServerError,
	"hub_injoignable":     http.StatusServiceUnavailable,
	"hub_a_mettre_a_jour": http.StatusServiceUnavailable,
	"sans_reponse":        http.StatusGatewayTimeout,
}

// refus d'une requête : motif et explication.
type refus struct{ motif, detail string }

// Traiter relaie au hub GET, POST et PUT sous /api/v1/.
func (h *Handler) Traiter(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	debut := time.Now()
	sujet, groupes := auteur(req)
	if sujet == "" || !slices.Contains(groupes, h.Groupe) {
		return h.refuser("", refus{"role_insuffisant", "Ce compte ne peut pas commander la maison."}), nil
	}
	methode := req.RequestContext.HTTP.Method
	chemin, corps, r := lire(methode, req)
	if r != nil {
		return h.refuser("", *r), nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return h.refuser("", refus{"erreur_interne", "Identifiant de commande impossible."}), nil
	}
	commandeID := id.String()
	emise := debut.UTC()
	message, err := json.Marshal(messages.Commande{
		Version: messages.Version, CommandeID: commandeID, EmiseLe: emise, ExpireLe: emise.Add(Echeance),
		Auteur: messages.Auteur{Sujet: sujet, Role: "admin"}, Nature: "humain",
		Methode: methode, Chemin: chemin, Corps: corps,
	})
	if err != nil {
		return h.refuser(commandeID, refus{"requete_invalide", "Corps illisible."}), nil
	}
	rep, r := h.envoyer(ctx, commandeID, message)
	// Ni chemin, ni corps au journal (AD-19). Les échecs les plus lents comptent
	// aussi dans le délai (E05-REQ-13).
	log := h.Log.With("commandeId", commandeID, "methode", methode, "delaiMs", millisecondes(time.Since(debut)))
	if r != nil {
		log.Info("requete", "motif", r.motif)
		return h.refuser(commandeID, *r), nil
	}
	log.Info("requete", "statut", rep.Statut, "delaiHubMs", rep.DelaiHubMs)
	contenu := "application/json"
	if rep.Statut >= http.StatusBadRequest {
		contenu = "application/problem+json"
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: rep.Statut, Headers: entetes(contenu), Body: string(rep.Corps),
	}, nil
}

// envoyer porte la requête au hub et lit sa réponse, dans le délai d'attente.
func (h *Handler) envoyer(ctx context.Context, commandeID string, message []byte) (messages.Reponse, *refus) {
	var rep messages.Reponse
	attente := h.Attente
	if attente == 0 {
		attente = Attente
	}
	c, annuler := context.WithTimeout(ctx, attente)
	defer annuler()
	brut, err := h.Canal.Commander(c, commandeID, message)
	switch {
	case errors.Is(err, ErrHubAbsent):
		return rep, &refus{"hub_injoignable", "La maison n'est pas connectée."}
	case errors.Is(err, ErrNonEnvoyee):
		h.Log.Error("requête non envoyée", "commandeId", commandeID, "erreur", err)
		return rep, &refus{"hub_injoignable", "La demande n'a pas pu partir."}
	case err != nil:
		h.Log.Warn("sans réponse du hub", "commandeId", commandeID, "erreur", err)
		return rep, &refus{"sans_reponse", "La maison n'a pas répondu : l'effet de la demande est inconnu."}
	}
	if err := json.Unmarshal(brut, &rep); err == nil && rep.CommandeID == commandeID && rep.Version == 1 {
		// Un hub ancien refuse toute requête de version 2 sans rien exécuter (AD-22).
		return rep, &refus{"hub_a_mettre_a_jour", "Le hub doit être mis à jour pour l'accès à distance."}
	} else if err != nil || rep.CommandeID != commandeID || rep.Version != messages.Version ||
		rep.Statut < http.StatusOK || rep.Statut > 599 {
		h.Log.Error("réponse du hub illisible", "commandeId", commandeID)
		return rep, &refus{"sans_reponse", "Réponse de la maison illisible : l'effet de la demande est inconnu."}
	}
	return rep, nil
}

// lire contrôle la forme de la requête ; les routes et les valeurs sont
// contrôlées par le hub.
func lire(methode string, req events.APIGatewayV2HTTPRequest) (string, json.RawMessage, *refus) {
	if methode != http.MethodGet && methode != http.MethodPost && methode != http.MethodPut {
		return "", nil, &refus{"requete_invalide", "Méthode non admise."}
	}
	chemin := req.RawPath
	if !strings.HasPrefix(chemin, racine) {
		return "", nil, &refus{"requete_invalide", "Chemin non admis."}
	}
	if req.RawQueryString != "" {
		chemin += "?" + req.RawQueryString
	}
	if len(chemin) > cheminMax {
		return "", nil, &refus{"requete_invalide", "Chemin de 512 caractères au plus."}
	}
	corps := []byte(req.Body)
	if req.IsBase64Encoded {
		var err error
		if corps, err = base64.StdEncoding.DecodeString(req.Body); err != nil {
			return "", nil, &refus{"requete_invalide", "Corps illisible."}
		}
	}
	if len(corps) > corpsMax {
		return "", nil, &refus{"corps_trop_grand", "Corps de 4096 octets au plus."}
	}
	// Des commandes sans contenu existent (essai de notification, relevé du
	// maillage) : le hub refuse lui-même un corps qui lui manque.
	if methode == http.MethodGet || (methode == http.MethodPost && len(corps) == 0) {
		return chemin, nil, nil
	}
	var objet map[string]json.RawMessage
	if json.Unmarshal(corps, &objet) != nil || objet == nil {
		return "", nil, &refus{"requete_invalide", "Corps attendu : un objet JSON."}
	}
	return chemin, corps, nil
}

// auteur lit le sujet et les groupes du jeton, déjà vérifié par API Gateway.
func auteur(req events.APIGatewayV2HTTPRequest) (string, []string) {
	a := req.RequestContext.Authorizer
	if a == nil || a.JWT == nil {
		return "", nil
	}
	// API Gateway écrit la liste des groupes en texte : « [a b] ».
	groupes := strings.FieldsFunc(strings.Trim(a.JWT.Claims["cognito:groups"], "[]"),
		func(r rune) bool { return r == ' ' || r == ',' })
	return a.JWT.Claims["sub"], groupes
}

func (h *Handler) refuser(commandeID string, r refus) events.APIGatewayV2HTTPResponse {
	statut := statuts[r.motif]
	h.Log.Info("refus", "commandeId", commandeID, "motif", r.motif)
	b, err := json.Marshal(map[string]any{
		"type":  "https://github.com/vzwingma/NestorIA/blob/main/docs/hub/api.md#erreurs",
		"title": http.StatusText(statut), "status": statut, "motif": r.motif, "detail": r.detail,
	})
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusInternalServerError}
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: statut, Headers: entetes("application/problem+json"), Body: string(b)}
}

// entetes : l'état de la maison ne se garde dans aucun cache.
func entetes(contenu string) map[string]string {
	return map[string]string{"Content-Type": contenu, "Cache-Control": "no-store"}
}

func millisecondes(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/100) / 10
}
