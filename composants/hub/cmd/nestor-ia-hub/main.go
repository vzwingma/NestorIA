// Commande nestor-ia-hub : le hub local NestorIA.
//
//	nestor-ia-hub serve            démarre le hub
//	nestor-ia-hub config verifier  vérifie la configuration et sort
//	nestor-ia-hub cle generer      crée la clé Ed25519 des jetons (serve la crée aussi si absente)
//	nestor-ia-hub jeton emettre    émet un jeton d'appareil (secours, ADR-0005 voie c)
//	nestor-ia-hub appareil inviter affiche le code d'appairage d'un téléphone (secours)
//	nestor-ia-hub id               génère un UUID v7 pour un nouvel objet de configuration
//	nestor-ia-hub chiffrement generer  produit une valeur pour NESTOR_IA_CHIFFREMENT_CLE
//	nestor-ia-hub freebox autoriser    autorise le hub sur la Freebox (à valider sur son écran)
//	nestor-ia-hub freebox appareils    liste les appareils Wi-Fi vus par le hub (diagnostic)
//	nestor-ia-hub tydom autoriser      enregistre l'accès à la box Tydom et liste ses équipements
//	nestor-ia-hub distant preparer     crée la clé de l'accès distant et la demande de certificat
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
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // fuseau de phases.yaml, sans dépendre de l'image (E03 AD-1)

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz"
	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/horloge"
	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/logs"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

// version est fixée à la construction (-ldflags "-X main.version=...").
var version = "dev"

const (
	fichierCle     = "cle-jetons.pem"
	fichierJournal = "journal.jsonl"
)

// enregistrerProtocoles rend les protocoles utilisables dans la
// configuration. deCONZ est transitoire (ADR-0006) : le retirer, c'est
// supprimer sa ligne ici, son bloc dans servir et internal/deconz (AD-10).
func enregistrerProtocoles() {
	config.EnregistrerProtocole(config.Protocole{Nom: z2m.Protocole, CleAdresse: z2m.CleAdresse, Valider: z2m.ValiderAdresse})
	config.EnregistrerProtocole(config.Protocole{Nom: deconz.Protocole, CleAdresse: deconz.CleAdresse, Valider: deconz.ValiderAdresse})
	config.EnregistrerProtocole(config.Protocole{Nom: tydom.Protocole, CleAdresse: tydom.CleAdresse, Valider: tydom.ValiderAdresse, Types: tydom.Types()})
}

func main() {
	enregistrerProtocoles()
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
	config, donnees, ecoute, broker, hubID, deconzURL string
	deconzDossier                                     string // dossier de deCONZ, pour la sauvegarde (AD-53)
	// HTTPS (E05 AD-53) : adresse du hub sur le Wi-Fi (vide : pas de HTTPS).
	httpsAdresse, httpsEcoute string
	freeboxURL, tydomHote     string
	delaiAccuse               time.Duration
	erreurDelai               error // NESTOR_IA_DELAI_ACCUSE illisible
	// position : lue au démarrage par « serveur », pour la Soirée.
	position phases.Position
	// Accès à la box Tydom, lus au démarrage par « serveur » (E02 AD-4).
	boxTydom       netip.AddrPort
	cleChiffrement secrets.Cle
	// nas : destination de la sauvegarde, nil si elle n'est pas réglée.
	nas *sauvegarde.NAS
	// invites de la maison (E07).
	invites *invites.Registre
}

// Délai d'accusé : borne exclue (E01-REQ-67), et marge laissée à l'arrêt pour
// journaliser et répondre (AD-11 ; stop_grace_period de la pile en dépend).
const (
	delaiAccuseMax = 15 * time.Second
	margeArret     = 3 * time.Second
	lectureMax     = 10 * time.Second // en-tête et corps d'une requête
)

func (o *options) verifierDelai() error {
	err := o.erreurDelai
	if err == nil && (o.delaiAccuse <= 0 || o.delaiAccuse >= delaiAccuseMax) {
		err = fmt.Errorf("%v hors bornes", o.delaiAccuse)
	}
	if err != nil {
		return fmt.Errorf("NESTOR_IA_DELAI_ACCUSE (--delai-accuse) : %w ; durée attendue, plus de 0 s et moins de %v, ex. 2s", err, delaiAccuseMax)
	}
	return nil
}

