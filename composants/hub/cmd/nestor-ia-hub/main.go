// Commande nestor-ia-hub : le hub local NestorIA.
//
//	nestor-ia-hub serve            démarre le hub
//	nestor-ia-hub config verifier  vérifie la configuration et sort
//	nestor-ia-hub cle generer      crée la clé Ed25519 des jetons (serve la crée aussi si absente)
//	nestor-ia-hub jeton emettre    émet un jeton d'appareil (secours, ADR-0005 voie c)
//	nestor-ia-hub id               génère un UUID v7 pour un nouvel objet de configuration
//	nestor-ia-hub version          affiche la version
//
// Chaque option a une variable d'environnement NESTOR_IA_* équivalente.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

// version est fixée à la construction (-ldflags "-X main.version=...").
var version = "dev"

const (
	fichierCle     = "cle-jetons.pem"
	fichierJournal = "journal.jsonl"
)

func main() {
	if err := executer(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "nestor-ia-hub :", err)
		os.Exit(1)
	}
}

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

type options struct {
	config, donnees, ecoute, broker, hubID string
	delaiAccuse                            time.Duration
}

func drapeaux(nom string, sortie io.Writer) (*flag.FlagSet, *options) {
	fs := flag.NewFlagSet(nom, flag.ContinueOnError)
	fs.SetOutput(sortie)
	o := &options{}
	fs.StringVar(&o.config, "config", env("NESTOR_IA_CONFIG", "/etc/nestor-ia/config"), "dossier de configuration (pieces.yaml, equipements.yaml)")
	fs.StringVar(&o.donnees, "donnees", env("NESTOR_IA_DONNEES", "/var/lib/nestor-ia"), "dossier des données (clé, journal)")
	fs.StringVar(&o.ecoute, "ecoute", env("NESTOR_IA_ECOUTE", ":8080"), "adresse d'écoute de l'API locale")
	fs.StringVar(&o.broker, "broker", env("NESTOR_IA_BROKER", "tcp://127.0.0.1:1883"), "broker MQTT local")
	fs.StringVar(&o.hubID, "hub-id", env("NESTOR_IA_HUB_ID", "hub-maison"), "identifiant du hub (émetteur des jetons)")
	delai, _ := time.ParseDuration(env("NESTOR_IA_DELAI_ACCUSE", "2s"))
	fs.DurationVar(&o.delaiAccuse, "delai-accuse", delai, "attente maximale de l'accusé d'une commande")
	return fs, o
}

func executer(args []string, sortie, erreurs io.Writer) error {
	if len(args) == 0 {
		return errors.New("sous-commande attendue : serve, config verifier, cle generer, jeton emettre, id, version")
	}
	switch strings.Join(args[:min(2, len(args))], " ") {
	case "config verifier":
		fs, o := drapeaux("config verifier", erreurs)
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		cfg, err := config.Charger(o.config)
		if err != nil {
			return err
		}
		fmt.Fprintf(sortie, "configuration valide : %d pièces, %d équipements\n", len(cfg.Pieces), len(cfg.Equipements))
		return nil
	case "cle generer":
		fs, o := drapeaux("cle generer", erreurs)
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		cle, err := jeton.Generer(filepath.Join(o.donnees, fichierCle))
		if err != nil {
			return err
		}
		fmt.Fprintf(sortie, "clé créée, kid %s\n", cle.KID)
		return nil
	case "jeton emettre":
		return emettreJeton(args[2:], sortie, erreurs)
	}
	switch args[0] {
	case "serve":
		fs, o := drapeaux("serve", erreurs)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return servir(o)
	case "version":
		fmt.Fprintln(sortie, version)
		return nil
	case "id":
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		fmt.Fprintln(sortie, id)
		return nil
	}
	return fmt.Errorf("sous-commande inconnue %q", strings.Join(args, " "))
}

func emettreJeton(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("jeton emettre", erreurs)
	var d jeton.Demande
	fs.StringVar(&d.Sujet, "sujet", "", "identifiant de la personne")
	fs.StringVar(&d.Role, "role", jeton.RoleAdmin, "rôle : admin ou enfant")
	fs.StringVar(&d.Appareil, "appareil", "", "identifiant de l'appareil")
	fs.DurationVar(&d.Validite, "validite", jeton.Validite, "durée de validité")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cle, err := jeton.Charger(filepath.Join(o.donnees, fichierCle))
	if err != nil {
		return err
	}
	j, err := (&jeton.Emetteur{HubID: o.hubID, Cle: cle}).Emettre(d)
	if err != nil {
		return err
	}
	fmt.Fprintln(sortie, j)
	return nil
}

func servir(o *options) error {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := config.Charger(o.config)
	if err != nil {
		return err
	}
	cle, err := chargerOuCreerCle(filepath.Join(o.donnees, fichierCle), log)
	if err != nil {
		return err
	}
	jl, err := journal.Ouvrir(filepath.Join(o.donnees, fichierJournal), 1000)
	if err != nil {
		return err
	}
	defer jl.Fermer()
	pilote, err := z2m.Nouveau(z2m.Options{
		Broker: o.broker, ClientID: "nestor-ia-hub-" + o.hubID, DelaiAccuse: o.delaiAccuse,
		Utilisateur: os.Getenv("NESTOR_IA_MQTT_UTILISATEUR"), MotDePasse: os.Getenv("NESTOR_IA_MQTT_MOT_DE_PASSE"),
	}, cfg.Equipements, log)
	if err != nil {
		return err
	}
	defer pilote.Fermer()

	srv := &api.Serveur{
		Pieces: cfg.Pieces, Equipements: cfg.Equipements, Config: cfg, Pilote: pilote,
		Jetons: &jeton.Emetteur{HubID: o.hubID, Cle: cle}, Journal: jl, Log: log, Version: version,
	}
	hs := &http.Server{
		Addr: o.ecoute, Handler: srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, annuler := context.WithTimeout(context.Background(), 5*time.Second)
		defer annuler()
		_ = hs.Shutdown(c)
	}()
	log.Info("hub démarré", "version", version, "ecoute", o.ecoute, "kid", cle.KID,
		"pieces", len(cfg.Pieces), "equipements", len(cfg.Equipements))
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// chargerOuCreerCle charge la clé des jetons, ou la crée au premier démarrage
// (volume de données vide d'un conteneur neuf).
func chargerOuCreerCle(chemin string, log *slog.Logger) (*jeton.Cle, error) {
	if _, err := os.Stat(chemin); errors.Is(err, os.ErrNotExist) {
		cle, err := jeton.Generer(chemin)
		if err != nil {
			return nil, fmt.Errorf("clé des jetons : %w", err)
		}
		log.Info("clé des jetons créée au premier démarrage", "kid", cle.KID)
		return cle, nil
	}
	cle, err := jeton.Charger(chemin)
	if err != nil {
		return nil, fmt.Errorf("clé des jetons : %w", err)
	}
	return cle, nil
}
