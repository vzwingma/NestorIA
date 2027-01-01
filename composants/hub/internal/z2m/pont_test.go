package z2m

// Story 4.1 : Zigbee2MQTT lui-même, sur un vrai échange MQTT.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var (
	porte  = modele.Equipement{ID: "p1", Type: modele.CapteurOuverture, Adresse: "0x00158d0006c3cba4", Capacites: []modele.Capacite{modele.Ouvert}}
	bouton = modele.Equipement{ID: "b1", Type: modele.Bouton, Adresse: "0x00158d0007b7f6fc"}
)

type bancPont struct {
	a      *Adaptateur
	pont   mqtt.Client
	appuis func() []string
}

// nouveauBancPont relie un adaptateur à un faux Zigbee2MQTT ; avant s'exécute
// avant la connexion de l'adaptateur.
func nouveauBancPont(t *testing.T, avant func(mqtt.Client)) bancPont {
	t.Helper()
	adresse := adresseLibre(t)
	serveur := demarrerBroker(t, adresse)
	t.Cleanup(func() { _ = serveur.Close() })
	broker := "tcp://" + adresse
	pont := mqtt.NewClient(mqtt.NewClientOptions().AddBroker(broker).SetClientID("pont-" + t.Name()))
	if tok := pont.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		t.Fatalf("connexion du pont : %v", tok.Error())
	}
	t.Cleanup(func() { pont.Disconnect(50) })
	pont.Publish(sujetPont, 0, true, `{"state":"online"}`).Wait()
	if avant != nil {
		avant(pont)
	}
	attendreRangement(t, pont)
	a, err := Nouveau(Options{Broker: broker, ClientID: "hub-" + t.Name(), DelaiAccuse: time.Second}, []modele.Equipement{lampe, porte, bouton}, muet)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Fermer)
	var mu sync.Mutex
	var recus []string
	a.SurAppui(func(id, appui string) { mu.Lock(); recus = append(recus, id+":"+appui); mu.Unlock() })
	attendreQue(t, "Zigbee2MQTT en service", func() bool { return a.Repond(context.Background()) == nil })
	return bancPont{a, pont, func() []string { mu.Lock(); defer mu.Unlock(); return slices.Clone(recus) }}
}

// attendreRangement attend que le broker ait fini de traiter ce que c a publié.
// Il traite les paquets d'un client dans l'ordre : l'abonnement confirmé, les
// messages retenus sont rangés, et un abonné suivant ne les reçoit pas en direct.
func attendreRangement(t *testing.T, c mqtt.Client) {
	t.Helper()
	if tok := c.Subscribe("nestor-ia/tests/rangement", 0, nil); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		t.Fatalf("messages retenus non rangés : %v", tok.Error())
	}
}

func (b bancPont) publier(sujet string, retenu bool, charge string) {
	b.pont.Publish(Racine+"/"+sujet, 0, retenu, charge).Wait()
}

// repond aux demandes d'un nom : la transaction est remplacée dans la réponse.
func (b bancPont) repond(t *testing.T, nom, statut string, donnees any) {
	t.Helper()
	b.pont.Subscribe(sujetDemandes+nom, 0, func(c mqtt.Client, m mqtt.Message) {
		var d struct {
			Transaction string `json:"transaction"`
		}
		_ = json.Unmarshal(m.Payload(), &d)
		r, _ := json.Marshal(map[string]any{"status": statut, "error": "refus simulé", "data": donnees, "transaction": d.Transaction})
		c.Publish(sujetReponses+nom, 0, false, r)
	}).Wait()
}