func drapeaux(nom string, sortie io.Writer) (*flag.FlagSet, *options) {
	fs := flag.NewFlagSet(nom, flag.ContinueOnError)
	fs.SetOutput(sortie)
	o := &options{}
	fs.StringVar(&o.config, "config", env("NESTOR_IA_CONFIG", "/etc/nestor-ia/config"), "dossier de configuration (pieces.yaml, equipements.yaml)")
	fs.StringVar(&o.donnees, "donnees", env("NESTOR_IA_DONNEES", "/var/lib/nestor-ia"), "dossier des données (clé, journal)")
	fs.StringVar(&o.ecoute, "ecoute", env("NESTOR_IA_ECOUTE", ":8080"), "adresse d'écoute de l'API locale")
	fs.StringVar(&o.httpsAdresse, "https-adresse", env("NESTOR_IA_HTTPS_ADRESSE", ""), "adresse du hub sur le Wi-Fi (192.168.x.x), inscrite dans le certificat HTTPS ; vide : pas de HTTPS")
	fs.StringVar(&o.httpsEcoute, "https-ecoute", env("NESTOR_IA_HTTPS_ECOUTE", ":8443"), "adresse d'écoute de l'API locale en HTTPS")
	fs.StringVar(&o.broker, "broker", env("NESTOR_IA_BROKER", "tcp://127.0.0.1:1883"), "broker MQTT local")
	fs.StringVar(&o.deconzDossier, "deconz-dossier", env("NESTOR_IA_DECONZ_DOSSIER", ""), "dossier de données de deCONZ, monté en lecture seule ; vide : ses appairages ne sont pas sauvegardés")
	fs.StringVar(&o.deconzURL, "deconz-url", env("NESTOR_IA_DECONZ_URL", ""), "API REST de deCONZ, obligatoire si un équipement deconz est déclaré (la clé vient de NESTOR_IA_DECONZ_CLE ; valeur du Pi dans deploy/pi/docker-compose.yml)")
	fs.StringVar(&o.hubID, "hub-id", env("NESTOR_IA_HUB_ID", "hub-maison"), "identifiant du hub (émetteur des jetons)")
	fs.StringVar(&o.freeboxURL, "freebox-url", env("NESTOR_IA_FREEBOX_URL", freebox.URLDefaut), "adresse de la Freebox (la clé vient de NESTOR_IA_CHIFFREMENT_CLE)")
	fs.StringVar(&o.tydomHote, "tydom-hote", env("NESTOR_IA_TYDOM_HOTE", ""), "adresse IP de la box Tydom dans la maison, en chiffres (l'accès s'enregistre avec « tydom autoriser »)")
	delai, err := time.ParseDuration(env("NESTOR_IA_DELAI_ACCUSE", "2s"))
	o.erreurDelai = err
	fs.DurationVar(&o.delaiAccuse, "delai-accuse", delai, "attente maximale de l'accusé d'une commande")
	return fs, o
}

