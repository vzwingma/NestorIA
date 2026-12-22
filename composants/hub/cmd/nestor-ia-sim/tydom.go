//go:debug rsa1024min=0

// Réglage propre au simulateur, jamais publié : la fausse box présente une clé
// de 512 bits, comme la vraie (E02 AD-2).

package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom/faux"
)

// fausseTydom sert la box simulée des tests, et son canal de contrôle.
func fausseTydom(args []string, log *slog.Logger) error {
	fs := flag.NewFlagSet("nestor-ia-sim tydom", flag.ContinueOnError)
	ecoute := fs.String("ecoute", env("NESTOR_IA_ECOUTE", ":9443"), "adresse d'écoute de la box (TLS)")
	controle := fs.String("controle", ":9105", "adresse d'écoute du canal de contrôle (HTTP)")
	duree := fs.Duration("duree", time.Second, "durée d'une course de volet")
	if err := fs.Parse(args); err != nil {
		return err
	}
	box, err := faux.Nouvelle(*duree)
	if err != nil {
		return err
	}
	serveurs := []*http.Server{
		{Addr: *ecoute, Handler: box, TLSConfig: box.TLS(), ReadHeaderTimeout: 5 * time.Second},
		{Addr: *controle, Handler: box.Controle(), ReadHeaderTimeout: 5 * time.Second},
	}
	fini := make(chan error, 2)
	go func() { fini <- serveurs[0].ListenAndServeTLS("", "") }()
	go func() { fini <- serveurs[1].ListenAndServe() }()
	go func() {
		attendreArret()
		fini <- nil
	}()
	log.Info("fausse box Tydom démarrée", "ecoute", *ecoute, "controle", *controle, "empreinte", box.Empreinte())
	err = <-fini
	ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
	defer annuler()
	for _, s := range serveurs {
		_ = s.Shutdown(ctx)
	}
	return err
}
