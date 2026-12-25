package api

// Invités (E07 AD-3) : ils n'ont pas de compte. Un code ou un pass signé par le
// hub les fait entrer ; sa signature est contrôlée ici, pour que la maison
// n'ait pas à répondre à des inconnus. Le hub refait tout le contrôle.

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

const (
	prefixeInvite = "/invite"
	cheminEchange = racine + "invites/echange"
	cheminCle     = racine + "invites/cle"

	typeCode = "invitation"
	typePass = "invite"

	// La clé du hub est gardée une heure, et redemandée au plus une fois par
	// minute pour un jeton qui en annonce une autre.
	dureeCle      = time.Hour
	intervalleCle = time.Minute
)

var (
	refusCode = refus{"code_invalide", "Ce code a déjà servi ou n'est plus valable."}
	refusPass = refus{"pass_termine", "Cet accès invité est terminé."}
)

// cleHub : clé publique des codes et des pass.
type cleHub struct {
	KID      string `json:"kid"`
	Cle      []byte `json:"cle"`
	Emetteur string `json:"emetteur"`
}

// cles garde la dernière clé lue, le temps de vie de la fonction.
type cles struct {
	mu   sync.Mutex
	cle  cleHub
	luLe time.Time
}

// invite contrôle le code ou le pass de la requête et rend le pass à
// transmettre, vide pour un échange de code.
func (h *Handler) invite(ctx context.Context, req events.APIGatewayV2HTTPRequest, chemin string, corps json.RawMessage) (string, *refus) {
	if chemin == cheminEchange {
		var d struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(corps, &d) != nil {
			return "", &refusCode
		}
		return "", h.verifier(ctx, d.Code, typeCode, refusCode)
	}
	pass, _ := strings.CutPrefix(req.Headers["authorization"], "Bearer ")
	return pass, h.verifier(ctx, pass, typePass, refusPass)
}

func (h *Handler) verifier(ctx context.Context, brut, typ string, non refus) *refus {
	var lu struct {
		Type string `json:"typ"`
		jwt.RegisteredClaims
	}
	var (
		cle   cleHub
		panne *refus
	)
	_, err := jwt.ParseWithClaims(brut, &lu, func(t *jwt.Token) (any, error) {
		// Rien n'est encore vérifié : un jeton d'une autre forme ou périmé ne
		// fait pas demander la clé au hub.
		if lu.Type != typ || lu.ExpiresAt == nil || !time.Now().Before(lu.ExpiresAt.Time) {
			return nil, jwt.ErrTokenInvalidClaims
		}
		kid, _ := t.Header["kid"].(string)
		if cle, panne = h.cle(ctx, kid); panne != nil || cle.KID != kid || len(cle.Cle) != ed25519.PublicKeySize {
			return nil, jwt.ErrTokenUnverifiable
		}
		return ed25519.PublicKey(cle.Cle), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}), jwt.WithExpirationRequired())
	if panne != nil {
		return panne
	}
	if err != nil || lu.Issuer != cle.Emetteur {
		return &non
	}
	return nil
}

// cle du hub : gardée, ou redemandée par le canal.
func (h *Handler) cle(ctx context.Context, kid string) (cleHub, *refus) {
	h.cles.mu.Lock()
	defer h.cles.mu.Unlock()
	age := time.Since(h.cles.luLe)
	if age < intervalleCle || (age < dureeCle && h.cles.cle.KID == kid) {
		return h.cles.cle, nil
	}
	rep, _, r := h.demander(ctx, messages.Commande{Auteur: messages.Auteur{Role: roleInvite}, Methode: http.MethodGet, Chemin: cheminCle})
	if r != nil {
		return cleHub{}, r
	}
	var lue cleHub
	if rep.Statut != http.StatusOK || json.Unmarshal(rep.Corps, &lue) != nil {
		return cleHub{}, &refus{"hub_a_mettre_a_jour", "Le hub doit être mis à jour pour accueillir un invité."}
	}
	h.cles.cle, h.cles.luLe = lue, time.Now()
	return lue, nil
}
