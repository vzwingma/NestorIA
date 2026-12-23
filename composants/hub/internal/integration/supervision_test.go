package integration

// Story 4, lot 1 : carte Zigbee, relevé du maillage et équipements connectés.
// Les règles de panne sont testées dans internal/supervision.

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/supervision"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

func demarrerSupervision(cfg *config.Config, pilote *pilotage.Multi, registre *alertes.Registre, log *slog.Logger) (*supervision.Superviseur, func()) {
	passerelles := map[string]supervision.Passerelle{}
	for protocole, p := range pilote.Passerelles() {
		if s, ok := p.(supervision.Passerelle); ok {
			passerelles[protocole] = s
		}
		if a, ok := p.(*z2m.Adaptateur); ok {
			passerelles[z2m.CleBroker] = a.Broker()
		}
	}
	s := supervision.Nouveau(supervision.Options{
		Pieces: cfg.Pieces, Equipements: cfg.Equipements, Seuils: cfg.Supervision.Zigbee,
		Passerelles: passerelles, Pilote: pilote, Alertes: registre, Depot: etats.Ouvrir("", log), Log: log,
		Periode: 50 * time.Millisecond,
	})
	ctx, annuler := context.WithCancel(context.Background())
	fini := make(chan struct{})
	go func() { defer close(fini); s.Surveiller(ctx) }()
	return s, func() { annuler(); <-fini }
}

// E01-REQ-40, 41, 50.
func TestCarteZigbee(t *testing.T) {
	carte := attendre(t, "/api/v1/supervision/zigbee", func(m map[string]any) bool {
		return m["releveLe"] != nil && m["maillage"] != nil
	})
	if len(carte["pieces"].([]any)) == 0 {
		t.Fatalf("carte vide : %v", carte)
	}
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("deconz", "normale"))
	attendre(t, "/api/v1/statuts", func(m map[string]any) bool {
		for _, v := range m["statuts"].([]any) {
			if v := v.(map[string]any); v["cle"] == supervision.CleConnectes {
				return v["equipements"] != nil
			}
		}
		return false
	})
	if r := appeler(t, "POST", "/api/v1/supervision/zigbee/maillage", nil, jetonOK); r.statut != http.StatusAccepted && r.statut != http.StatusConflict {
		t.Fatalf("relevé : %d %s", r.statut, r.corps)
	}
}

func TestCarteZigbeeSansJeton(t *testing.T) {
	if r := appeler(t, "GET", "/api/v1/supervision/zigbee", nil, ""); r.statut != http.StatusUnauthorized {
		t.Errorf("%d", r.statut)
	}
	if r := appeler(t, "POST", "/api/v1/supervision/zigbee/maillage", nil, ""); r.statut != http.StatusUnauthorized {
		t.Errorf("%d", r.statut)
	}
}
