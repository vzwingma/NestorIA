// Package api est l'API distante (E05) : elle contrôle l'auteur, envoie la
// commande au hub et attend sa réponse. Elle ne garde rien.
package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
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
	// Echeance d'une commande et Attente de sa réponse : avec les 2 s
	// d'accusé de l'équipement, les trois valeurs changent ensemble (AD-3).
	Echeance = 4 * time.Second
	Attente  = 7 * time.Second

	corpsMax     = 4096
	corpsAttendu = `Corps attendu : {"capacite": ..., "valeur": ...}.`
)

// Erreurs du canal vers le hub.
var (
	// ErrHubAbsent : le hub n'est pas connecté, rien n'est gardé.
	ErrHubAbsent = errors.New("hub non connecté")
	// ErrNonEnvoyee : la commande n'est pas partie.
	ErrNonEnvoyee = errors.New("commande non envoyée")
	// ErrSansReponse : la commande est peut-être arrivée, état inconnu.
	ErrSansReponse = errors.New("aucune réponse du hub")
)

// Canal envoie une commande au hub et rend sa réponse.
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

// statuts HTTP des motifs : ceux du hub gardent leur statut local.
var statuts = map[string]int{
	"requete_invalide":       http.StatusBadRequest,
	"role_insuffisant":       http.StatusForbidden,
	"hors_perimetre_distant": http.StatusForbidden,
	"introuvable":            http.StatusNotFound,
	"remplacee":              http.StatusConflict,
	"corps_trop_grand":       http.StatusRequestEntityTooLarge,
	"capacite_absente":       http.StatusUnprocessableEntity,
	"valeur_invalide":        http.StatusUnprocessableEntity,
	"injoignable":            http.StatusServiceUnavailable,
	"annulee":                http.StatusServiceUnavailable,
	"journal_indisponible":   http.StatusServiceUnavailable,
	"hub_injoignable":        http.StatusServiceUnavailable,
	"sans_accuse":            http.StatusGatewayTimeout,
	"expiree":                http.StatusGatewayTimeout,
	"sans_reponse":           http.StatusGatewayTimeout,
	"erreur_interne":         http.StatusInternalServerError,
}

type demande struct {
	Capacite string `json:"capacite"`
	Valeur   any    `json:"valeur"`
}

// refus d'une requête : motif et explication.
type refus struct{ motif, detail string }

// Traiter répond à POST /api/v1/equipements/{id}/commandes.
func (h *Handler) Traiter(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	debut := time.Now()
	sujet, groupes := auteur(req)
	if sujet == "" || !slices.Contains(groupes, h.Groupe) {
		return h.refuser("", refus{"role_insuffisant", "Ce compte ne peut pas commander la maison."}), nil
	}
	d, r := lire(req)
	if r != nil {
		return h.refuser("", *r), nil
	}
	equipement := req.PathParameters["id"]
	if _, err := uuid.Parse(equipement); err != nil {
		return h.refuser("", refus{"introuvable", "Équipement inconnu."}), nil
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
		EquipementID: equipement, Capacite: d.Capacite, Valeur: d.Valeur,
	})
	if err != nil {
		return h.refuser(commandeID, refus{"requete_invalide", "Valeur illisible."}), nil
	}
	rep, r := h.envoyer(ctx, commandeID, message)
	if r != nil {
		// Les échecs les plus lents comptent aussi dans le délai (E05-REQ-13).
		h.Log.Info("commande", "commandeId", commandeID, "resultat", "echec", "motif", r.motif,
			"delaiMs", millisecondes(time.Since(debut)))
		return h.refuser(commandeID, *r), nil
	}
	delai := millisecondes(time.Since(debut))
	h.Log.Info("commande", "commandeId", commandeID, "resultat", rep.Resultat, "motif", rep.Motif,
		"delaiMs", delai, "delaiHubMs", rep.DelaiHubMs)
	if rep.Resultat != "succes" || rep.Equipement == nil {
		motif := rep.Motif
		if _, connu := statuts[motif]; !connu {
			motif = "erreur_interne"
		}
		return h.refuser(commandeID, refus{motif, rep.Detail}), nil
	}
	return repondre(http.StatusOK, "application/json", map[string]any{
		"commandeId": commandeID, "equipement": rep.Equipement, "delaiMs": delai, "delaiHubMs": rep.DelaiHubMs,
	}), nil
}

// envoyer porte la commande au hub et lit sa réponse, dans le délai d'attente.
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
		h.Log.Error("commande non envoyée", "commandeId", commandeID, "erreur", err)
		return rep, &refus{"hub_injoignable", "La commande n'a pas pu partir."}
	case err != nil:
		h.Log.Warn("sans réponse du hub", "commandeId", commandeID, "erreur", err)
		return rep, &refus{"sans_reponse", "La maison n'a pas répondu : l'état de la lumière est inconnu."}
	}
	if err := json.Unmarshal(brut, &rep); err != nil || rep.Version != messages.Version || rep.CommandeID != commandeID {
		h.Log.Error("réponse du hub illisible", "commandeId", commandeID)
		return rep, &refus{"sans_reponse", "Réponse de la maison illisible : l'état de la lumière est inconnu."}
	}
	return rep, nil
}

// lire contrôle la forme du corps ; les valeurs sont contrôlées par le hub.
func lire(req events.APIGatewayV2HTTPRequest) (demande, *refus) {
	var d demande
	corps := []byte(req.Body)
	if req.IsBase64Encoded {
		var err error
		if corps, err = base64.StdEncoding.DecodeString(req.Body); err != nil {
			return d, &refus{"requete_invalide", "Corps illisible."}
		}
	}
	if len(corps) > corpsMax {
		return d, &refus{"corps_trop_grand", "Corps de 4096 octets au plus."}
	}
	dec := json.NewDecoder(bytes.NewReader(corps))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return d, &refus{"requete_invalide", corpsAttendu}
	}
	if _, err := dec.Token(); err != io.EOF || d.Capacite == "" || d.Valeur == nil {
		return d, &refus{"requete_invalide", corpsAttendu}
	}
	return d, nil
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
	return repondre(statut, "application/problem+json", map[string]any{
		"type":  "https://github.com/vzwingma/NestorIA/blob/main/docs/hub/api.md#erreurs",
		"title": http.StatusText(statut), "status": statut, "motif": r.motif, "detail": r.detail,
	})
}

func repondre(statut int, contentType string, corps any) events.APIGatewayV2HTTPResponse {
	b, err := json.Marshal(corps)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusInternalServerError}
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: statut, Headers: map[string]string{"Content-Type": contentType}, Body: string(b)}
}

func millisecondes(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/100) / 10
}
