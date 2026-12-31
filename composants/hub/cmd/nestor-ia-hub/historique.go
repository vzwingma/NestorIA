package main

// Historique des mesures dans MongoDB Atlas (E05 AD-70 à AD-78).

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/historique"
	"github.com/vzwingma/NestorIA/composants/hub/internal/horloge"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/machine"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

type reglagesHistorique struct {
	base    historique.Base   // nil : pas d'historique
	mongo   *historique.Mongo // la même, pour la consommation d'électricité
	periode time.Duration
}

// configurerHistorique lit l'adresse d'Atlas : absente, rien n'est relevé ;
// illisible, elle est refusée sans être citée. NESTOR_IA_HISTORIQUE_PERIODE ne
// sert qu'à accélérer les tests de bout en bout.
func configurerHistorique() (reglagesHistorique, error) {
	r := reglagesHistorique{periode: historique.Periode}
	if v := os.Getenv("NESTOR_IA_HISTORIQUE_PERIODE"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second || d > historique.Periode {
			return r, fmt.Errorf("NESTOR_IA_HISTORIQUE_PERIODE : durée attendue, de 1s à %v", historique.Periode)
		}
		r.periode = d
	}
	adresse := os.Getenv("NESTOR_IA_HISTORIQUE_URL")
	if adresse == "" {
		return r, nil
	}
	base, err := historique.NouvelleMongo(adresse)
	if err != nil {
		return r, fmt.Errorf("NESTOR_IA_HISTORIQUE_URL : %w", err)
	}
	r.base, r.mongo = base, base
	return r, nil
}

// demarrer lance le relevé et l'envoi ; le service existe aussi sans base, pour
// répondre que l'historique n'est pas réglé.
func (r reglagesHistorique) demarrer(o *options, cfg *config.Config, pilote *pilotage.Multi,
	pi *machine.Releveur, registre *alertes.Registre, log *slog.Logger) *historique.Service {
	s := historique.Nouveau(historique.Options{
		Base: r.base, Equipements: cfg.Equipements, Etat: pilote.Etat, Pi: pi.Mesures, Fuseau: cfg.Calendrier.Fuseau,
		Alertes: registre, Chemin: filepath.Join(o.donnees, historique.Fichier), EcrireFichier: secrets.EcrireAtomique,
		Synchronisee: horloge.Synchronisee, Periode: r.periode, Log: logs.Pour(log, logs.Historique),
	})
	s.Demarrer()
	return s
}
