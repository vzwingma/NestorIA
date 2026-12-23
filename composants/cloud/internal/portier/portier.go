// Package portier garde l'annuaire Cognito (E05 AD-14) : seul un
// administrateur crée un profil. Un compte Google non rattaché est refusé.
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

// ErrRefus est rendue à Cognito, qui n'émet alors ni profil ni jeton.
var ErrRefus = errors.New("compte non autorisé")

// Handler traite le déclencheur « pre sign-up » de Cognito.
type Handler struct {
	Log *slog.Logger
}

// Traiter accepte la création par un administrateur et refuse tout le reste.
func (h *Handler) Traiter(_ context.Context, e events.CognitoEventUserPoolsPreSignup) (events.CognitoEventUserPoolsPreSignup, error) {
	if e.TriggerSource == creationAdmin {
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
