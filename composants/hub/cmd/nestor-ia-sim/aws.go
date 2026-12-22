package main

// Faux AWS IoT Core de la pile de tests (E05).

import (
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
	fauxaws "github.com/vzwingma/NestorIA/composants/hub/internal/distant/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// preparerFauxAWS écrit une autorité de test, la clé chiffrée du hub et son
// certificat, neufs à chaque lancement : aucune clé n'est versionnée. Ces
// fichiers ne servent qu'à la pile de tests, d'où leurs droits de lecture.
func preparerFauxAWS(args []string) error {
	fs := flag.NewFlagSet("nestor-ia-sim aws preparer", flag.ContinueOnError)
	sortie := fs.String("sortie", "", "dossier à remplir")
	hubID := fs.String("hub-id", env("NESTOR_IA_HUB_ID", "hub-e2e"), "identifiant du hub")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *sortie == "" {
		return errors.New("--sortie attendu")
	}
	chiffrement, err := secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE"))
	if err != nil || chiffrement == nil {
		return errors.New("NESTOR_IA_CHIFFREMENT_CLE attendue (celle du hub de test)")
	}
	if err := os.MkdirAll(*sortie, 0o755); err != nil {
		return err
	}
	autorite, err := fauxaws.NouvelleAutorite()
	if err != nil {
		return err
	}
	cleAutorite, err := autorite.Cle()
	if err != nil {
		return err
	}
	demande, err := distant.Preparer(chiffrement, filepath.Join(*sortie, distant.FichierCle), *hubID)
	if err != nil {
		return err
	}
	certificat, err := autorite.Signer(demande)
	if err != nil {
		return err
	}
	for nom, contenu := range map[string][]byte{
		"autorite.pem":     autorite.PEM,
		"autorite.cle":     cleAutorite,
		"autorite.b64":     []byte(base64.StdEncoding.EncodeToString(autorite.PEM)),
		"certificat.b64":   []byte(base64.StdEncoding.EncodeToString(certificat)),
		distant.FichierCle: nil,
	} {
		chemin := filepath.Join(*sortie, nom)
		if contenu != nil {
			// Lisibles par les conteneurs de test, qui tournent sous un autre
			// utilisateur ; clés jetables.
			if err := os.WriteFile(chemin, contenu, 0o644); err != nil { // NOSONAR
				return err
			}
		} else if err := os.Chmod(chemin, 0o644); err != nil { // NOSONAR
			return err
		}
	}
	return nil
}

// fauxAWS sert le faux IoT Core (MQTT en TLS) et son canal de contrôle.
func fauxAWS(args []string, log *slog.Logger) error {
	if len(args) > 0 && args[0] == "preparer" {
		return preparerFauxAWS(args[1:])
	}
	fs := flag.NewFlagSet("nestor-ia-sim aws", flag.ContinueOnError)
	dossier := fs.String("dossier", "/aws", "dossier rempli par « aws preparer »")
	ecoute := fs.String("ecoute", ":8883", "adresse MQTT en TLS")
	controle := fs.String("controle", ":9104", "adresse du canal de contrôle")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cert, err := os.ReadFile(filepath.Join(*dossier, "autorite.pem"))
	if err != nil {
		return err
	}
	cle, err := os.ReadFile(filepath.Join(*dossier, "autorite.cle"))
	if err != nil {
		return err
	}
	autorite, err := fauxaws.ChargerAutorite(cert, cle)
	if err != nil {
		return fmt.Errorf("autorité de test : %w", err)
	}
	serveur, err := autorite.Serveur("aws", "localhost")
	if err != nil {
		return err
	}
	aws, err := fauxaws.Demarrer(*ecoute, autorite, serveur)
	if err != nil {
		return err
	}
	defer aws.Fermer()
	hs := &http.Server{Addr: *controle, Handler: aws, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		attendreArret()
		ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
		defer annuler()
		_ = hs.Shutdown(ctx)
	}()
	log.Info("faux AWS démarré", "mqtt", *ecoute, "controle", *controle)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
