// Package integration teste chaque route de l'API locale contre un hub démarré
// avec le simulateur et un broker MQTT (E01-REQ-47), plus les passerelles
// transitoires inscrites dans passerelles, sur la configuration simulée
// tests/config/ (AD-7), et vérifie chaque réponse contre le document OpenAPI
// (E01-REQ-45).
//
// Deux modes :
//   - interne (par défaut) : broker MQTT, simulateur, faux des passerelles
//     transitoires et hub démarrés dans le processus de test ;
//   - externe : NESTOR_IA_URL désigne un hub déjà démarré (binaire), avec
//     NESTOR_IA_BROKER, NESTOR_IA_DONNEES (dossier de la clé) et
//     NESTOR_IA_HUB_ID et NESTOR_IA_SIM_FREEBOX_URL (fausse Freebox).
//
// À la fin, toute opération du document OpenAPI non appelée fait échouer la
// suite : une route sans test d'intégration casse la CI. Chaque passerelle
// transitoire y ajoute ses propres vérifications.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/machine"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/ouvertures"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
	"github.com/vzwingma/NestorIA/composants/hub/internal/simulateur"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

// Configuration simulée (AD-7) : équipements sim_ et ceux des passerelles
// transitoires.
const dossierConfig = "../../../../tests/config"

// passerelleTransitoire : point d'accroche d'une passerelle retirable d'un bloc
// (AD-10). Le fichier de tests qui lui est propre s'inscrit dans passerelles
// par init() et y enregistre son protocole auprès de config ; le harnais
// n'importe pas son paquet.
type passerelleTransitoire struct {
	protocole string
	// interne démarre le faux et l'adaptateur de la passerelle ; arreter les arrête.
	interne func(equipements []modele.Equipement, log *slog.Logger) (p pilotage.Passerelle, arreter func(), err error)
	// externe lit la configuration du mode externe (hub déjà démarré).
	externe func() error
	// verifier contrôle la suite terminée (exécutée seulement si tout est passé).
	verifier func() error
}

var passerelles []passerelleTransitoire

var (
	baseURL   string
	emetteur  *jeton.Emetteur
	controle  mqtt.Client
	doc       *openapi3.T
	routeur   routers.Router
	couvertes sync.Map // "METHODE /chemin/{modele}" -> true
	jetonOK   string
	interne   *api.Serveur // nil face à un hub déjà démarré
)

func TestMain(m *testing.M) {
	flag.Parse()
	arreter, err := demarrer()
	if err != nil {
		fmt.Fprintln(os.Stderr, "démarrage impossible :", err)
		os.Exit(1)
	}
	code := m.Run()
	if code == 0 && flag.Lookup("test.run").Value.String() == "" {
		if manquantes := operationsNonCouvertes(); len(manquantes) > 0 {
			fmt.Fprintf(os.Stderr, "routes sans test d'intégration (E01-REQ-47) : %s\n", strings.Join(manquantes, ", "))
			code = 1
		}
		for _, p := range passerelles {
			if err := p.verifier(); err != nil {
				fmt.Fprintf(os.Stderr, "%s : %v\n", p.protocole, err)
				code = 1
			}
		}
	}
	arreter()
	os.Exit(code)
}

