// Commande nestor-ia-sim : simulateurs des passerelles, pour les tests.
//
//	nestor-ia-sim [options]         simule au format Zigbee2MQTT les équipements
//	                                zigbee2mqtt de la configuration dont l'adresse
//	                                commence par « sim_ » (E01-REQ-10) ;
//	nestor-ia-sim deconz [options]  faux deCONZ : API REST et flux WebSocket,
//	                                données fixes (AD-9).
//
//	nestor-ia-sim freebox [options] fausse Freebox : autorisation, Wi-Fi, connexion,
//	                                réseau local et pannes par /controle.
//
//	nestor-ia-sim tydom [options]   fausse box Tydom (E02) : volets, télécommande
//	                                et pannes par /controle.
//
//	nestor-ia-sim nas [options]     faux NAS : dossier WebDAV en HTTPS, certificat
//	                                auto-signé neuf à chaque démarrage.
//	nestor-ia-sim aws [options]     faux AWS IoT Core (E05) ; « aws preparer »
//	                                écrit les clés de test.
//
// Il ne touche ni le vrai deCONZ ni la clé ConBee.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz/faux"
	fauxfbx "github.com/vzwingma/NestorIA/composants/hub/internal/freebox/faux"
	fauxnas "github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/simulateur"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

func main() {
	// Mêmes protocoles que le hub, pour lire la même configuration.
	config.EnregistrerProtocole(config.Protocole{Nom: z2m.Protocole, CleAdresse: z2m.CleAdresse, Valider: z2m.ValiderAdresse})
	config.EnregistrerProtocole(config.Protocole{Nom: deconz.Protocole, CleAdresse: deconz.CleAdresse, Valider: deconz.ValiderAdresse})
	config.EnregistrerProtocole(config.Protocole{Nom: tydom.Protocole, CleAdresse: tydom.CleAdresse, Valider: tydom.ValiderAdresse, Types: tydom.Types()})

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	var err error
	if len(os.Args) > 1 && os.Args[1] == "deconz" {
		err = fauxDeconz(os.Args[2:], log)
	} else if len(os.Args) > 1 && os.Args[1] == "aws" {
		err = fauxAWS(os.Args[2:], log)
	} else if len(os.Args) > 1 && os.Args[1] == "tydom" {
		err = fausseTydom(os.Args[2:], log)
	} else if len(os.Args) > 1 && os.Args[1] == "freebox" {
		err = fausseFreebox(os.Args[2:], log)
	} else if len(os.Args) > 1 && os.Args[1] == "nas" {
		err = fauxNas(os.Args[2:], log)
	} else if len(os.Args) > 1 && os.Args[1] == "firebase" {
		err = fauxFirebase(os.Args[2:], log)
	} else {
		err = simulateurZ2M(os.Args[1:], log)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "nestor-ia-sim :", err)
		os.Exit(1)
	}
}

func attendreArret() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

func simulateurZ2M(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("nestor-ia-sim", flag.ContinueOnError)
	dossier := fs.String("config", env("NESTOR_IA_CONFIG", "/etc/nestor-ia/config"), "dossier de configuration du hub")
	broker := fs.String("broker", env("NESTOR_IA_BROKER", "tcp://127.0.0.1:1883"), "broker MQTT local")
	periode := fs.Duration("periode", time.Minute, "intervalle des mesures des capteurs")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Charger(*dossier)
	if err != nil {
		return err
	}
	var eqs []simulateur.Equipement
	for _, e := range cfg.Equipements {
		if e.Protocole == z2m.Protocole && strings.HasPrefix(e.Adresse, "sim_") {
			eqs = append(eqs, simulateur.Equipement{Nom: e.Adresse, Type: e.Type})
		}
	}
	if len(eqs) == 0 {
		return errors.New("aucun équipement zigbee2mqtt dont l'adresse commence par sim_")
	}
	sim, err := simulateur.Demarrer(*broker, eqs, *periode, log)
	if err != nil {
		return err
	}
	attendreArret()
	sim.Arreter()
	return nil
}

// fauxDeconz sert le faux deCONZ : REST et WebSocket sur le même port,
// annoncé comme websocketport.
func fauxDeconz(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("nestor-ia-sim deconz", flag.ContinueOnError)
	ecoute := fs.String("ecoute", env("NESTOR_IA_ECOUTE", ":9102"), "adresse d'écoute (REST et WebSocket)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cle := os.Getenv("NESTOR_IA_DECONZ_CLE")
	if cle == "" {
		return errors.New("NESTOR_IA_DECONZ_CLE attendue (clé acceptée par le faux deCONZ)")
	}
	_, p, err := net.SplitHostPort(*ecoute)
	if err != nil {
		return fmt.Errorf("--ecoute %q : %w", *ecoute, err)
	}
	port, err := strconv.Atoi(p)
	if err != nil {
		return fmt.Errorf("--ecoute %q : port attendu", *ecoute)
	}
	f := faux.Nouveau(cle, log)
	f.DefinirPortWebSocket(port)
	hs := &http.Server{Addr: *ecoute, Handler: f, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		attendreArret()
		ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
		defer annuler()
		_ = hs.Shutdown(ctx)
	}()
	log.Info("faux deCONZ démarré", "ecoute", *ecoute)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// fausseFreebox sert la Freebox simulée des tests (AD-9). « --telephone »
// associe un appareil au Wi-Fi dès le démarrage.
func fausseFreebox(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("nestor-ia-sim freebox", flag.ContinueOnError)
	ecoute := fs.String("ecoute", env("NESTOR_IA_ECOUTE", ":9103"), "adresse d'écoute")
	telephone := fs.String("telephone", env("NESTOR_IA_SIM_TELEPHONE", ""), "adresse d'un téléphone associé au Wi-Fi")
	if err := fs.Parse(args); err != nil {
		return err
	}
	f := fauxfbx.Nouvelle()
	if *telephone != "" {
		f.Modifier(func(e *fauxfbx.Etat) { e.Stations[*telephone] = "telephone-simule" })
	}
	hs := &http.Server{Addr: *ecoute, Handler: f, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		attendreArret()
		ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
		defer annuler()
		_ = hs.Shutdown(ctx)
	}()
	log.Info("fausse Freebox démarrée", "ecoute", *ecoute)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// fauxNas sert le dossier WebDAV simulé des tests (AD-37). Le hub l'accepte
// par l'empreinte du certificat, qu'il affiche au premier essai.
func fauxNas(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("nestor-ia-sim nas", flag.ContinueOnError)
	ecoute := fs.String("ecoute", env("NESTOR_IA_ECOUTE", ":9104"), "adresse d'écoute (HTTPS)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cert, empreinte, err := fauxnas.Certificat()
	if err != nil {
		return err
	}
	hs := &http.Server{Addr: *ecoute, Handler: fauxnas.Nouveau(), ReadHeaderTimeout: 5 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
	go func() {
		attendreArret()
		ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
		defer annuler()
		_ = hs.Shutdown(ctx)
	}()
	log.Info("faux NAS démarré", "ecoute", *ecoute, "empreinte", empreinte)
	if err := hs.ListenAndServeTLS("", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
