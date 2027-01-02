package tydom

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Un client parti avant l'envoi ne coupe pas la liaison avec la box, partagée
// par tous les équipements.
func TestAnnuleeSansCoupure(t *testing.T) {
	b := monter(t, nil).pret(t)
	ctx, annuler := context.WithCancel(context.Background())
	annuler()
	for range 20 {
		if _, err := b.Commander(ctx, salon, modele.Position, 30); !errors.Is(err, context.Canceled) {
			t.Fatalf("annulation du client attendue : %v", err)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if d := b.Etat(salon).Disponibilite; d != modele.Disponible {
		t.Fatalf("liaison coupée : %v", d)
	}
}