func demarrer() (func(), error) {
	// Mêmes protocoles que cmd/nestor-ia-hub (les passerelles transitoires
	// enregistrent le leur dans leur init()).
	config.EnregistrerProtocole(config.Protocole{Nom: z2m.Protocole, CleAdresse: z2m.CleAdresse, Valider: z2m.ValiderAdresse})
	var err error
	doc, err = openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("OpenAPI invalide : %w", err)
	}
	var arrets []func()
	arreter := func() {
		for i := len(arrets) - 1; i >= 0; i-- {
			arrets[i]()
		}
	}

	broker := os.Getenv("NESTOR_IA_BROKER")
	if url := os.Getenv("NESTOR_IA_URL"); url != "" {
		baseURL = strings.TrimSuffix(url, "/")
		cle, err := jeton.Charger(filepath.Join(os.Getenv("NESTOR_IA_DONNEES"), "cle-jetons.pem"))
		if err != nil {
			return nil, err
		}
		emetteur = &jeton.Emetteur{HubID: envOu("NESTOR_IA_HUB_ID", "hub-maison"), Cle: cle}
		if urlFreebox = os.Getenv("NESTOR_IA_SIM_FREEBOX_URL"); urlFreebox == "" {
			return nil, fmt.Errorf("NESTOR_IA_SIM_FREEBOX_URL attendue en mode externe")
		}
		if err := joindreHTTPS(os.Getenv("NESTOR_IA_URL_HTTPS"), os.Getenv("NESTOR_IA_DONNEES")); err != nil {
			return nil, err
		}
		for _, p := range passerelles {
			if err := p.externe(); err != nil {
				return nil, err
			}
		}
	} else {
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		// Broker MQTT en mémoire.
		port, err := portLibre()
		if err != nil {
			return nil, err
		}
		b := mochi.New(&mochi.Options{Logger: log})
		_ = b.AddHook(new(auth.AllowHook), nil)
		if err := b.AddListener(listeners.NewTCP(listeners.Config{ID: "t", Address: fmt.Sprintf("127.0.0.1:%d", port)})); err != nil {
			return nil, err
		}
		go func() { _ = b.Serve() }()
		arrets = append(arrets, func() { _ = b.Close() })
		broker = fmt.Sprintf("tcp://127.0.0.1:%d", port)

		cfg, err := config.Charger(dossierConfig)
		if err != nil {
			return nil, err
		}
		var sims []simulateur.Equipement
		parProtocole := map[string][]modele.Equipement{}
		for _, e := range cfg.Equipements {
			parProtocole[e.Protocole] = append(parProtocole[e.Protocole], e)
			if e.Protocole == z2m.Protocole {
				sims = append(sims, simulateur.Equipement{Nom: e.Adresse, Type: e.Type})
			}
		}
		sim, err := simulateur.Demarrer(broker, sims, 0, log)
		if err != nil {
			arreter()
			return nil, err
		}
		arrets = append(arrets, sim.Arreter)
		pz, err := z2m.Nouveau(z2m.Options{Broker: broker, ClientID: "hub-test", DelaiAccuse: 2 * time.Second}, parProtocole[z2m.Protocole], log)
		if err != nil {
			arreter()
			return nil, err
		}
		arrets = append(arrets, pz.Fermer)
		parNom := map[string]pilotage.Passerelle{z2m.Protocole: pz}
		for _, p := range passerelles {
			pt, arret, err := p.interne(parProtocole[p.protocole], log)
			if err != nil {
				arreter()
				return nil, err
			}
			arrets = append(arrets, arret)
			parNom[p.protocole] = pt
		}
		pilote, err := pilotage.Nouveau(cfg.Equipements, parNom)
		if err != nil {
			arreter()
			return nil, err
		}
		dir, _ := os.MkdirTemp("", "nestor-ia-test")
		arrets = append(arrets, func() { _ = os.RemoveAll(dir) })
		cle, err := jeton.Generer(filepath.Join(dir, "cle.pem"))
		if err != nil {
			arreter()
			return nil, err
		}
		emetteur = &jeton.Emetteur{HubID: "hub-test", Cle: cle}
		jl, _ := journal.Ouvrir("", 1000)
		lesInvites = invites.Ouvrir(invites.Options{Chemin: filepath.Join(dir, invites.Fichier), Jetons: emetteur, Log: log,
			Synchronisee: func() (bool, error) { return true, nil }})
		maison, registre, arretFbx, err := demarrerSurveillance(cfg, dir, log)
		if err != nil {
			arreter()
			return nil, err
		}
		arrets = append(arrets, arretFbx)
		calendrier := phases.Nouveau(phases.Options{
			Calendrier: cfg.Calendrier, Position: phases.PositionDefaut, Depot: etats.Ouvrir("", log), Log: log,
			Synchronisee: func() (bool, error) { return true, nil },
		})
		superviseur, arretSup := demarrerSupervision(cfg, pilote, registre, log)
		arrets = append(arrets, arretSup)
		releveur := machine.Nouveau(machine.Options{
			Racine: "../machine/testdata", Seuils: cfg.Supervision.RaspberryPi, Alertes: registre, Log: log,
			Disque: func(string) (int, error) { return 40, nil },
		})
		releveur.Relever(time.Now().UTC())
		quotidienne := sauvegarde.Creer(sauvegarde.Options{Alertes: registre, Depot: etats.Ouvrir("", log), Log: log})
		moteur := scenarios.Nouveau(scenarios.Options{
			Scenarios: cfg.Scenarios, Equipements: cfg.Equipements, Groupes: cfg.Groupes,
			Commandes:  &commandes.Service{Pilote: pilote, Journal: jl, Log: log},
			Calendrier: calendrier, Depot: etats.Ouvrir("", log), Log: log,
			Reglages: calendrier.Reglages,
			Presence: func() string {
				for _, s := range maison.Statuts() {
					if s.Cle == presence.ClePresence {
						return s.Valeur
					}
				}
				return presence.Inconnue
			},
			Periode: 100 * time.Millisecond,
		})
		pz.SurAppui(moteur.Appui)
		ctxScenarios, arretScenarios := context.WithCancel(context.Background())
		finiScenarios := make(chan struct{})
		go func() { defer close(finiScenarios); moteur.Surveiller(ctxScenarios) }()
		arrets = append(arrets, func() { arretScenarios(); <-finiScenarios })
		envois, arretEnvois, err := demarrerNotifications(cfg.Profils, registre, dir, log)
		if err != nil {
			arreter()
			return nil, err
		}
		arrets = append(arrets, arretEnvois)
		depart := time.Now()
		oublis := ouvertures.Nouvelle(ouvertures.Options{
			Ouvertures: cfg.Supervision.Ouvertures, Noms: modele.Noms{}, Alertes: registre, Etat: pilote.Etat,
			Horloge: time.Now, Ecoule: func() time.Duration { return time.Since(depart) },
			Synchronisee: func() (bool, error) { return true, nil }, Periode: 100 * time.Millisecond,
			Vide: func() bool { return maison.Statuts()[0].Valeur == presence.Absents },
		})
		ctxOublis, arretOublis := context.WithCancel(context.Background())
		finiOublis := make(chan struct{})
		go func() { defer close(finiOublis); oublis.Surveiller(ctxOublis) }()
		arrets = append(arrets, func() { arretOublis(); <-finiOublis })
		passe := demarrerHistorique(cfg, pilote, releveur.Mesures, registre, log)
		arrets = append(arrets, passe.Arreter)
		registreAppareils := appareils.Ouvrir(appareils.Options{
			Chemin: filepath.Join(dir, appareils.Fichier), CheminHeure: filepath.Join(dir, appareils.FichierHeure), CheminComptes: filepath.Join(dir, appareils.FichierComptes), Jetons: emetteur, Log: log,
			Synchronisee: func() (bool, error) { return true, nil },
		})
		srv := &api.Serveur{Appareils: registreAppareils, Historique: passe, Invites: lesInvites, Notifications: envois, Scenarios: moteur, Sauvegarde: quotidienne, Machine: releveur, Phases: calendrier, Supervision: superviseur, TechniqueADistance: true, Maison: maison, Alertes: registre, Config: cfg, Pieces: cfg.Pieces, Equipements: cfg.Equipements, Groupes: cfg.Groupes, Pilote: pilote, Jetons: emetteur, Journal: jl, Log: log}
		interne = srv
		ts := httptest.NewServer(srv.Handler())
		arrets = append(arrets, ts.Close)
		baseURL = ts.URL
		arretHTTPS, err := demarrerHTTPS(srv.Handler(), dir, log)
		if err != nil {
			arreter()
			return nil, err
		}
		arrets = append(arrets, arretHTTPS)
	}

	doc.Servers = openapi3.Servers{{URL: baseURL}}
	if routeur, err = gorillamux.NewRouter(doc); err != nil {
		arreter()
		return nil, err
	}
	if broker == "" {
		broker = "tcp://127.0.0.1:1883"
	}
	controle = mqtt.NewClient(mqtt.NewClientOptions().AddBroker(broker).SetClientID("nestor-ia-tests-controle"))
	if tok := controle.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		arreter()
		return nil, fmt.Errorf("broker de contrôle %s : %v", broker, tok.Error())
	}
	arrets = append(arrets, func() { controle.Disconnect(100) })
	jetonOK, err = emetteur.Emettre(jeton.Demande{Sujet: "admin-test", Role: jeton.RoleAdmin, Appareil: "tests-integration"})
	if err != nil {
		arreter()
		return nil, err
	}
	return arreter, nil
}

