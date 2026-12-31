package main

// Freebox, présence, alertes et conservation des états (story 3, AD-23 à AD-31).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/horloge"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/machine"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/ouvertures"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/supervision"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

const fichierEtats = "etats.json"

// periodeEtats : les états des équipements sont écrits au plus une fois par
// minute, pour ménager la carte du Pi (AD-27).
const periodeEtats = time.Minute

type reglagesFreebox struct {
	client  *freebox.Client
	cle     secrets.Cle
	periode time.Duration
	// telephones appairés, comptés dans la présence (E05 AD-80).
	telephones *appareils.Registre
	// liste : adresses de NESTOR_IA_TELEPHONES, en secours le temps que les
	// téléphones appairés soient reconnus. Présente, elle compte seule.
	liste []string
}

// periodeFreeboxMin : NESTOR_IA_FREEBOX_PERIODE ne sert qu'à accélérer les
// tests de bout en bout ; le Pi garde presence.Periode (AD-24).
const periodeFreeboxMin = time.Second

// configurerFreebox lit les variables de la story 3 : absentes, elles
// n'empêchent pas de démarrer ; illisibles, elles sont refusées en les nommant.
func configurerFreebox(o *options) (reglagesFreebox, error) {
	var r reglagesFreebox
	var err error
	if r.client, err = freebox.Nouveau(o.freeboxURL); err != nil {
		return r, fmt.Errorf("NESTOR_IA_FREEBOX_URL (--freebox-url) : %w", err)
	}
	if r.cle, err = secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE")); err != nil {
		return r, fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	if r.periode, err = lirePeriodeFreebox(env("NESTOR_IA_FREEBOX_PERIODE", presence.Periode.String())); err != nil {
		return r, err
	}
	r.liste, err = lireTelephones(os.Getenv("NESTOR_IA_TELEPHONES"))
	return r, err
}

