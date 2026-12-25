package main

// Notifications des téléphones par Firebase (E06 AD-41 à AD-50).

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
)

// configurerNotifications lit la clé Firebase : absente, rien n'est envoyé ;
// illisible, elle est refusée sans être citée. NESTOR_IA_NOTIFICATIONS_URL ne
// sert qu'aux tests.
func configurerNotifications() (*notifications.Compte, error) {
	compte, err := notifications.LireCompte(os.Getenv("NESTOR_IA_NOTIFICATIONS_CLE"))
	if err != nil {
		return nil, fmt.Errorf("NESTOR_IA_NOTIFICATIONS_CLE : %w", err)
	}
	return compte, nil
}

// demarrerNotifications lance l'envoi ; arreter l'attend.
func demarrerNotifications(o *options, compte *notifications.Compte, registre *alertes.Registre,
	cfg *config.Config, vide func() bool, log *slog.Logger) (*notifications.Service, func()) {
	s := notifications.Nouveau(notifications.Options{
		Compte: compte, URL: os.Getenv("NESTOR_IA_NOTIFICATIONS_URL"),
		Chemin: filepath.Join(o.donnees, notifications.Fichier), Alertes: registre, Fuseau: cfg.Calendrier.Fuseau,
		Admis: func(sujet string) bool { return cfg.Profils.De(sujet).Role.Suffit(modele.Utilisateur) },
		Noms:  nomsDe(cfg), Vide: vide,
		Log: logs.Pour(log, logs.Notification),
	})
	ctx, annuler := context.WithCancel(context.Background())
	fini := make(chan struct{})
	go func() { defer close(fini); s.Surveiller(ctx) }()
	return s, func() { annuler(); <-fini }
}