func envOu(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

func portLibre() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// reponse d'un appel à l'API.
type reponse struct {
	statut int
	corps  []byte
	entete http.Header
}

func (r reponse) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.corps, &m); err != nil {
		t.Fatalf("réponse non JSON (%d) : %s", r.statut, r.corps)
	}
	return m
}

// appeler exécute une requête, vérifie la réponse contre l'OpenAPI et note la
// route comme couverte. jeton vide = sans en-tête Authorization.
func appeler(t *testing.T, methode, chemin string, corps any, j string) reponse {
	t.Helper()
	ctx, annuler := context.WithTimeout(context.Background(), 5*time.Second)
	defer annuler()
	req, res, data, err := appelerBrut(ctx, methode, chemin, corps, j)
	if err != nil {
		t.Fatal(err)
	}
	verifierContrat(t, req, res, data)
	return reponse{res.StatusCode, data, res.Header}
}

func appelerBrut(ctx context.Context, methode, chemin string, corps any, j string) (*http.Request, *http.Response, []byte, error) {
	var lecteur io.Reader
	if corps != nil {
		b, err := json.Marshal(corps)
		if err != nil {
			return nil, nil, nil, err
		}
		lecteur = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, methode, baseURL+chemin, lecteur)
	if err != nil {
		return nil, nil, nil, err
	}
	if corps != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if j != "" {
		req.Header.Set("Authorization", "Bearer "+j)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return req, res, data, err
}

// verifierContrat valide la réponse contre le document OpenAPI (E01-REQ-45).
func verifierContrat(t *testing.T, req *http.Request, res *http.Response, corps []byte) {
	t.Helper()
	route, params, err := routeur.FindRoute(req)
	if err != nil {
		t.Fatalf("CONTRAT : %s %s absente du document OpenAPI : %v", req.Method, req.URL.Path, err)
	}
	// Un refus d'identité ne prouve pas que la route est testée.
	if res.StatusCode != http.StatusUnauthorized {
		couvertes.Store(req.Method+" "+route.Path, true)
	}
	in := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request: req, PathParams: params, Route: route,
			Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		},
		Status: res.StatusCode, Header: res.Header, Body: io.NopCloser(bytes.NewReader(corps)),
		Options: &openapi3filter.Options{IncludeResponseStatus: true, MultiError: true},
	}
	if err := openapi3filter.ValidateResponse(context.Background(), in); err != nil {
		t.Fatalf("CONTRAT : réponse %d de %s %s non conforme à l'OpenAPI : %v\n%s", res.StatusCode, req.Method, req.URL.Path, err, corps)
	}
}

