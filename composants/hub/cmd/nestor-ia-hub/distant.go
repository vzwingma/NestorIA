package main

// Accès distant par AWS IoT Core (E05, AD-7, AD-8).

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

type reglagesDistant struct {
	liaison *distant.Reglages // nil : accès distant inactif
	cle     secrets.Cle
}

// configurerDistant lit les variables NESTOR_IA_DISTANT_* : sans adresse,
// l'accès distant est inactif ; une valeur illisible est refusée.
func configurerDistant(log *slog.Logger) (reglagesDistant, error) {
	var r reglagesDistant
	var err error
	r.liaison, err = distant.LireReglages(os.Getenv("NESTOR_IA_DISTANT_URL"),
		os.Getenv("NESTOR_IA_DISTANT_CERTIFICAT"), os.Getenv("NESTOR_IA_DISTANT_AUTORITE"))
	if err != nil || r.liaison == nil {
		return r, err
	}
	if r.cle, err = secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE")); err != nil {
		return r, fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	if r.cle == nil {
		log.Warn("NESTOR_IA_CHIFFREMENT_CLE absente : l'accès distant ne peut pas s'ouvrir")
	}
	return r, nil
}

// demarrer ouvre la liaison si elle est réglée ; arreter la ferme après
// la dernière commande reçue.
func (r reglagesDistant) demarrer(o *options, cfg *config.Config, pilote *pilotage.Multi,
	jl *journal.Journal, registre *alertes.Registre, srv *api.Serveur, log *slog.Logger) *distant.Liaison {
	if r.liaison == nil {
		return nil
	}
	l := distant.Nouvelle(distant.Options{
		Reglages: *r.liaison, Cle: r.cle, CheminCle: filepath.Join(o.donnees, distant.FichierCle),
		HubID: o.hubID, Equipements: cfg.Equipements, Alertes: registre, Log: logs.Pour(log, logs.Distant),
		Commandes: &commandes.Service{Pilote: pilote, Journal: jl, Log: logs.Pour(log, logs.Commande), Noms: nomsDe(cfg)},
		Role:      srv.RoleApplique,
		Personne:  srv.Personne,
		TicketAttendu: func() bool {
			return srv.Appareils != nil && srv.Appareils.TicketAttendu()
		},
		Servir: func(ctx context.Context, q distant.Requete, recu time.Time) (int, []byte) {
			return srv.ServirDistante(ctx, api.Distante{
				Methode: q.Methode, Chemin: q.Chemin, Corps: q.Corps,
				Sujet: q.Auteur.Sujet, Role: q.Auteur.Role, CommandeID: q.CommandeID, Recu: recu, Pass: q.Pass,
				Assistant: q.Assistant, Droits: q.Droits,
			})
		},
	})
	// Avant la première requête distante, qui peut lire cette mesure.
	srv.Distant = l
	l.Demarrer()
	return l
}

// preparerDistant crée la clé de la liaison et affiche la demande de
// certificat à faire signer par AWS.
func preparerDistant(args []string, sortie, erreurs io.Writer) error {
	var o options
	fs := flag.NewFlagSet("distant preparer", flag.ContinueOnError)
	fs.SetOutput(erreurs)
	fs.StringVar(&o.donnees, "donnees", env("NESTOR_IA_DONNEES", "/var/lib/nestor-ia"), "dossier des données")
	fs.StringVar(&o.hubID, "hub-id", env("NESTOR_IA_HUB_ID", "hub-maison"), "identifiant du hub")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cle, err := secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE"))
	if err != nil {
		return fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	if cle == nil {
		return errors.New("NESTOR_IA_CHIFFREMENT_CLE absente : produisez-la avec « nestor-ia-hub chiffrement generer » et ajoutez-la à la pile")
	}
	demande, err := distant.Preparer(cle, filepath.Join(o.donnees, distant.FichierCle), o.hubID)
	if err != nil {
		return err
	}
	_, err = sortie.Write(demande)
	return err
}

// techniqueADistance lit NESTOR_IA_DISTANT_TECHNIQUE (E06 AD-29) : « oui » seul
// ouvre les vues techniques à distance.
func techniqueADistance(log *slog.Logger) bool {
	v := os.Getenv("NESTOR_IA_DISTANT_TECHNIQUE")
	if v != "" && v != "oui" && v != "non" {
		log.Warn("NESTOR_IA_DISTANT_TECHNIQUE illisible : vues techniques fermées à distance", "valeur", v)
	}
	return v == "oui"
}
