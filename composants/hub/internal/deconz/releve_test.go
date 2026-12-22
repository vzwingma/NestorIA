package deconz

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Relevé réel de la passerelle du Pi (deCONZ 2.33.2, API 1.16.0) du
// 2026-12-21 : réponses de GET /lights et GET /sensors (testdata/) et
// événements du flux WebSocket, recopiés tels quels. Ce test cale
// l'adaptateur sur le vrai format, en plus du faux deCONZ écrit d'après la doc.
var evenementsReels = []string{
	`{"e":"changed","id":"40","r":"sensors","state":{"lastupdated":"2026-12-21T16:15:56.745","temperature":2073},"t":"event","uniqueid":"00:15:8d:00:8c:7a:7a:c1-01-0402"}`,
	`{"e":"changed","id":"41","r":"sensors","state":{"humidity":4691,"lastupdated":"2026-12-21T16:15:56.761"},"t":"event","uniqueid":"00:15:8d:00:8c:7a:7a:c1-01-0405"}`,
	`{"e":"changed","id":"42","r":"sensors","state":{"lastupdated":"2026-12-21T16:15:56.776","pressure":1005},"t":"event","uniqueid":"00:15:8d:00:8c:7a:7a:c1-01-0403"}`,
	`{"attr":{"lastseen":"2026-12-21T16:18Z"},"e":"changed","id":"7","r":"lights","t":"event","uniqueid":"54:ef:44:10:00:21:2e:b6-01"}`,
}

// passerelleReelle sert le relevé et pousse les événements dans le flux.
func passerelleReelle(t *testing.T) (*httptest.Server, chan<- string) {
	t.Helper()
	return passerelleDuReleve(t, "releve-topology.json")
}

func passerelleDuReleve(t *testing.T, fichierTopologie string) (*httptest.Server, chan<- string) {
	t.Helper()
	lights, err := os.ReadFile("testdata/releve-lights.json")
	if err != nil {
		t.Fatal(err)
	}
	sensors, err := os.ReadFile("testdata/releve-sensors.json")
	if err != nil {
		t.Fatal(err)
	}
	topologie, err := os.ReadFile("testdata/" + fichierTopologie)
	if err != nil {
		t.Fatal(err)
	}
	flux := make(chan string, len(evenementsReels)+1)
	ts := httptest.NewUnstartedServer(nil)
	port := ts.Listener.Addr().(*net.TCPAddr).Port
	ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/":
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer conn.CloseNow()
			ctx := conn.CloseRead(r.Context())
			for {
				select {
				case <-ctx.Done():
					return
				case ev := <-flux:
					if conn.Write(ctx, websocket.MessageText, []byte(ev)) != nil {
						return
					}
				}
			}
		case "/api/" + cleTest + "/config":
			_, _ = io.WriteString(w, `{"apiversion":"1.16.0","bridgeid":"00212EFFFF064CFD","swversion":"2.33.2","websocketport":`+strconv.Itoa(port)+`}`)
		case "/api/" + cleTest + "/lights":
			_, _ = w.Write(lights)
		case "/api/" + cleTest + "/sensors":
			_, _ = w.Write(sensors)
		case "/api/" + cleTest + "/topology":
			_, _ = w.Write(topologie)
		default:
			http.NotFound(w, r)
		}
	})
	ts.Start()
	t.Cleanup(ts.Close)
	return ts, flux
}

