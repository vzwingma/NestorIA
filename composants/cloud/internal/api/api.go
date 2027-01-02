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

// cheminAssociation : la seule route d'un compte qui n'est pas encore admis,
// le ticket fait foi (E05 AD-55).
const cheminAssociation = racine + "comptes/association"

// Annuaire admet au groupe un compte que le hub vient d'associer.
type Annuaire interface {
	Admettre(ctx context.Context, utilisateur string) error
}

// Handler traite les requêtes d'API Gateway.
type Handler struct {
	Canal    Canal
	Groupe   string // groupe Cognito admis
	Annuaire Annuaire
	Log      *slog.Logger
	// Attente remplace le délai d'attente dans les tests.
	Attente time.Duration
	cles    cles
}

// Rôles envoyés au hub, qui applique le profil ou le pass.
const (
	roleCompte = "admin"
	roleInvite = "invite"
)

// statuts HTTP des refus de l'API distante. Ceux du hub arrivent avec sa réponse.
var statuts = map[string]int{
	"requete_invalide":    http.StatusBadRequest,
	"role_insuffisant":    http.StatusForbidden,
	"corps_trop_grand":    http.StatusRequestEntityTooLarge,
	"erreur_interne":      http.StatusInternalServerError,
	"hub_injoignable":     http.StatusServiceUnavailable,
	"hub_a_mettre_a_jour": http.StatusServiceUnavailable,
	"sans_reponse":        http.StatusGatewayTimeout,
	"code_invalide":       http.StatusUnauthorized,
	"pass_termine":        http.StatusUnauthorized,
}

// refus d'une requête : motif et explication.
type refus struct{ motif, detail string }

// Traiter relaie au hub GET, POST et PUT sous /api/v1/, pour un compte, et sous
// /invite/api/v1/, pour un invité.
func (h *Handler) Traiter(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	debut := time.Now()
	attente := h.Attente
	if attente == 0 {
		attente = Attente
	}
	ctx, annuler := context.WithTimeout(ctx, attente)
	defer annuler()
	chemin, invite := strings.CutPrefix(req.RawPath, prefixeInvite+racine)
	if invite {
		req.RawPath = racine + chemin
	}
	association := !invite && req.RawPath == cheminAssociation && req.RequestContext.HTTP.Method == http.MethodPost
	c := messages.Commande{Auteur: messages.Auteur{Role: roleInvite}}
	if !invite {
		sujet, groupes := auteur(req)
		if sujet == "" || (!association && !slices.Contains(groupes, h.Groupe)) {
			return h.refuser("", refus{"role_insuffisant", "Ce compte ne peut pas commander la maison."}), nil
		}
		c.Auteur = messages.Auteur{Sujet: sujet, Role: roleCompte}
	}
	methode := req.RequestContext.HTTP.Method
	var r *refus
	if c.Chemin, c.Corps, r = lire(methode, req); r != nil {
		return h.refuser("", *r), nil
	}
	c.Methode = methode
	if invite {
		if c.Pass, r = h.invite(ctx, req, c.Chemin, c.Corps); r != nil {
			return h.refuser("", *r), nil
		}
	}
	rep, commandeID, r := h.demander(ctx, c)
	// Ni chemin, ni corps au journal (AD-19). Les échecs les plus lents comptent
	// aussi dans le délai (E05-REQ-13).
	log := h.Log.With("commandeId", commandeID, "methode", methode, "delaiMs", millisecondes(time.Since(debut)))
	if r != nil {
		log.Info("requete", "motif", r.motif)
		return h.refuser(commandeID, *r), nil
	}
	log.Info("requete", "statut", rep.Statut, "delaiHubMs", rep.DelaiHubMs)
	// Le hub a noté l'association : le compte peut entrer. En échec, un nouveau
	// ticket refait les deux.
	if association && rep.Statut == http.StatusCreated {
		if err := h.Annuaire.Admettre(ctx, req.RequestContext.Authorizer.JWT.Claims["username"]); err != nil {
			h.Log.Error("compte non ajouté au groupe", "commandeId", commandeID, "erreur", err)
			return h.refuser(commandeID, refus{"erreur_interne", "Le compte n'a pas pu être admis : recommencez l'association."}), nil
		}
	}
	contenu := "application/json"
	if rep.Statut >= http.StatusBadRequest {
		contenu = "application/problem+json"
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: rep.Statut, Headers: entetes(contenu), Body: string(rep.Corps),
	}, nil
}

// demander complète la requête, la porte au hub et rend sa réponse.
func (h *Handler) demander(ctx context.Context, c messages.Commande) (messages.Reponse, string, *refus) {
	id, err := uuid.NewV7()
	if err != nil {
		return messages.Reponse{}, "", &refus{"erreur_interne", "Identifiant de commande impossible."}
	}
	c.Version, c.CommandeID, c.Nature = messages.Version, id.String(), "humain"
	c.EmiseLe = time.Now().UTC()
	c.ExpireLe = c.EmiseLe.Add(Echeance)
	message, err := json.Marshal(c)
	if err != nil {
		return messages.Reponse{}, c.CommandeID, &refus{"requete_invalide", "Corps illisible."}
	}
	rep, r := h.envoyer(ctx, c.CommandeID, message)
	return rep, c.CommandeID, r
}

// envoyer porte la requête au hub et lit sa réponse, dans le délai de ctx.
func (h *Handler) envoyer(ctx context.Context, commandeID string, message []byte) (messages.Reponse, *refus) {
	var rep messages.Reponse
	brut, err := h.Canal.Commander(ctx, commandeID, message)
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

// Lire fait une lecture de l'API locale au nom d'un compte admis, pour une
// autre fonction que le relais (E09 AD-13). Un refus est rendu en erreur, avec
// son motif.
func (h *Handler) Lire(ctx context.Context, sujet, chemin string) (json.RawMessage, error) {
	statut, corps, err := h.Demander(ctx, messages.Commande{
		Auteur: messages.Auteur{Sujet: sujet}, Methode: http.MethodGet, Chemin: chemin,
	})
	if err != nil {
		return nil, err
	}
	if statut != http.StatusOK {
		var p struct {
			Motif string `json:"motif"`
		}
		if json.Unmarshal(corps, &p) != nil || p.Motif == "" {
			p.Motif = http.StatusText(statut)
		}
		return nil, errors.New(p.Motif)
	}
	return corps, nil
}

// Demander porte au hub une requête d'un compte déjà admis et rend sa réponse.
// Une requête qui n'a pas de réponse est rendue en erreur, avec son motif.
func (h *Handler) Demander(ctx context.Context, c messages.Commande) (int, json.RawMessage, error) {
	attente := h.Attente
	if attente == 0 {
		attente = Attente
	}
	ctx, annuler := context.WithTimeout(ctx, attente)
	defer annuler()
	c.Auteur.Role = roleCompte
	rep, _, r := h.demander(ctx, c)
	if r != nil {
		return 0, nil, errors.New(r.motif)
	}
	return rep.Statut, rep.Corps, nil
}