// lireTelephones normalise la liste d'adresses ; l'erreur ne cite pas la
// valeur (AD-25).
func lireTelephones(s string) ([]string, error) {
	var out []string
	for i, t := range strings.Split(s, ",") {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		mac, err := net.ParseMAC(t)
		if err != nil || len(mac) != 6 {
			return nil, fmt.Errorf("NESTOR_IA_TELEPHONES : adresse n°%d invalide (forme aa:bb:cc:dd:ee:ff, séparées par des virgules)", i+1)
		}
		if a := mac.String(); !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out, nil
}

// adresseNormalisee d'une station Wi-Fi ; vide si elle est illisible.
func adresseNormalisee(s string) string {
	mac, err := net.ParseMAC(s)
	if err != nil {
		return ""
	}
	return mac.String()
}

// comptage des téléphones de la présence : la liste de secours si elle est
// déclarée, sinon les téléphones appairés.
func (r reglagesFreebox) comptage(profils modele.Profils) (func() presence.Comptes, func(string) string) {
	if len(r.liste) > 0 {
		return func() presence.Comptes { return presence.Comptes{Empreintes: r.liste, Complet: true} }, adresseNormalisee
	}
	return telephonesComptes(r.telephones, profils), r.telephones.Empreinte
}

func lirePeriodeFreebox(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err == nil && (d < periodeFreeboxMin || d > presence.Periode) {
		err = fmt.Errorf("%v hors bornes", d)
	}
	if err != nil {
		return 0, fmt.Errorf("NESTOR_IA_FREEBOX_PERIODE : %w ; durée attendue, de %v à %v", err, periodeFreeboxMin, presence.Periode)
	}
	return d, nil
}

// acces lit la Freebox avec le jeton chiffré du volume.
func (r reglagesFreebox) acces(donnees string) *freebox.Acces {
	return &freebox.Acces{Client: r.client, Cle: r.cle, Chemin: filepath.Join(donnees, freebox.FichierJeton)}
}

// adultes : les sujets des profils autres que la tablette (E05 AD-82).
func adultes(profils modele.Profils) []string {
	var out []string
	for _, p := range profils {
		if p.Sujet != appareils.SujetTablette {
			out = append(out, p.Sujet)
		}
	}
	return out
}

// telephonesComptes relie la présence au registre des téléphones (AD-80).
func telephonesComptes(registre *appareils.Registre, profils modele.Profils) func() presence.Comptes {
	personnes := adultes(profils)
	return func() presence.Comptes {
		empreintes, complet := registre.Telephones(personnes)
		return presence.Comptes{Empreintes: empreintes, Complet: complet}
	}
}

// etatsConserves renvoie les derniers états connus, limités aux capacités
// encore déclarées.
func etatsConserves(depot *etats.Depot, equipements []modele.Equipement) map[string]modele.Instantane {
	out := map[string]modele.Instantane{}
	depot.Lire(func(c *etats.Contenu) {
		for _, e := range equipements {
			conserve, ok := c.Equipements[e.ID]
			if !ok {
				continue
			}
			etat := modele.Etat{}
			for capa, v := range conserve.Etat {
				if slices.Contains(e.Capacites, capa) {
					etat[capa] = v
				}
			}
			out[e.ID] = modele.Instantane{Etat: etat, MisAJour: conserve.MisAJour, PositionMemorisee: conserve.PositionMemorisee}
		}
	})
	return out
}

// enregistrerEtats écrit les états des équipements s'ils ont changé.
func enregistrerEtats(depot *etats.Depot, equipements []modele.Equipement, pilote *pilotage.Multi) {
	nouveaux := map[string]etats.Equipement{}
	change := false
	depot.Lire(func(c *etats.Contenu) {
		for _, e := range equipements {
			i := pilote.Etat(e.ID)
			ancien, connu := c.Equipements[e.ID]
			if len(i.Etat) == 0 {
				continue
			}
			if !connu || !i.MisAJour.Equal(ancien.MisAJour) || !reflect.DeepEqual(i.Etat, ancien.Etat) ||
				!reflect.DeepEqual(i.PositionMemorisee, ancien.PositionMemorisee) {
				nouveaux[e.ID], change = etats.Equipement{Etat: i.Etat, MisAJour: i.MisAJour, PositionMemorisee: i.PositionMemorisee}, true
			}
		}
	})
	if !change {
		return
	}
	depot.Modifier(func(c *etats.Contenu) {
		for id, e := range nouveaux {
			c.Equipements[id] = e
		}
	})
}

// lirePosition : position privée, lue dans l'environnement seul (E03 AD-4) ;
// ni les logs ni l'erreur ne la citent.
func lirePosition(log *slog.Logger) (phases.Position, error) {
	s := os.Getenv("NESTOR_IA_POS_LONG_LAT")
	if s == "" {
		logs.Pour(log, logs.Phase).Warn("NESTOR_IA_POS_LONG_LAT absente : centre de la France, l'heure de la Soirée peut se décaler d'une demi-heure environ")
		return phases.PositionDefaut, nil
	}
	p, err := phases.LirePosition(s)
	if err != nil {
		return p, fmt.Errorf("NESTOR_IA_POS_LONG_LAT : %w", err)
	}
	return p, nil
}

// videDe dit si la maison est vide : présence Absents, jamais « inconnue »
// (E03 AD-47).
func videDe(maison *presence.Moniteur) func() bool {
	lire := presenceDe(maison)
	return func() bool { return lire() == presence.Absents }
}

// demarrerSurveillance lance la Freebox, la présence, l'horloge, les phases et
// l'enregistrement des états ; arreter les attend et écrit les derniers états.
func demarrerSurveillance(ctx context.Context, o *options, cfg *config.Config, fbx reglagesFreebox, depot *etats.Depot, pilote *pilotage.Multi, log *slog.Logger) (*presence.Moniteur, *supervision.Superviseur, *phases.Moteur, *machine.Releveur, *sauvegarde.Sauvegarde, *alertes.Registre, func()) {
	var conservees []alertes.Alerte
	depot.Lire(func(c *etats.Contenu) { conservees = slices.Clone(c.Alertes) })
	registre := alertes.Nouveau(conservees)
	registre.Journaliser(logs.Pour(log, logs.Alerte), nomsDe(cfg).De)
	registre.RappelerOuvertes()
	registre.AChaqueChangement(func() {
		depot.Modifier(func(c *etats.Contenu) { c.Alertes = registre.Conserver() })
	})
	comptes, empreinte := fbx.comptage(cfg.Profils)
	if len(fbx.liste) > 0 {
		logs.Pour(log, logs.Presence).Warn("NESTOR_IA_TELEPHONES déclarée : elle remplace les téléphones appairés dans la présence")
	}
	if !comptes().Complet {
		logs.Pour(log, logs.Presence).Info("chaque adulte n'a pas de téléphone reconnu : sans personne détectée, la présence reste inconnue")
	}
	if fbx.cle == nil {
		logs.Pour(log, logs.Freebox).Warn("NESTOR_IA_CHIFFREMENT_CLE absente : la Freebox ne peut pas être lue")
	}
	maison := presence.Nouveau(presence.Options{
		Source:     fbx.acces(o.donnees),
		Telephones: comptes, Empreinte: empreinte,
		Mesures: cfg.Mesures, Alertes: registre, Depot: depot,
		Log: logs.Pour(log, logs.Freebox), LogPresence: logs.Pour(log, logs.Presence),
		Periode: fbx.periode, Invite: o.invites.UnPresent,
	})
	passerelles := map[string]supervision.Passerelle{}
	for protocole, p := range pilote.Passerelles() {
		if s, ok := p.(supervision.Passerelle); ok {
			passerelles[protocole] = s
		}
	}
	optsSauvegarde := optionsSauvegarde(o, cfg, fbx.cle, o.nas, registre, depot, log)
	if zigbee := adaptateurZ2M(pilote); zigbee != nil {
		optsSauvegarde.Zigbee = zigbee.Archive
		passerelles[z2m.CleBroker] = zigbee.Broker()
	}
	superviseur := supervision.Nouveau(supervision.Options{
		Pieces: cfg.Pieces, Equipements: cfg.Equipements, Seuils: cfg.Supervision.Zigbee,
		Coordinateur: cfg.Supervision.Coordinateur,
		Passerelles:  passerelles, Pilote: pilote, Alertes: registre, Depot: depot, Log: logs.Pour(log, logs.Zigbee),
		Logs: map[string]*slog.Logger{tydom.Protocole: logs.Pour(log, logs.Tydom)},
	})
	releveur := machine.Nouveau(machine.Options{
		Donnees: o.donnees, Seuils: cfg.Supervision.RaspberryPi, Alertes: registre, Log: logs.Pour(log, logs.Pi),
	})
	quotidienne := sauvegarde.Creer(optsSauvegarde)
	calendrier := phases.Nouveau(phases.Options{
		Calendrier: cfg.Calendrier, Position: o.position, Depot: depot, Log: logs.Pour(log, logs.Phase),
		Synchronisee: horloge.Synchronisee,
	})
	calendrier.Actualiser() // la phase en cours dès la première requête
	ctx, annuler := context.WithCancel(ctx)
	var wg sync.WaitGroup
	lancer := func(f func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f()
		}()
	}
	// Les alertes conservées d'une ouverture plus déclarée se résolvent ici (E03 AD-44).
	depart := time.Now()
	oublis := ouvertures.Nouvelle(ouvertures.Options{
		Ouvertures: cfg.Supervision.Ouvertures, Noms: nomsDe(cfg), Alertes: registre,
		Etat: pilote.Etat, Horloge: time.Now, Synchronisee: horloge.Synchronisee,
		Ecoule: func() time.Duration { return time.Since(depart) }, Vide: videDe(maison),
	})
	lancer(func() { oublis.Surveiller(ctx) })
	lancer(func() { maison.Surveiller(ctx) })
	lancer(func() { calendrier.Surveiller(ctx) })
	lancer(func() { superviseur.Surveiller(ctx) })
	lancer(func() { releveur.Surveiller(ctx) })
	lancer(func() { quotidienne.Surveiller(ctx) })
	lancer(func() {
		horloge.Surveiller(ctx, registre, horloge.Synchronisee, horloge.Attente, horloge.Periode, log)
	})
	lancer(func() {
		t := time.NewTicker(periodeEtats)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				enregistrerEtats(depot, cfg.Equipements, pilote)
			}
		}
	})
	return maison, superviseur, calendrier, releveur, quotidienne, registre, func() {
		annuler()
		wg.Wait()
		enregistrerEtats(depot, cfg.Equipements, pilote)
		c, fin := context.WithTimeout(context.Background(), 2*time.Second)
		defer fin()
		fbx.client.Fermer(c)
	}
}

