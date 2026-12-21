package horloge

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
)

// E01-REQ-54.
func TestHorlogeNonSynchronisee(t *testing.T) {
	r := alertes.Nouveau(nil)
	var ok atomic.Bool
	ctx, annuler := context.WithCancel(context.Background())
	defer annuler()
	go Surveiller(ctx, r, func() (bool, error) { return ok.Load(), nil }, 0, time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	attendre := func(etat string) {
		for fin := time.Now().Add(time.Second); time.Now().Before(fin); time.Sleep(time.Millisecond) {
			if len(r.Lister(etat, 10)) == 1 {
				return
			}
		}
		t.Fatalf("alerte %s attendue : %v", etat, r.Toutes())
	}
	attendre(alertes.Ouverte)
	ok.Store(true)
	attendre(alertes.Resolue)
}

func TestLectureReelle(t *testing.T) {
	if _, err := Synchronisee(); err != nil {
		t.Fatal(err)
	}
}