// executer lance une sous-commande ; demander son aide n'est pas une erreur
// (E01-REQ-76).
func executer(args []string, sortie, erreurs io.Writer) error {
	err := lancer(args, sortie, erreurs)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func lancer(args []string, sortie, erreurs io.Writer) error {
	if len(args) == 0 {
		return errors.New("sous-commande attendue : serve, config verifier, cle generer, jeton emettre, appareil inviter, chiffrement generer, freebox autoriser, freebox appareils, tydom autoriser, distant preparer, sauvegarde tester, sauvegarde restaurer, id, version")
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
		fmt.Fprintf(sortie, "configuration valide : %d pièces, %d équipements, %d groupes\n", len(cfg.Pieces), len(cfg.Equipements), len(cfg.Groupes))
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
	case "appareil inviter":
		return inviterAppareil(args[2:], sortie, erreurs)
	case "chiffrement generer":
		fs := flag.NewFlagSet("chiffrement generer", flag.ContinueOnError)
		fs.SetOutput(erreurs)
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		cle, err := secrets.Generer()
		if err != nil {
			return err
		}
		fmt.Fprintln(sortie, cle)
		return nil
	case "tydom autoriser":
		return autoriserTydom(args[2:], sortie, erreurs)
	case "distant preparer":
		return preparerDistant(args[2:], sortie, erreurs)
	case "freebox autoriser":
		return autoriserFreebox(args[2:], sortie, erreurs)
	case "freebox appareils":
		return listerAppareils(args[2:], sortie, erreurs)
	case "sauvegarde tester":
		return testerSauvegarde(args[2:], sortie, erreurs)
	case "sauvegarde restaurer":
		return restaurerSauvegarde(args[2:], sortie, erreurs)
	}
	if args[0] == "version" || args[0] == "id" { // sans option, sauf -h
		fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
		fs.SetOutput(erreurs)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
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
	fs.StringVar(&d.Role, "role", jeton.RoleAdmin, "plafond du rôle : admin, utilisateur ou invite ; le profil de la personne peut le baisser")
	fs.StringVar(&d.Appareil, "appareil", "", "identifiant de l'appareil")
	fs.DurationVar(&d.Validite, "validite", jeton.Validite, "durée de validité")
	qrCode := fs.Bool("qr", false, "affiche le QR code d'accès de l'application, à la place du jeton")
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
	if *qrCode {
		return afficherQR(sortie, prefixeAcces+j)
	}
	fmt.Fprintln(sortie, j)
	return nil
}

func servir(o *options) error {
	if err := o.verifierDelai(); err != nil {
		return err
	}
	cfg, err := config.Charger(o.config)
	if err != nil {
		return err
	}
	// Lignes à l'heure de la maison (AD-44) ; les messages des bibliothèques
	// suivent le même chemin.
	log := logs.Nouveau(os.Stderr, cfg.Calendrier.Fuseau)
	slog.SetDefault(log)
	noms := nomsDe(cfg)
	// Avant tout démarrage : une valeur présente mais illisible est refusée.
	fbx, err := configurerFreebox(o)
	if err != nil {
		return err
	}
	o.cleChiffrement = fbx.cle
	if o.boxTydom, err = lireHoteTydom(o.tydomHote); err != nil {
		return err
	}
	o.nas, err = configurerSauvegarde(log)
	if err != nil {
		return err
	}
	if o.nas != nil && fbx.cle == nil {
		log.Warn("NESTOR_IA_CHIFFREMENT_CLE absente : aucune sauvegarde")
	}
	dist, err := configurerDistant(logs.Pour(log, logs.Distant))
	if err != nil {
		return err
	}
	compte, err := configurerNotifications()
	if err != nil {
		return err
	}
	mesures, err := configurerHistorique()
	if err != nil {
		return err
	}
	linkyAcces, err := configurerLinky()
	if err != nil {
		return err
	}
	o.position, err = lirePosition(log)
	if err != nil {
		return err
	}
	cle, err := chargerOuCreerCle(filepath.Join(o.donnees, fichierCle), log)
	if err != nil {
		return err
	}
	jetons := &jeton.Emetteur{HubID: o.hubID, Cle: cle}
	o.invites = invites.Ouvrir(invites.Options{
		Chemin: filepath.Join(o.donnees, invites.Fichier), Jetons: jetons, Synchronisee: horloge.Synchronisee, Log: log,
	})
	jl, err := journal.Ouvrir(filepath.Join(o.donnees, fichierJournal), 1000)
	if err != nil {
		return err
	}
	defer jl.Fermer()
	depot := etats.Ouvrir(filepath.Join(o.donnees, fichierEtats), log)
	pilote, fermer, err := demarrerPasserelles(o, cfg.Equipements, etatsConserves(depot, cfg.Equipements), log)
	if err != nil {
		return err
	}
	defer fermer()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	fbx.telephones = ouvrirAppareils(ctx, o, jetons, fbx, log)
	maison, superviseur, calendrier, releveur, quotidienne, registre, arreter := demarrerSurveillance(ctx, o, cfg, fbx, depot, pilote, log)
	defer arreter()
	// Avant la fermeture de la session de la Freebox : les relevés se terminent.
	defer fbx.telephones.Fermer()

	srv := &api.Serveur{
		Pieces: cfg.Pieces, Equipements: cfg.Equipements, Groupes: cfg.Groupes, Config: cfg, Pilote: pilote,
		Jetons: jetons, Invites: o.invites, Appareils: fbx.telephones, Journal: jl, Log: log, Version: version,
		LogCommandes: logs.Pour(log, logs.Commande), Noms: noms,
		TechniqueADistance: techniqueADistance(log),
		Maison:             maison, Phases: calendrier, Alertes: registre, Supervision: superviseur, Machine: releveur, Sauvegarde: quotidienne,
	}
	passe := mesures.demarrer(o, cfg, pilote, releveur, registre, log)
	defer passe.Arreter()
	srv.Historique = passe
	// Arrêté avant l'historique, dont il partage la connexion.
	conso := demarrerLinky(o, linkyAcces, mesures.mongo, cfg, registre, log)
	defer conso.Arreter()
	srv.Energie = conso
	envois, arreterNotifications := demarrerNotifications(o, compte, registre, cfg, videDe(maison), log)
	defer arreterNotifications()
	srv.Notifications = envois
	moteur, arreterScenarios := demarrerScenarios(ctx, cfg, maison, calendrier, depot, logs.Pour(log, logs.Scenario),
		&commandes.Service{Pilote: pilote, Journal: jl, Log: logs.Pour(log, logs.Commande), Noms: noms})
	// Avant la fermeture des passerelles : la commande en cours se termine.
	defer arreterScenarios()
	srv.Scenarios = moteur
	if a := adaptateurZ2M(pilote); a != nil {
		a.SurAppui(moteur.Appui)
	}
	// Fermée après la dernière commande et avant les passerelles (AD-4).
	if l := dist.demarrer(o, cfg, pilote, jl, registre, srv, log); l != nil {
		defer l.Arreter()
	} else {
		// Accès coupé : une alerte conservée ne resterait pas ouverte.
		registre.Resoudre(alertes.AccesDistantCoupe, &alertes.Cible{Genre: alertes.GenreMesure, ID: distant.CleMesure})
	}
	hs := &http.Server{
		Addr: o.ecoute, Handler: srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: lectureMax,
		// Les erreurs du serveur, paniques comprises, sont des ERROR.
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError),
		// Laisse répondre après une lecture lente et le plus long délai d'accusé.
		WriteTimeout: lectureMax + delaiAccuseMax + margeArret,
	}
	l, err := net.Listen("tcp", o.ecoute)
	if err != nil {
		return err
	}
	ecoutes := []ecoute{{hs, l}}
	if securise, ls := ecouterHTTPS(ctx, o, hs, log); securise != nil {
		ecoutes = append(ecoutes, ecoute{securise, ls})
	}
	log.Info("hub démarré : " + strings.Join([]string{
		modele.Compter(len(cfg.Pieces), "pièce"), modele.Compter(len(cfg.Equipements), "équipement"),
		modele.Compter(len(cfg.Groupes), "groupe"), "version " + version, "écoute " + o.ecoute, "clé " + cle.KID,
	}, ", "))
	return servirJusquALArret(ctx, delaiArret(o, cfg.Equipements), log, ecoutes...)
}

// delaiArret : le plus long délai d'accusé des passerelles, plus la marge
// (E02 AD-5).
func delaiArret(o *options, equipements []modele.Equipement) time.Duration {
	d := o.delaiAccuse
	if slices.ContainsFunc(equipements, func(e modele.Equipement) bool { return e.Protocole == tydom.Protocole }) {
		d = max(d, tydom.DelaiAccuse)
	}
	return d + margeArret
}

// ecoute : un serveur de l'API et son port ouvert.
type ecoute struct {
	hs *http.Server
	l  net.Listener
}

// servirJusquALArret rend la main quand les requêtes en cours sont terminées :
// les passerelles et le journal ne se ferment qu'ensuite (E01-REQ-57, AD-11).
func servirJusquALArret(ctx context.Context, attente time.Duration, log *slog.Logger, ecoutes ...ecoute) error {
	fini := make(chan error, len(ecoutes))
	for _, e := range ecoutes {
		go func() {
			if e.hs.TLSConfig != nil {
				fini <- e.hs.ServeTLS(e.l, "", "")
				return
			}
			fini <- e.hs.Serve(e.l)
		}()
	}
	// Un serveur qui tombe arrête l'autre proprement : ses commandes en cours
	// se terminent avant la fermeture des passerelles.
	var echec error
	select {
	case echec = <-fini:
	case <-ctx.Done():
		log.Info("arrêt demandé : fin des requêtes en cours")
	}
	// ctx est peut-être déjà annulé : le délai de grâce ne doit pas en hériter.
	c, annuler := context.WithTimeout(context.WithoutCancel(ctx), attente)
	defer annuler()
	var arrets sync.WaitGroup
	for _, e := range ecoutes {
		arrets.Go(func() {
			if err := e.hs.Shutdown(c); err != nil {
				log.Warn("requêtes encore ouvertes à l'arrêt", "erreur", err)
				_ = e.hs.Close()
			}
		})
	}
	arrets.Wait()
	return echec
}

func connecterZ2M(o *options, client string, equipements []modele.Equipement, initial map[string]modele.Instantane, log *slog.Logger) (*z2m.Adaptateur, error) {
	return z2m.Nouveau(z2m.Options{
		Broker: o.broker, ClientID: client, DelaiAccuse: o.delaiAccuse,
		Utilisateur: os.Getenv("NESTOR_IA_MQTT_UTILISATEUR"), MotDePasse: os.Getenv("NESTOR_IA_MQTT_MOT_DE_PASSE"),
		Initial: initial,
	}, equipements, log)
}

// adaptateurZ2M de la configuration ; nil si aucun équipement n'en dépend.
func adaptateurZ2M(pilote *pilotage.Multi) *z2m.Adaptateur {
	a, _ := pilote.Passerelles()[z2m.Protocole].(*z2m.Adaptateur)
	return a
}

// demarrerPasserelles démarre un adaptateur par protocole utilisé dans la
// configuration (AD-1) et l'aiguilleur qui les réunit.
func demarrerPasserelles(o *options, equipements []modele.Equipement, initial map[string]modele.Instantane, log *slog.Logger) (*pilotage.Multi, func(), error) {
	parProtocole := map[string][]modele.Equipement{}
	for _, e := range equipements {
		parProtocole[e.Protocole] = append(parProtocole[e.Protocole], e)
	}
	passerelles := map[string]pilotage.Passerelle{}
	var fermetures []func()
	fermer := func() {
		for i := len(fermetures) - 1; i >= 0; i-- {
			fermetures[i]()
		}
	}
	if eqs := parProtocole[z2m.Protocole]; len(eqs) > 0 {
		a, err := connecterZ2M(o, "nestor-ia-hub-"+o.hubID, eqs, initial, logs.Pour(log, logs.Zigbee))
		if err != nil {
			return nil, nil, err
		}
		passerelles[z2m.Protocole], fermetures = a, append(fermetures, a.Fermer)
	}
	if eqs := parProtocole[deconz.Protocole]; len(eqs) > 0 {
		a, err := deconz.Nouveau(deconz.Options{URL: o.deconzURL, Cle: os.Getenv("NESTOR_IA_DECONZ_CLE"), DelaiAccuse: o.delaiAccuse, Initial: initial}, eqs, logs.Pour(log, logs.Zigbee))
		if err != nil {
			fermer()
			return nil, nil, err
		}
		passerelles[deconz.Protocole], fermetures = a, append(fermetures, a.Fermer)
	}
	if eqs := parProtocole[tydom.Protocole]; len(eqs) > 0 {
		a := tydom.Nouveau(tydom.Options{
			Hote: o.boxTydom, Cle: o.cleChiffrement, CheminAcces: filepath.Join(o.donnees, tydom.FichierAcces),
			Relais: tydom.RelaisInstalle(), Initial: initial,
		}, eqs, logs.Pour(log, logs.Tydom))
		passerelles[tydom.Protocole], fermetures = a, append(fermetures, a.Fermer)
	}
	m, err := pilotage.Nouveau(equipements, passerelles)
	if err != nil {
		fermer()
		return nil, nil, err
	}
	return m, fermer, nil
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
