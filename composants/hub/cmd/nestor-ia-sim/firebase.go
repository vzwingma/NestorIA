package main

// Faux Firebase des tests de bout en bout (E06 AD-41).

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications/faux"
)

// fauxFirebase : « firebase cle » écrit une clé de compte de service de test ;
// sinon le faux écoute.
func fauxFirebase(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("firebase", flag.ContinueOnError)
	ecoute := fs.String("ecoute", ":9106", "adresse d'écoute")
	jetonURL := fs.String("jeton-url", "http://firebase:9106/jeton", "adresse du jeton, écrite dans la clé")
	cle := len(args) > 0 && args[0] == "cle"
	if cle {
		args = args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if cle {
		s, err := faux.Cle(*jetonURL)
		if err == nil {
			_, err = fmt.Fprintln(os.Stdout, s)
		}
		return err
	}
	srv := &http.Server{Addr: *ecoute, Handler: &faux.Faux{}, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("faux Firebase arrêté", "erreur", err)
			os.Exit(1)
		}
	}()
	attendreArret()
	return srv.Close()
}
