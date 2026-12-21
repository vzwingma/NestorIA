package freebox

import (
	"context"
	"errors"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// FichierJeton est le nom du jeton chiffré dans le volume de données.
const FichierJeton = "freebox.jeton"

// RepriseRefus : délai avant de réessayer un jeton refusé (AD-26).
const RepriseRefus = 5 * time.Minute

// ErrNonAutorisee : jeton absent, illisible, refusé ou révoqué.
var ErrNonAutorisee = errors.New("Freebox : NestorIA n'est pas autorisé")

// Acces lit la Freebox avec le jeton chiffré du disque, relu à chaque relevé :
// une nouvelle autorisation est prise en compte sans redémarrer.
type Acces struct {
	Client *Client
	Cle    secrets.Cle
	Chemin string

	refuse  string
	reprise time.Time
}

// Lire fait un relevé complet.
func (a *Acces) Lire(ctx context.Context) (Releve, error) {
	clair, err := a.Cle.Dechiffrer(a.Chemin)
	if err != nil {
		return Releve{}, ErrNonAutorisee
	}
	jeton := string(clair)
	if jeton == a.refuse && time.Now().Before(a.reprise) {
		return Releve{}, ErrNonAutorisee
	}
	a.Client.Definir(jeton)
	r, err := a.Client.Lire(ctx)
	switch code(err) {
	case "invalid_token", "pending_token", "insufficient_rights":
		a.refuse, a.reprise = jeton, time.Now().Add(RepriseRefus)
		return r, ErrNonAutorisee
	}
	return r, err
}

// Version renvoie la version d'API annoncée.
func (a *Acces) Version(ctx context.Context) (string, error) { return a.Client.Version(ctx) }
