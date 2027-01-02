package main

// Sauvegarde sur le NAS et restauration (story 4, AD-37, AD-38).

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

// configurerSauvegarde lit les variables du NAS : absentes, aucune sauvegarde
// (l'alerte le signale après 48 h) ; illisibles, elles sont refusées en les
// nommant.
func configurerSauvegarde(log *slog.Logger) (*sauvegarde.NAS, error) {
	a := sauvegarde.Acces{
		URL:         os.Getenv("NESTOR_IA_SAUVEGARDE_URL"),
		Utilisateur: os.Getenv("NESTOR_IA_SAUVEGARDE_UTILISATEUR"),
		MotDePasse:  os.Getenv("NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE"),
		Empreinte:   os.Getenv("NESTOR_IA_SAUVEGARDE_EMPREINTE"),
	}
	if a.URL == "" {
		log.Warn("NESTOR_IA_SAUVEGARDE_URL absente : aucune sauvegarde sur le NAS")
		return nil, nil
	}
	nas, err := sauvegarde.Nouveau(a)
	if err != nil {
		return nil, err
	}
	if a.Utilisateur == "" || a.MotDePasse == "" {
		log.Warn("compte du NAS absent (NESTOR_IA_SAUVEGARDE_UTILISATEUR, _MOT_DE_PASSE) : aucune sauvegarde")
		return nil, nil
	}
	return nas, nil
}

func optionsSauvegarde(o *options, cfg *config.Config, cle secrets.Cle, nas *sauvegarde.NAS, registre *alertes.Registre, depot *etats.Depot, log *slog.Logger) sauvegarde.Options {
	opts := sauvegarde.Options{
		NAS: nas, Cle: cle, Donnees: o.donnees, Config: fichiersConfig(cfg), Heure: cfg.Supervision.HeureSauvegarde,
		Alertes: registre, Depot: depot, Log: log,
	}
	if o.deconzDossier != "" && slices.ContainsFunc(cfg.Equipements, func(e modele.Equipement) bool { return e.Protocole == deconz.Protocole }) {
		opts.Deconz = func(ctx context.Context) ([]byte, error) { return deconz.CopierBase(ctx, o.deconzDossier) }
	}
	return opts
}

func fichiersConfig(cfg *config.Config) map[string]string {
	out := map[string]string{}
	for _, f := range cfg.Fichiers {
		out[f.Nom] = f.Contenu
	}
	return out
}

// preparerSauvegarde lit ce que les commandes « sauvegarde » exigent.
func preparerSauvegarde(fs *flag.FlagSet, o *options, args []string, erreurs io.Writer) (*config.Config, *sauvegarde.NAS, secrets.Cle, *slog.Logger, error) {
	if err := fs.Parse(args); err != nil {
		return nil, nil, nil, nil, err
	}
	log := slog.New(slog.NewTextHandler(erreurs, nil))
	cfg, err := config.Charger(o.config)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	nas, err := configurerSauvegarde(log)
	if err == nil && nas == nil {
		err = errors.New("réglages du NAS absents (NESTOR_IA_SAUVEGARDE_URL, _UTILISATEUR, _MOT_DE_PASSE)")
	}
	if err != nil {
		return nil, nil, nil, nil, err
	}
	cle, err := secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE"))
	if err == nil && cle == nil {
		err = errors.New("absente")
	}
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	return cfg, nas, cle, log, nil
}

// testerSauvegarde fait une sauvegarde tout de suite. Elle n'écrit rien dans
// le volume : le hub en service reste seul à tenir etats.json.
func testerSauvegarde(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("sauvegarde tester", erreurs)
	cfg, nas, cle, log, err := preparerSauvegarde(fs, o, args, erreurs)
	if err != nil {
		return err
	}
	// Sans l'archive de Zigbee2MQTT, l'essai remplacerait celle du jour par une
	// archive sans réseau Zigbee.
	opts := optionsSauvegarde(o, cfg, cle, nas, alertes.Nouveau(nil), etats.Ouvrir("", log), log)
	if eqs := slices.DeleteFunc(slices.Clone(cfg.Equipements), func(e modele.Equipement) bool { return e.Protocole != z2m.Protocole }); len(eqs) > 0 {
		zigbee, err := connecterZ2M(o, "nestor-ia-hub-"+o.hubID+"-sauvegarde", eqs, nil, log)
		if err != nil {
			return err
		}
		defer zigbee.Fermer()
		opts.Zigbee = zigbee.Archive
	}
	s := sauvegarde.Creer(opts)
	ctx, fin := context.WithTimeout(context.Background(), 10*time.Minute)
	defer fin()
	if err := s.Envoyer(ctx, time.Now().UTC()); err != nil {
		return err
	}
	fmt.Fprintln(sortie, "sauvegarde envoyée et relue sur le NAS")
	return nil
}

func restaurerSauvegarde(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("sauvegarde restaurer", erreurs)
	remplacer := fs.Bool("remplacer", false, "écraser les fichiers déjà présents dans le volume")
	cfg, nas, cle, _, err := preparerSauvegarde(fs, o, args, erreurs)
	if err != nil {
		return err
	}
	ctx, fin := context.WithTimeout(context.Background(), 10*time.Minute)
	defer fin()
	b, err := sauvegarde.Restaurer(ctx, nas, cle, o.donnees, fichiersConfig(cfg), *remplacer)
	if err != nil {
		return err
	}
	fmt.Fprintf(sortie, "archive %s du %s restaurée dans %s : %s\n", b.Archive, b.Le.UTC().Format(time.RFC3339),
		filepath.Clean(o.donnees), strings.Join(b.Fichiers, ", "))
	for _, f := range slices.Sorted(maps.Keys(b.Anciens)) {
		fmt.Fprintf(sortie, "attention : %s repris d'une archive plus ancienne, %s\n", f, b.Anciens[f])
	}
	if len(b.Ecarts) > 0 {
		fmt.Fprintf(sortie, "attention : configuration différente de celle de l'image pour %s (l'image fait foi)\n", strings.Join(b.Ecarts, ", "))
	}
	fmt.Fprintln(sortie, "démarrez le hub, puis réémettez les jetons")
	return nil
}
