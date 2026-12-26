// Package portier garde l'annuaire Cognito (E05 AD-14) : seul un
// administrateur crée un profil, sauf un compte Google pendant qu'un
// téléphone appairé a un ticket en cours (E05 AD-55).
package portier

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// creationAdmin est la seule origine admise d'un nouveau profil.
const creationAdmin = "PreSignUp_AdminCreateUser"

// compteGoogle : première connexion d'un compte Google inconnu.
const compteGoogle = "PreSignUp_ExternalProvider"

// Hub dit si une association est en cours ; faux aussi s'il ne répond pas.
type Hub interface {
	TicketAttendu(ctx context.Context) bool
}

// ErrRefus est rendue à Cognito, qui n'émet alors ni profil ni jeton.
var ErrRefus = errors.New("compte non autorisé")

// Handler traite le déclencheur « pre sign-up » de Cognito.
type Handler struct {
	Log *slog.Logger
	Hub Hub // nil : personne n'est attendu
}

// Traiter accepte la création par un administrateur, et celle d'un compte
// Google attendu par le hub ; il refuse tout le reste.
func (h *Handler) Traiter(ctx context.Context, e events.CognitoEventUserPoolsPreSignup) (events.CognitoEventUserPoolsPreSignup, error) {
	if e.TriggerSource == creationAdmin {
		return e, nil
	}
	// Le compte créé n'a aucun droit : ni groupe, ni profil dans le hub.
	if e.TriggerSource == compteGoogle && h.Hub != nil && h.Hub.TicketAttendu(ctx) {
		h.Log.Info("compte créé pour une association", "identifiant", identifiant(e.UserName))
		return e, nil
	}
	// L'identifiant sert à rattacher le compte (AD-13) ; ni nom ni adresse
	// entière ne sont journalisés.
	h.Log.Info("compte refusé", "origine", e.TriggerSource,
		"identifiant", identifiant(e.UserName),
		"adresse", masquer(e.Request.UserAttributes["email"]))
	return e, ErrRefus
}

// identifiant retire le préfixe du fournisseur : « Google_123 » donne « 123 ».
// Sans fournisseur, le nom est une adresse saisie : on ne la garde pas.
func identifiant(nom string) string {
	fournisseur, id, ok := strings.Cut(nom, "_")
	if !ok || !strings.EqualFold(fournisseur, "google") {
		return ""
	}
	return id
}

// masquer garde les deux premiers caractères et le domaine.
func masquer(adresse string) string {
	if adresse == "" {
		return ""
	}
	debut, domaine, ok := strings.Cut(adresse, "@")
	lettres := []rune(debut)
	if len(lettres) > 2 {
		lettres = lettres[:2]
	}
	if !ok {
		return string(lettres) + "…"
	}
	return string(lettres) + "…@" + domaine
}