// E04-REQ-04, 05 : broker absent, l'adaptateur est créé tout de suite et ses
// équipements sont injoignables ; la liaison s'ouvre seule à son arrivée.
func TestDemarrerSansBroker(t *testing.T) {
	adresse := adresseLibre(t)
	debut := time.Now()
	a, err := Nouveau(Options{Broker: "tcp://" + adresse, ClientID: "hub"}, []modele.Equipement{lampe}, muet)
	if err != nil || time.Since(debut) > time.Second {
		t.Fatalf("%v après %v", err, time.Since(debut))
	}
	defer a.Fermer()
	if _, err := a.Commander(context.Background(), "l1", modele.Marche, true); !errors.Is(err, ErrInjoignable) || a.Etat("l1").Disponibilite != modele.Injoignable {
		t.Fatalf("commande sans broker : %v", err)
	}
	if a.Repond(context.Background()) == nil || a.Broker().Repond(context.Background()) == nil {
		t.Fatal("broker absent annoncé présent")
	}
	b := demarrerBroker(t, adresse)
	defer b.Close()
	attendreQue(t, "liaison ouverte", func() bool { return a.Broker().Repond(context.Background()) == nil })
	if _, err := Nouveau(Options{Broker: "://invalide"}, nil, muet); err == nil {
		t.Fatal("adresse de broker illisible acceptée")
	}
}

// E04-REQ-03, 09 : un état retenu vieux de 30 h est relu à son heure et ne rend
// pas l'équipement disponible ; la disponibilité vient de Zigbee2MQTT.
func TestEtatRetenuDateDeSonEmission(t *testing.T) {
	il30h := time.Now().UTC().Add(-30 * time.Hour).Truncate(time.Millisecond)
	b := nouveauBancPont(t, func(c mqtt.Client) {
		c.Publish(Racine+"/"+porte.Adresse, 0, true, fmt.Sprintf(`{"contact":false,"battery":15,"last_seen":%q}`, il30h.Format(time.RFC3339Nano))).Wait()
	})
	attendreQue(t, "état retenu", func() bool { return b.a.Etat("p1").Etat[modele.Ouvert] == true })
	if i := b.a.Etat("p1"); !i.MisAJour.Equal(il30h) || i.Disponibilite != modele.Inconnue {
		t.Fatalf("%+v, émission attendue %v", i, il30h)
	}
	b.publier(porte.Adresse+"/availability", true, `{"state":"offline"}`)
	attendreQue(t, "injoignable", func() bool { return b.a.Etat("p1").Disponibilite == modele.Injoignable })
	s, err := b.a.Sante(context.Background())
	if p := s["p1"]; err != nil || p.Joignable || p.Pile == nil || *p.Pile != 15 || !p.DerniereEmission.Equal(il30h) {
		t.Fatalf("%+v, %v", s["p1"], err)
	}
	if !s["l1"].Joignable || s["l1"].Pile != nil {
		t.Fatalf("lampe : %+v", s["l1"])
	}
}

func TestEmisLe(t *testing.T) {
	attendu := time.Date(2026, 12, 23, 20, 0, 0, 0, time.UTC)
	for _, v := range []any{"2026-12-23T20:00:00.000Z", "2026-12-23T21:00:00+01:00", float64(attendu.UnixMilli())} {
		if got, ok := emisLe(v); !ok || !got.Equal(attendu) {
			t.Errorf("%v -> %v", v, got)
		}
	}
	for _, v := range []any{nil, "hier", 0.0} {
		if _, ok := emisLe(v); ok {
			t.Errorf("%v accepté", v)
		}
	}
}