func operationsNonCouvertes() []string {
	var manquantes []string
	for chemin, item := range doc.Paths.Map() {
		for methode := range item.Operations() {
			if _, ok := couvertes.Load(methode + " " + chemin); !ok {
				manquantes = append(manquantes, methode+" "+chemin)
			}
		}
	}
	sort.Strings(manquantes)
	return manquantes
}

// ecouterSet observe les commandes publiées vers les équipements.
func ecouterSet(t *testing.T) func() []string {
	t.Helper()
	var mu sync.Mutex
	var recus []string
	tok := controle.Subscribe("zigbee2mqtt/+/set", 0, func(_ mqtt.Client, m mqtt.Message) {
		mu.Lock()
		recus = append(recus, m.Topic())
		mu.Unlock()
	})
	tok.Wait()
	t.Cleanup(func() { controle.Unsubscribe("zigbee2mqtt/+/set").Wait() })
	return func() []string {
		time.Sleep(300 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), recus...)
	}
}

func piloterSimulateur(t *testing.T, adresse string, ordre map[string]any) {
	t.Helper()
	b, _ := json.Marshal(ordre)
	if tok := controle.Publish(simulateur.PrefixeControle+"/"+adresse+"/controle", 1, false, b); !tok.WaitTimeout(2*time.Second) || tok.Error() != nil {
		t.Fatalf("contrôle du simulateur : %v", tok.Error())
	}
}

// attendreDispo attend qu'un équipement atteigne la disponibilité voulue.
func attendreDispo(t *testing.T, id, dispo string) {
	t.Helper()
	fin := time.Now().Add(5 * time.Second)
	for time.Now().Before(fin) {
		r := appeler(t, "GET", "/api/v1/equipements/"+id, nil, jetonOK)
		if r.statut == 200 && r.json(t)["disponibilite"] == dispo {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s n'est pas passé à %s", id, dispo)
}

func attendreEtat(t *testing.T, id, capacite string, valeur any, delai time.Duration) {
	t.Helper()
	fin := time.Now().Add(delai)
	for time.Now().Before(fin) {
		e := appeler(t, "GET", "/api/v1/equipements/"+id, nil, jetonOK).json(t)
		if e["etat"].(map[string]any)[capacite] == valeur {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s : %s n'est pas passé à %v en %v", id, capacite, valeur, delai)
}

func derniereEntree(t *testing.T) map[string]any {
	t.Helper()
	return appeler(t, "GET", "/api/v1/journal?limite=1", nil, jetonOK).json(t)["entrees"].([]any)[0].(map[string]any)
}
