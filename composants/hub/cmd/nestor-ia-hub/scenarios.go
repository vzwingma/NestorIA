package main

import (
	"context"
	"log/slog"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
)

// presenceDe lit la présence publiée par le moniteur.
func presenceDe(maison *presence.Moniteur) func() string {
	return func() string {
		for _, s := range maison.Statuts() {
			if s.Cle == presence.ClePresence {
				return s.Valeur
			}
		}
		return presence.Inconnue
	}
}

// demarrerScenarios lance le moteur et renvoie de quoi l'arrêter.
func demarrerScenarios(ctx context.Context, cfg *config.Config, maison *presence.Moniteur, calendrier *phases.Moteur,
	depot *etats.Depot, pilote *pilotage.Multi, jl *journal.Journal, log *slog.Logger) (*scenarios.Moteur, func()) {
	moteur := scenarios.Nouveau(scenarios.Options{
		Scenarios: cfg.Scenarios, Equipements: cfg.Equipements, Groupes: cfg.Groupes,
		Commandes:  &commandes.Service{Pilote: pilote, Journal: jl, Log: log},
		Calendrier: calendrier, Presence: presenceDe(maison), Depot: depot, Log: log,
	})
	ctx, annuler := context.WithCancel(ctx)
	fini := make(chan struct{})
	go func() {
		defer close(fini)
		moteur.Surveiller(ctx)
	}()
	return moteur, func() {
		annuler()
		<-fini
	}
}
