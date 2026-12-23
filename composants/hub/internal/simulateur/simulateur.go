// Package simulateur reproduit sur le broker MQTT local les messages
// Zigbee2MQTT d'une lumière variable, d'une lumière sur interrupteur, d'une
// prise, d'un capteur température/humidité, d'un capteur d'ouverture et d'un
// bouton, et de Zigbee2MQTT lui-même (E01-REQ-10, E04).
//
// Sujets (format Zigbee2MQTT, base_topic « zigbee2mqtt ») :
//
//	zigbee2mqtt/<nom>               état (JSON), retenu
//	zigbee2mqtt/<nom>/availability  {"state":"online"|"offline"}, retenu
//	zigbee2mqtt/<nom>/set           commandes reçues
//	zigbee2mqtt/bridge/state        Zigbee2MQTT en service ou non, retenu
//	zigbee2mqtt/bridge/devices      équipements appairés, retenu, avec un
//	                                équipement qu'aucune configuration ne déclare
//	zigbee2mqtt/bridge/request/…    carte (networkmap) et archive (backup)
//
// Canal de contrôle propre au simulateur, pour les tests :
//
//	nestor-ia-sim/<nom>/controle     {"disponible": false} coupe l'équipement ;
//	                                {"etat": {"contact": false}} publie un état ;
//	                                {"delaiMs": 300} retarde les réponses aux
//	                                commandes (0 = immédiat) ;
//	                                {"appui": "single"} appuie sur un bouton.
//	nestor-ia-sim/bridge/controle    {"disponible": false} arrête Zigbee2MQTT.
package simulateur

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// PrefixeControle est la racine des sujets de contrôle du simulateur.
const PrefixeControle = "nestor-ia-sim"

const racine = "zigbee2mqtt"

// Equipement simulé.
type Equipement struct {
	Nom  string
	Type modele.Type
}

type appareil struct {
	Equipement
	disponible bool
	delai      time.Duration
	etat       map[string]any
}

// Simulateur d'équipements Zigbee2MQTT.
type Simulateur struct {
	client  mqtt.Client
	log     *slog.Logger
	periode time.Duration

	mu         sync.Mutex
	pontArrete bool
	appareils  map[string]*appareil
	arret      chan struct{}
	arreter    sync.Once
}

func etatInitial(t modele.Type) map[string]any {
	switch t {
	case modele.Lumiere:
		return map[string]any{"state": "OFF", "brightness": 254.0, "linkquality": 120.0}
	case modele.LumiereSwitch:
		return map[string]any{"state": "OFF", "linkquality": 115.0}
	case modele.Prise:
		return map[string]any{"state": "OFF", "power": 0.0, "linkquality": 110.0}
	case modele.CapteurClimat:
		return map[string]any{"temperature": 19.5, "humidity": 48.0, "pressure": 1013.0, "battery": 90.0, "linkquality": 90.0}
	case modele.CapteurOuverture:
		return map[string]any{"contact": true, "battery": 95.0, "linkquality": 100.0}
	case modele.Bouton:
		return map[string]any{"battery": 80.0, "linkquality": 95.0}
	}
	return map[string]any{}
}

// Demarrer connecte le simulateur au broker et publie l'état initial.
// periode : intervalle des mesures des capteurs (0 = pas de mesure périodique).
func Demarrer(broker string, equipements []Equipement, periode time.Duration, log *slog.Logger) (*Simulateur, error) {
	s := &Simulateur{log: log, periode: periode, appareils: map[string]*appareil{}, arret: make(chan struct{})}
	for _, e := range equipements {
		if strings.ContainsAny(e.Nom, "#+/") || e.Nom == "" {
			return nil, fmt.Errorf("nom simulé %q invalide", e.Nom)
		}
		s.appareils[e.Nom] = &appareil{Equipement: e, disponible: true, etat: etatInitial(e.Type)}
	}
	co := mqtt.NewClientOptions().AddBroker(broker).
		SetClientID(fmt.Sprintf("nestor-ia-sim-%d", rand.IntN(1_000_000))).
		SetAutoReconnect(true).SetConnectRetry(true).SetConnectRetryInterval(2*time.Second).
		SetOrderMatters(false).
		SetWill(sujetPont+"state", `{"state":"offline"}`, 0, true).
		SetOnConnectHandler(s.auDemarrage)
	s.client = mqtt.NewClient(co)
	tok := s.client.Connect()
	if !tok.WaitTimeout(10 * time.Second) {
		return nil, fmt.Errorf("broker MQTT %s : délai de connexion dépassé", broker)
	}
	if err := tok.Error(); err != nil {
		return nil, err
	}
	if periode > 0 {
		go s.mesures()
	}
	return s, nil
}

// Arreter déconnecte le simulateur ; un second appel est sans effet
// (E01-REQ-75).
func (s *Simulateur) Arreter() {
	s.arreter.Do(func() {
		close(s.arret)
		s.client.Publish(sujetPont+"state", 0, true, `{"state":"offline"}`).WaitTimeout(250 * time.Millisecond)
		s.client.Disconnect(250)
	})
}

func (s *Simulateur) auDemarrage(c mqtt.Client) {
	filtres := map[string]byte{sujetPont + "request/+": 0, PrefixeControle + "/bridge/controle": 0}
	s.mu.Lock()
	s.publierPont()
	for nom, a := range s.appareils {
		filtres[racine+"/"+nom+"/set"] = 0
		filtres[PrefixeControle+"/"+nom+"/controle"] = 0
		s.publierDispo(a)
		s.publierEtat(a)
	}
	s.mu.Unlock()
	if tok := c.SubscribeMultiple(filtres, s.recevoir); tok.WaitTimeout(5*time.Second) && tok.Error() != nil {
		s.log.Error("abonnement impossible", "erreur", tok.Error())
	}
	s.log.Info("simulateur connecté", "equipements", len(s.appareils))
}