// preparerFreebox lit les options communes aux commandes « freebox ».
func preparerFreebox(nom string, args []string, erreurs io.Writer) (*options, reglagesFreebox, error) {
	fs, o := drapeaux(nom, erreurs)
	if err := fs.Parse(args); err != nil {
		return nil, reglagesFreebox{}, err
	}
	r, err := configurerFreebox(o)
	if err == nil && r.cle == nil {
		err = errors.New("NESTOR_IA_CHIFFREMENT_CLE absente : produisez-la avec « nestor-ia-hub chiffrement generer » et ajoutez-la à la pile")
	}
	return o, r, err
}

// attenteAutorisation entre deux lectures de l'état de la demande.
var attenteAutorisation = 2 * time.Second

func autoriserFreebox(args []string, sortie, erreurs io.Writer) error {
	o, r, err := preparerFreebox("freebox autoriser", args, erreurs)
	if err != nil {
		return err
	}
	ctx, fin := context.WithTimeout(context.Background(), 3*time.Minute)
	defer fin()
	jeton, suivi, err := r.client.DemanderAutorisation(ctx, version, o.hubID)
	if err != nil {
		return err
	}
	fmt.Fprintln(sortie, "Validez la demande « NestorIA » sur l'écran de la Freebox…")
	for {
		statut, err := r.client.StatutAutorisation(ctx, suivi)
		if err != nil {
			return err
		}
		switch statut {
		case "granted":
			if err := r.cle.Ecrire(filepath.Join(o.donnees, freebox.FichierJeton), []byte(jeton)); err != nil {
				return err
			}
			fmt.Fprintln(sortie, "Autorisé. Dans Freebox OS, retirez ensuite toutes les permissions de l'application NestorIA.")
			return nil
		case "pending":
		default:
			return fmt.Errorf("autorisation refusée ou expirée (%s)", statut)
		}
		select {
		case <-ctx.Done():
			return errors.New("autorisation non validée à temps")
		case <-time.After(attenteAutorisation):
		}
	}
}

func listerAppareils(args []string, sortie, erreurs io.Writer) error {
	o, r, err := preparerFreebox("freebox appareils", args, erreurs)
	if err != nil {
		return err
	}
	acces := r.acces(o.donnees)
	ctx, fin := context.WithTimeout(context.Background(), 30*time.Second)
	defer fin()
	releve, err := acces.Lire(ctx)
	if err != nil {
		return err
	}
	defer r.client.Fermer(ctx)
	for _, s := range releve.Stations {
		fmt.Fprintf(sortie, "%s\t%s\n", strings.ToLower(s.MAC), s.Nom)
	}
	return nil
}
