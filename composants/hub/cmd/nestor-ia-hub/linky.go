package main

// Consommation d'électricité relevée chez Conso API (E08 AD-1 à AD-7).

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/historique"
	"github.com/vzwingma/NestorIA/composants/hub/internal/horloge"
	"github.com/vzwingma/NestorIA/composants/hub/internal/linky"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// configurerLinky lit le jeton et le numéro de compteur : absents, rien n'est
// relevé ; incomplets, ils sont refusés sans être cités.
func configurerLinky() (*linky.Acces, error) {
	acces, err := linky.LireAcces(os.Getenv("NESTOR_IA_LINKY_JETON"), os.Getenv("NESTOR_IA_LINKY_PRM"))
	if err != nil {
		return nil, fmt.Errorf("NESTOR_IA_LINKY_JETON et NESTOR_IA_LINKY_PRM : %w", err)
	}
	return acces, nil
}

// demarrerLinky lance le relevé ; le service existe aussi sans accès, pour
// rendre ce qui est déjà connu.
func demarrerLinky(o *options, acces *linky.Acces, base *historique.Mongo, cfg *config.Config,
	registre *alertes.Registre, log *slog.Logger) *linky.Service {
	reglages := linky.Options{
		Acces: acces, Tarifs: cfg.Tarifs, Fuseau: cfg.Calendrier.Fuseau, Alertes: registre,
		Chemin: filepath.Join(o.donnees, linky.Fichier), EcrireFichier: secrets.EcrireAtomique,
		Synchronisee: horloge.Synchronisee, Log: logs.Pour(log, logs.Linky),
	}
	if base != nil {
		reglages.Base = linky.NouvelleMongo(base)
	}
	s := linky.Nouveau(reglages)
	s.Demarrer()
	return s
}