func (s *Simulateur) publierEtat(a *appareil) {
	a.etat["last_seen"] = time.Now().UTC().Format(time.RFC3339Nano)
	charge, _ := json.Marshal(a.etat)
	s.client.Publish(racine+"/"+a.Nom, 0, true, charge)
}

// appuyer publie l'action d'un bouton comme Zigbee2MQTT : dans un état retenu,
// que le broker rejouera à la prochaine connexion du hub.
func (s *Simulateur) appuyer(a *appareil, action string) {
	a.etat["action"] = action
	s.publierEtat(a)
	delete(a.etat, "action")
}

func (s *Simulateur) publierDispo(a *appareil) {
	etat := "offline"
	if a.disponible {
		etat = "online"
	}
	s.client.Publish(racine+"/"+a.Nom+"/availability", 0, true, fmt.Sprintf(`{"state":%q}`, etat))
}

func (s *Simulateur) recevoir(_ mqtt.Client, m mqtt.Message) {
	if s.recevoirPont(m.Topic(), m.Payload()) {
		return
	}
	var nom string
	controle := false
	if n, ok := strings.CutPrefix(m.Topic(), PrefixeControle+"/"); ok {
		nom, controle = strings.TrimSuffix(n, "/controle"), true
	} else {
		nom = strings.TrimSuffix(strings.TrimPrefix(m.Topic(), racine+"/"), "/set")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.appareils[nom]
	if !ok {
		return
	}
	if controle {
		s.controler(a, m.Payload())
		return
	}
	if !a.disponible || s.pontArrete {
		return // un équipement coupé ne répond pas
	}
	var cmd map[string]any
	if err := json.Unmarshal(m.Payload(), &cmd); err != nil {
		s.log.Warn("commande illisible", "sujet", m.Topic())
		return
	}
	if a.delai > 0 {
		time.AfterFunc(a.delai, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if a.disponible && !s.pontArrete && s.appliquer(a, cmd) {
				s.publierEtat(a)
			}
		})
		return
	}
	if s.appliquer(a, cmd) {
		s.publierEtat(a)
	}
}

// appliquer modifie l'état selon une commande /set. Renvoie faux si la
// commande ne concerne pas cet équipement (Zigbee2MQTT ne répond pas).
func (s *Simulateur) appliquer(a *appareil, cmd map[string]any) bool {
	change := false
	if a.Type == modele.Lumiere || a.Type == modele.LumiereSwitch || a.Type == modele.Prise {
		if v, ok := cmd["state"].(string); ok {
			switch strings.ToUpper(v) {
			case "ON", "OFF":
				a.etat["state"] = strings.ToUpper(v)
			case "TOGGLE":
				if a.etat["state"] == "ON" {
					a.etat["state"] = "OFF"
				} else {
					a.etat["state"] = "ON"
				}
			}
			change = true
		}
	}
	if a.Type == modele.Lumiere {
		if v, ok := cmd["brightness"].(float64); ok && v >= 0 && v <= 254 {
			a.etat["brightness"] = v
			a.etat["state"] = "ON"
			if v == 0 {
				a.etat["state"] = "OFF"
			}
			change = true
		}
	}
	if a.Type == modele.Prise && change {
		a.etat["power"] = 0.0
		if a.etat["state"] == "ON" {
			a.etat["power"] = 42.0
		}
	}
	return change
}

func (s *Simulateur) controler(a *appareil, charge []byte) {
	var c struct {
		Disponible *bool          `json:"disponible"`
		DelaiMs    *int           `json:"delaiMs"`
		Etat       map[string]any `json:"etat"`
		Appui      string         `json:"appui"`
	}
	if err := json.Unmarshal(charge, &c); err != nil {
		s.log.Warn("contrôle illisible", "equipement", a.Nom)
		return
	}
	if c.Disponible != nil && *c.Disponible != a.disponible {
		a.disponible = *c.Disponible
		s.publierDispo(a)
	}
	if c.DelaiMs != nil && *c.DelaiMs >= 0 {
		a.delai = time.Duration(*c.DelaiMs) * time.Millisecond
	}
	if c.Appui != "" && a.Type == modele.Bouton {
		s.appuyer(a, c.Appui)
	}
	if len(c.Etat) > 0 {
		for k, v := range c.Etat {
			a.etat[k] = v
		}
		s.publierEtat(a)
	}
}

// mesures fait varier et publie les mesures des capteurs à chaque période.
func (s *Simulateur) mesures() {
	t := time.NewTicker(s.periode)
	defer t.Stop()
	for {
		select {
		case <-s.arret:
			return
		case <-t.C:
		}
		s.mu.Lock()
		for _, a := range s.appareils {
			if !a.disponible || a.Type != modele.CapteurClimat {
				continue
			}
			t, ok1 := a.etat["temperature"].(float64)
			h, ok2 := a.etat["humidity"].(float64)
			if !ok1 || !ok2 {
				t, h = 19.5, 48.0 // valeur imposée par le canal de contrôle illisible
			}
			a.etat["temperature"] = arrondi(borne(t+rand.Float64()*0.4-0.2, 15, 26))
			a.etat["humidity"] = arrondi(borne(h+rand.Float64()*2-1, 30, 70))
			s.publierEtat(a)
		}
		s.mu.Unlock()
	}
}

func borne(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }
func arrondi(v float64) float64       { return float64(int(v*10+0.5)) / 10 }
