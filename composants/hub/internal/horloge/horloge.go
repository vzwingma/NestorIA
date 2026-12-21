// Package horloge dit si l'horloge Linux est synchronisée (E01-REQ-54, AD-28)
// et tient l'alerte correspondante.
package horloge

import (
	"context"
	"log/slog"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
)

// Délais de la surveillance : 60 s après le démarrage, puis chaque minute.
const (
	Attente = time.Minute
	Periode = time.Minute
)

// Surveiller ouvre et résout l'alerte jusqu'à l'annulation de ctx.
func Surveiller(ctx context.Context, r *alertes.Registre, synchronisee func() (bool, error), attente, periode time.Duration, log *slog.Logger) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(attente):
	}
	for {
		ok, err := synchronisee()
		switch {
		case err != nil:
			log.Warn("état de l'horloge illisible", "erreur", err)
		case ok:
			r.Resoudre(alertes.HorlogeNonSynchronisee, nil)
		default:
			r.Ouvrir(alertes.HorlogeNonSynchronisee, nil, "Horloge du Raspberry Pi non synchronisée.")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(periode):
		}
	}
}