// E01-REQ-35, E01-REQ-39, E01-REQ-51, E01-REQ-52 : les 17 équipements de
// config/ (bouton de la veilleuse compris, AD-43) se rattachent au relevé
// réel, sans rien hors inventaire ; joignabilité, mesures et événements réels
// sont lus.
func TestReleveReel(t *testing.T) {
	config.EnregistrerProtocole(config.Protocole{Nom: Protocole, CleAdresse: CleAdresse, Valider: ValiderAdresse})
	cfg, err := config.Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	const (
		salon        = "01a29939-2051-7bb1-9fd2-a05451b8aaf2"
		nous         = "01a29939-220e-7f01-9d6a-2d4286e38b55"
		veilleuse    = "01a29939-22a8-78e8-8f4b-94ecc5b99574"
		balconG      = "01a29939-20e4-7b72-b7af-df34bbb2ee9d"
		lumiereSalon = "01a29939-1f6a-75dd-a64a-0e4ad3174b00"
	)
	ts, flux := passerelleReelle(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := Nouveau(Options{URL: ts.URL, Cle: cleTest, DelaiAccuse: time.Second}, deconzSeuls(cfg.Equipements), log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Fermer)
	attendre(t, func() bool { return a.Etat(salon).Disponibilite == modele.Disponible }, "lecture du relevé")

	injoignables := map[string]bool{
		"01a29939-2132-7bd4-9152-0b5e7a0411bf": true,
		"01a29939-21c3-7bda-bcb8-d6098f2eb3f4": true,
		"01a29939-22f3-7cd0-abe2-800593dbf1b7": true,
	}
	for _, e := range deconzSeuls(cfg.Equipements) {
		attendu := modele.Disponible
		if injoignables[e.ID] {
			attendu = modele.Injoignable
		}
		if d := a.Etat(e.ID).Disponibilite; d != attendu {
			t.Errorf("%s : %s, attendu %s", e.Nom, d, attendu)
		}
	}
	h := a.HorsInventaire()
	if len(h) != 0 {
		t.Fatalf("rien n'est hors inventaire : %+v", h)
	}
	if m := a.Etat(salon).Etat; m[modele.Temperature] != 20.13 || m[modele.Humidite] != 51.07 || len(m) != 2 {
		t.Fatalf("mesure Salon %v", m)
	}
	if e := a.Etat(veilleuse).Etat; e[modele.Marche] != false {
		t.Fatalf("veilleuse %v", e)
	}
	if e := a.Etat(balconG).Etat; e[modele.Ouvert] != true {
		t.Fatalf("Balcon G %v", e)
	}
	if e := a.Etat(lumiereSalon).Etat; e[modele.Marche] != false || e[modele.Niveau] != 100 {
		t.Fatalf("Lumière Salon %v", e)
	}

	for _, ev := range evenementsReels {
		flux <- ev
	}
	// Même format que le relevé, mais plus récent que l'activité de l'instantané.
	flux <- `{"attr":{"lastseen":"2026-12-21T16:19Z"},"e":"changed","id":"7","r":"lights","t":"event","uniqueid":"54:ef:44:10:00:21:2e:b6-01"}`
	attendre(t, func() bool {
		m := a.Etat(nous).Etat
		return m[modele.Temperature] == 20.73 && m[modele.Humidite] == 46.91
	}, "événements réels de la Chambre Nous")
	attendre(t, func() bool {
		return a.Etat(veilleuse).MisAJour.Equal(time.Date(2026, 12, 21, 16, 19, 0, 0, time.UTC))
	}, "heure d'activité du relevé")
	if i := a.Etat(veilleuse); i.Disponibilite != modele.Disponible || i.Etat[modele.Marche] != false {
		t.Fatalf("événement attr : veilleuse %+v", i)
	}
}

// E01-REQ-28, E01-REQ-40 : réponse réelle de GET /topology du Pi (fournie par
// VinZ & Caro, tables du 2026-12-14). Le bridgeid est celui du coordinateur
// vu dans ce relevé.
func TestTopologieReelle(t *testing.T) {
	config.EnregistrerProtocole(config.Protocole{Nom: Protocole, CleAdresse: CleAdresse, Valider: ValiderAdresse})
	cfg, err := config.Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	ts, _ := passerelleReelle(t)
	a, err := Nouveau(Options{URL: ts.URL, Cle: cleTest, DelaiAccuse: time.Second}, cfg.Equipements,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Fermer)
	m, err := a.Maillage(t.Context())
	if err != nil || m == nil {
		t.Fatalf("%v %v", m, err)
	}
	genres, meilleur := map[string]int{}, map[string]int{}
	for _, n := range m.Noeuds {
		genres[n.Genre]++
		for _, l := range m.Liens {
			if l.Source == n.ID || l.Cible == n.ID {
				meilleur[n.ID] = max(meilleur[n.ID], l.Lqi)
			}
		}
		if n.Genre == modele.NoeudInconnu {
			t.Errorf("nœud inconnu : %s", n.ID)
		}
		// Seuil de config/supervision.yaml : aucune alerte sur ce relevé.
		if n.EquipementID != "" && meilleur[n.ID] < cfg.Supervision.Zigbee.LienFaibleLqi {
			t.Errorf("%s : meilleur lien %d", n.ID, meilleur[n.ID])
		}
	}
	if len(m.Liens) != 32 || genres[modele.NoeudCoordinateur] != 1 || genres[modele.NoeudEquipement] != 10 {
		t.Fatalf("%d liens, %v", len(m.Liens), genres)
	}
	t.Logf("nœuds : %v", genres)
}

// Second relevé réel (22/12/2026 au soir) : 12 équipements présents, tous
// reconnus, bouton compris, aucun sous le seuil de lien.
func TestTopologieReelleComplete(t *testing.T) {
	config.EnregistrerProtocole(config.Protocole{Nom: Protocole, CleAdresse: CleAdresse, Valider: ValiderAdresse})
	cfg, err := config.Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	ts, _ := passerelleDuReleve(t, "releve-topology-2026-12-22.json")
	a, err := Nouveau(Options{URL: ts.URL, Cle: cleTest, DelaiAccuse: time.Second}, cfg.Equipements,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Fermer)
	m, err := a.Maillage(t.Context())
	if err != nil || m == nil {
		t.Fatalf("%v %v", m, err)
	}
	genres, meilleur := map[string]int{}, map[string]int{}
	for _, l := range m.Liens {
		meilleur[l.Source], meilleur[l.Cible] = max(meilleur[l.Source], l.Lqi), max(meilleur[l.Cible], l.Lqi)
	}
	for _, n := range m.Noeuds {
		genres[n.Genre]++
		if n.EquipementID != "" && meilleur[n.ID] < cfg.Supervision.Zigbee.LienFaibleLqi {
			t.Errorf("%s : meilleur lien %d", n.ID, meilleur[n.ID])
		}
	}
	if len(m.Liens) != 57 || genres[modele.NoeudCoordinateur] != 1 || genres[modele.NoeudEquipement] != 12 || len(m.Noeuds) != 13 {
		t.Fatalf("%d liens, %v", len(m.Liens), genres)
	}
}

// deconzSeuls : comme cmd/nestor-ia-hub, l'adaptateur ne reçoit que les siens.
func deconzSeuls(equipements []modele.Equipement) []modele.Equipement {
	return slices.DeleteFunc(slices.Clone(equipements), func(e modele.Equipement) bool { return e.Protocole != Protocole })
}