// E04-REQ-06 à 08 : simple et double en direct ; ni un appui retenu, ni une
// autre action, ni l'action d'un autre équipement.
func TestAppuis(t *testing.T) {
	b := nouveauBancPont(t, func(c mqtt.Client) {
		c.Publish(Racine+"/"+bouton.Adresse, 0, true, `{"action":"single","battery":70}`).Wait()
	})
	attendreQue(t, "message retenu reçu", func() bool { s, _ := b.a.Sante(context.Background()); return s["b1"].Pile != nil })
	b.publier(porte.Adresse, false, `{"action":"single","contact":true}`)
	b.publier(bouton.Adresse, false, `{"action":"hold"}`)
	b.publier(bouton.Adresse, false, `{"battery":70}`)
	b.publier(bouton.Adresse, false, `{"action":"single"}`)
	attendreQue(t, "appui simple", func() bool { return len(b.appuis()) == 1 })
	b.publier(bouton.Adresse, true, `{"action":"double"}`) // publié « retenu », mais reçu en direct
	attendreQue(t, "appui double", func() bool { return len(b.appuis()) == 2 })
	if got := b.appuis(); !slices.Equal(got, []string{"b1:simple", "b1:double"}) {
		t.Fatalf("%v", got)
	}
}

// E04-REQ-11, 12 : Zigbee2MQTT arrêté, le broker répond encore ; équipements
// injoignables, demande en cours libérée.
func TestZigbee2MQTTArrete(t *testing.T) {
	b := nouveauBancPont(t, nil)
	b.publier("lampe", false, `{"state":"ON"}`)
	attendreQue(t, "disponible", func() bool { return b.a.Etat("l1").Disponibilite == modele.Disponible })
	erreur := make(chan error, 1)
	go func() { _, err := b.a.Maillage(context.Background()); erreur <- err }()
	attendreQue(t, "demande en cours", func() bool { b.a.mu.Lock(); defer b.a.mu.Unlock(); return len(b.a.demandes) == 1 })
	b.publier("bridge/state", true, `{"state":"offline"}`)
	select {
	case err := <-erreur:
		if !errors.Is(err, errPontArrete) {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("demande non libérée")
	}
	if b.a.Repond(context.Background()) == nil || b.a.Broker().Repond(context.Background()) != nil {
		t.Fatal("Zigbee2MQTT et broker confondus")
	}
	if _, err := b.a.Commander(context.Background(), "l1", modele.Marche, false); !errors.Is(err, ErrInjoignable) {
		t.Fatalf("commande : %v", err)
	}
	b.publier("bridge/state", true, `{"state":"online"}`)
	attendreQue(t, "retour", func() bool { return b.a.Etat("l1").Disponibilite == modele.Disponible })
}

// E04-REQ-13 : un équipement appairé non déclaré est publié, sans le
// coordinateur ; un équipement déclaré jamais appairé est injoignable.
func TestAppairesEtHorsInventaire(t *testing.T) {
	b := nouveauBancPont(t, nil)
	liste := `[{"ieee_address":"0x00212e","friendly_name":"Coordinator","type":"Coordinator"},
		{"ieee_address":"0x00158d0006c3cba4","friendly_name":"0x00158d0006c3cba4","type":"EndDevice"},
		{"ieee_address":"0x01","friendly_name":"0x01","type":"EndDevice","model_id":"lumi.weather","manufacturer":"LUMI","definition":{"model":"WSDCGQ11LM","vendor":"Aqara"}},
		{"ieee_address":"0x02","friendly_name":"0x02","type":"EndDevice","model_id":"inconnu","manufacturer":"X","definition":null}]`
	b.publier("bridge/devices", true, liste)
	attendreQue(t, "hors inventaire", func() bool { return len(b.a.HorsInventaire()) == 2 })
	h := b.a.HorsInventaire()
	if h[0].UniqueID != "0x01" || h[0].Modele != "WSDCGQ11LM" || h[0].Fabricant != "Aqara" || h[0].VuLe.IsZero() || h[1].Modele != "inconnu" || h[1].Fabricant != "X" {
		t.Fatalf("%+v", h)
	}
	s, _ := b.a.Sante(context.Background())
	if !s["p1"].Joignable || s["l1"].Joignable {
		t.Fatalf("%+v", s)
	}
	b.publier("bridge/devices", true, `[{"ieee_address":"0x00158d0006c3cba4","friendly_name":"porte","type":"EndDevice"}]`)
	attendreQue(t, "renommé, donc hors inventaire", func() bool { h := b.a.HorsInventaire(); return len(h) == 1 && h[0].UniqueID == "porte" })
	if s, _ := b.a.Sante(context.Background()); s["p1"].Joignable {
		t.Fatal("équipement renommé annoncé joignable")
	}
	if _, err := b.a.Commander(context.Background(), "0x01", modele.Marche, true); err == nil {
		t.Fatal("équipement hors inventaire commandé")
	}
}

// E04-REQ-10 : carte au format « raw » de Zigbee2MQTT, 17 équipements et la clé
// (Zigbee_map.lua).
func TestCarteZigbeeMapLua(t *testing.T) {
	b := nouveauBancPont(t, nil)
	noeuds := []map[string]any{{"ieeeAddr": "0x00", "friendlyName": "Coordinator", "type": "Coordinator"},
		{"ieeeAddr": porte.Adresse, "friendlyName": porte.Adresse, "type": "EndDevice"}}
	for i := range 16 {
		id := fmt.Sprintf("0x1%02d", i)
		noeuds = append(noeuds, map[string]any{"ieeeAddr": id, "friendlyName": id, "type": "Router"})
	}
	bout := func(id string) map[string]any { return map[string]any{"ieeeAddr": id, "networkAddress": 1} }
	b.repond(t, demandeCarte, "ok", map[string]any{"type": "raw", "routes": false, "value": map[string]any{"nodes": noeuds, "links": []any{
		map[string]any{"source": bout(porte.Adresse), "target": bout("0x100"), "lqi": 87, "depth": 1, "routes": []any{}},
		map[string]any{"source": bout("0xretire"), "target": bout("0x00"), "lqi": 12},
	}}})
	m, err := b.a.Maillage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	genres := map[string]int{}
	for _, n := range m.Noeuds {
		genres[n.Genre]++
		if n.Genre == modele.NoeudEquipement && (n.ID != porte.Adresse || n.EquipementID != "p1") {
			t.Fatalf("%+v", n)
		}
	}
	if len(m.Noeuds) != 19 || genres[modele.NoeudCoordinateur] != 1 || genres[modele.NoeudEquipement] != 1 || len(m.Liens) != 2 ||
		m.Liens[0] != (modele.Lien{Source: porte.Adresse, Cible: "0x100", Lqi: 87}) {
		t.Fatalf("%+v", m)
	}
}

// E04-REQ-10 : sans réponse, l'erreur est un délai dépassé.
func TestDemandeSansReponse(t *testing.T) {
	b := nouveauBancPont(t, nil)
	if _, err := b.a.demander(context.Background(), demandeCarte, nil, 50*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

// E04-REQ-16 : archive reçue en base64 ; un refus ou un contenu qui n'est pas
// un zip est une erreur, comme un Zigbee2MQTT arrêté.
func TestArchive(t *testing.T) {
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	if _, err := w.Create("database.db"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	for _, c := range []struct {
		statut string
		zip    []byte
		ok     bool
	}{{"ok", z.Bytes(), true}, {"error", nil, false}, {"ok", []byte("autre"), false}, {"ok", nil, false}} {
		b := nouveauBancPont(t, nil)
		b.repond(t, demandeArchive, c.statut, map[string]any{"zip": c.zip})
		got, err := b.a.Archive(context.Background())
		if (err == nil) != c.ok || c.ok && !bytes.Equal(got, c.zip) {
			t.Fatalf("%s, %d octets : %v", c.statut, len(c.zip), err)
		}
	}
	b := nouveauBancPont(t, nil)
	b.publier("bridge/state", true, `{"state":"offline"}`)
	attendreQue(t, "arrêt", func() bool { return b.a.Repond(context.Background()) != nil })
	b.a.delaiPont = 10 * time.Millisecond
	if _, err := b.a.Archive(context.Background()); !errors.Is(err, errPontArrete) {
		t.Fatal(err)
	}
}
