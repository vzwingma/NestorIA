package freebox

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"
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

	mu      sync.Mutex // les lectures d'adresses sont concurrentes
	refuse  string
	reprise time.Time
}

// Lire fait un relevé complet.
func (a *Acces) Lire(ctx context.Context) (r Releve, err error) {
	err = a.avecJeton(func() error {
		r, err = a.Client.Lire(ctx)
		return err
	})
	return r, err
}

// AdresseMAC de l'appareil actif qui porte l'adresse IP (E05 AD-81).
func (a *Acces) AdresseMAC(ctx context.Context, ip netip.Addr) (mac net.HardwareAddr, err error) {
	err = a.avecJeton(func() error {
		mac, err = a.Client.AdresseMAC(ctx, ip)
		return err
	})
	return mac, err
}

// avecJeton fait une lecture avec le jeton du disque ; un jeton refusé n'est
// réessayé qu'après RepriseRefus.
func (a *Acces) avecJeton(lire func() error) error {
	clair, err := a.Cle.Dechiffrer(a.Chemin)
	if err != nil {
		return ErrNonAutorisee
	}
	jeton := string(clair)
	a.mu.Lock()
	refuse := jeton == a.refuse && time.Now().Before(a.reprise)
	a.mu.Unlock()
	if refuse {
		return ErrNonAutorisee
	}
	a.Client.Definir(jeton)
	err = lire()
	switch code(err) {
	case "invalid_token", "pending_token", "insufficient_rights":
		a.mu.Lock()
		a.refuse, a.reprise = jeton, time.Now().Add(RepriseRefus)
		a.mu.Unlock()
		return ErrNonAutorisee
	}
	return err
}

// Version renvoie la version d'API annoncée.
func (a *Acces) Version(ctx context.Context) (string, error) { return a.Client.Version(ctx) }
