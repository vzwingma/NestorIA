// Package z2m pilote les équipements Zigbee2MQTT par le broker MQTT local
// (Mosquitto) : suivi de l'état et de la disponibilité, commande par le sujet
// `/set` et attente de l'accusé (E01-REQ-05, E01-REQ-06, E01-REQ-09).
package z2m

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Racine des sujets Zigbee2MQTT (base_topic par défaut).
const Racine = "zigbee2mqtt"

// Protocole est le nom du protocole dans equipements.yaml ; l'adresse se
// déclare par sa clé CleAdresse (friendly_name Zigbee2MQTT).
const (
	Protocole  = "zigbee2mqtt"
	CleAdresse = "nom"
)

// Erreurs de commande : alias des erreurs communes de modele.
var (
	ErrInjoignable = modele.ErrInjoignable
	ErrSansAccuse  = modele.ErrSansAccuse
	ErrRemplacee   = modele.ErrRemplacee
)

// ValiderAdresse vérifie un friendly_name Zigbee2MQTT : non vide, sans
// caractère joker MQTT (#, +) ni séparateur de sujet (/).
func ValiderAdresse(nom string) error {
	if nom == "" || strings.ContainsAny(nom, "#+/") {
		return errors.New("friendly_name Zigbee2MQTT attendu, sans #, + ni /")
	}
	return nil
}

type attente struct {
	capacite modele.Capacite
	valeur   any
	fin      chan modele.Etat
	remplace chan struct{}
}

// Adaptateur relie les équipements Zigbee2MQTT déclarés au broker MQTT.
type Adaptateur struct {
	client      mqtt.Client
	delaiAccuse time.Duration
	log         *slog.Logger

	mu         sync.Mutex
	equipement map[string]modele.Equipement // par id
	parAdresse map[string]string            // adresse -> id
	etats      map[string]modele.Etat
	dispo      map[string]modele.Disponibilite
	misAJour   map[string]time.Time
	attentes   map[string][]*attente
}

// Options de connexion.
type Options struct {
	Broker      string        // ex. tcp://127.0.0.1:1883
	ClientID    string        // ex. nestor-ia-hub
	Utilisateur string        // facultatif
	MotDePasse  string        // facultatif
	DelaiAccuse time.Duration // attente de l'accusé d'une commande
}

// Nouveau crée l'adaptateur et se connecte au broker.
func Nouveau(opts Options, equipements []modele.Equipement, log *slog.Logger) (*Adaptateur, error) {
	if opts.DelaiAccuse <= 0 {
		opts.DelaiAccuse = 2 * time.Second
	}
	a := &Adaptateur{
		delaiAccuse: opts.DelaiAccuse,
		log:         log,
		equipement:  map[string]modele.Equipement{},
		parAdresse:  map[string]string{},
		etats:       map[string]modele.Etat{},
		dispo:       map[string]modele.Disponibilite{},
		misAJour:    map[string]time.Time{},
		attentes:    map[string][]*attente{},
	}
	for _, e := range equipements {
		a.equipement[e.ID] = e
		a.parAdresse[e.Adresse] = e.ID
		a.etats[e.ID] = modele.Etat{}
		a.dispo[e.ID] = modele.Inconnue
	}
	co := mqtt.NewClientOptions().
		AddBroker(opts.Broker).
		SetClientID(opts.ClientID).
		SetUsername(opts.Utilisateur).
		SetPassword(opts.MotDePasse).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetOrderMatters(false).
		SetOnConnectHandler(func(c mqtt.Client) { a.abonner(c) }).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			log.Warn("connexion MQTT perdue : équipements injoignables jusqu'à la reconnexion", "erreur", err)
			a.toutInjoignable()
		})
	a.client = mqtt.NewClient(co)
	tok := a.client.Connect()
	if !tok.WaitTimeout(10 * time.Second) {
		return nil, fmt.Errorf("broker MQTT %s : délai de connexion dépassé", opts.Broker)
	}
	if err := tok.Error(); err != nil {
		return nil, fmt.Errorf("broker MQTT %s : %w", opts.Broker, err)
	}
	return a, nil
}

// Fermer coupe la connexion au broker.
func (a *Adaptateur) Fermer() { a.client.Disconnect(250) }

func (a *Adaptateur) abonner(c mqtt.Client) {
	filtres := map[string]byte{}
	for adr := range a.parAdresse {
		filtres[Racine+"/"+adr] = 0
		filtres[Racine+"/"+adr+"/availability"] = 0
	}
	if tok := c.SubscribeMultiple(filtres, a.recevoir); tok.WaitTimeout(5*time.Second) && tok.Error() != nil {
		a.log.Error("abonnement MQTT impossible", "erreur", tok.Error())
	}
	a.log.Info("connecté au broker MQTT", "equipements", len(a.parAdresse))
}

func (a *Adaptateur) recevoir(_ mqtt.Client, m mqtt.Message) {
	sujet := strings.TrimPrefix(m.Topic(), Racine+"/")
	if adr, ok := strings.CutSuffix(sujet, "/availability"); ok {
		if id, ok := a.parAdresse[adr]; ok {
			a.majDispo(id, lireDispo(m.Payload()))
		}
		return
	}
	id, ok := a.parAdresse[sujet]
	if !ok {
		return
	}
	var brut map[string]any
	if err := json.Unmarshal(m.Payload(), &brut); err != nil {
		a.log.Warn("message Zigbee2MQTT illisible", "sujet", m.Topic(), "erreur", err)
		return
	}
	a.majEtat(id, brut)
}

func lireDispo(p []byte) modele.Disponibilite {
	s := strings.TrimSpace(string(p))
	var v struct {
		State string `json:"state"`
	}
	if json.Unmarshal(p, &v) == nil && v.State != "" {
		s = v.State
	}
	switch s {
	case "online":
		return modele.Disponible
	case "offline":
		return modele.Injoignable
	}
	return modele.Inconnue
}

// toutInjoignable marque chaque équipement injoignable (broker perdu) ; les
// messages de disponibilité retenus les rétablissent à la reconnexion.
func (a *Adaptateur) toutInjoignable() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id := range a.dispo {
		a.dispo[id] = modele.Injoignable
	}
}

func (a *Adaptateur) majDispo(id string, d modele.Disponibilite) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dispo[id] = d
}

func (a *Adaptateur) majEtat(id string, brut map[string]any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	eq := a.equipement[id]
	recu := DepuisZ2M(eq, brut)
	a.misAJour[id] = time.Now()
	etat := a.etats[id]
	for c, v := range recu {
		etat[c] = v
	}
	// Un message d'état prouve que l'équipement répond.
	if a.dispo[id] == modele.Inconnue {
		a.dispo[id] = modele.Disponible
	}
	restantes := a.attentes[id][:0]
	for _, at := range a.attentes[id] {
		if v, ok := recu[at.capacite]; ok && modele.MemeValeur(at.valeur, v) {
			at.fin <- copie(etat)
			continue
		}
		restantes = append(restantes, at)
	}
	a.attentes[id] = restantes
}

func copie(e modele.Etat) modele.Etat {
	c := make(modele.Etat, len(e))
	for k, v := range e {
		c[k] = v
	}
	return c
}

// HorsInventaire renvoie les équipements vus mais non déclarés : l'adaptateur
// Zigbee2MQTT ne s'abonne qu'aux équipements déclarés, la liste est vide.
func (a *Adaptateur) HorsInventaire() []modele.Inconnu { return nil }

// Etat renvoie l'état connu, la disponibilité et l'heure du dernier message
// d'un équipement.
func (a *Adaptateur) Etat(id string) modele.Instantane {
	a.mu.Lock()
	defer a.mu.Unlock()
	return modele.Instantane{Etat: copie(a.etats[id]), Disponibilite: a.dispo[id], MisAJour: a.misAJour[id]}
}

// Commander envoie la commande et attend l'état confirmé par l'équipement.
// La valeur doit être normalisée (modele.NormaliserValeur).
func (a *Adaptateur) Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	a.mu.Lock()
	eq, ok := a.equipement[id]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("équipement %q inconnu", id)
	}
	if a.dispo[id] == modele.Injoignable {
		a.mu.Unlock()
		return nil, ErrInjoignable
	}
	memoire, _ := a.etats[id][modele.Niveau].(int)
	charge, capAccuse, valAccuse, err := VersZ2M(eq, c, v, memoire)
	if err != nil {
		a.mu.Unlock()
		return nil, err
	}
	// Une nouvelle commande remplace celle qui attend encore son accusé.
	for _, ancienne := range a.attentes[id] {
		close(ancienne.remplace)
	}
	at := &attente{capacite: capAccuse, valeur: valAccuse, fin: make(chan modele.Etat, 1), remplace: make(chan struct{})}
	a.attentes[id] = []*attente{at}
	a.mu.Unlock()

	defer a.retirer(id, at)
	// Un seul délai couvre la publication et l'accusé.
	fin := time.Now().Add(a.delaiAccuse)
	tok := a.client.Publish(Racine+"/"+eq.Adresse+"/set", 0, false, charge)
	if !tok.WaitTimeout(a.delaiAccuse) {
		return nil, ErrSansAccuse
	}
	if err := tok.Error(); err != nil {
		return nil, fmt.Errorf("%w : publication MQTT impossible : %v", ErrInjoignable, err)
	}
	minuterie := time.NewTimer(time.Until(fin))
	defer minuterie.Stop()
	select {
	case etat := <-at.fin:
		return etat, nil
	case <-at.remplace:
		return nil, ErrRemplacee
	case <-minuterie.C:
		return nil, ErrSansAccuse
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (a *Adaptateur) retirer(id string, cible *attente) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l := a.attentes[id]
	for i, at := range l {
		if at == cible {
			a.attentes[id] = append(l[:i], l[i+1:]...)
			return
		}
	}
}

// VersZ2M traduit une commande commune en charge Zigbee2MQTT et donne
// l'accusé attendu (capacité et valeur). Pour une lumière variable, l'état
// binaire et le niveau suivent docs/hub/modele-donnees.md : éteindre garde le
// niveau en mémoire, allumer y revient (100 % sans mémoire), un niveau de 1 à
// 100 allume à ce niveau, un niveau 0 vaut éteindre.
func VersZ2M(eq modele.Equipement, c modele.Capacite, v any, memoire int) (charge []byte, capAccuse modele.Capacite, valAccuse any, err error) {
	var m map[string]any
	switch c {
	case modele.Marche:
		capAccuse, valAccuse = modele.Marche, v
		switch {
		case !v.(bool):
			m = map[string]any{"state": "OFF"}
		case eq.Type == modele.Lumiere:
			if memoire <= 0 {
				memoire = 100
			}
			m = map[string]any{"state": "ON", "brightness": versLuminosite(memoire)}
		default:
			m = map[string]any{"state": "ON"}
		}
	case modele.Niveau:
		n := v.(int)
		if n == 0 {
			m, capAccuse, valAccuse = map[string]any{"state": "OFF"}, modele.Marche, false
		} else {
			m, capAccuse, valAccuse = map[string]any{"state": "ON", "brightness": versLuminosite(n)}, modele.Niveau, n
		}
	default:
		return nil, "", nil, fmt.Errorf("capacité %q non commandable par Zigbee2MQTT en story 1.1", c)
	}
	charge, err = json.Marshal(m)
	return charge, capAccuse, valAccuse, err
}

func versLuminosite(niveau int) int { return int(math.Round(float64(niveau) * 254 / 100)) }

// DepuisZ2M traduit un message d'état Zigbee2MQTT en capacités communes,
// limitées à celles de l'équipement. Ainsi un capteur qui publie la
// température et l'humidité donne une seule mesure (Devices_TempHumidity.lua).
func DepuisZ2M(eq modele.Equipement, brut map[string]any) modele.Etat {
	e := modele.Etat{}
	pose := func(c modele.Capacite, v any) {
		if eq.A(c) {
			e[c] = v
		}
	}
	if s, ok := brut["state"].(string); ok && (s == "ON" || s == "OFF") {
		pose(modele.Marche, s == "ON")
	}
	// Une luminosité nulle n'efface pas le niveau mémorisé.
	if f, ok := brut["brightness"].(float64); ok && f > 0 {
		pose(modele.Niveau, max(1, int(math.Round(f*100/254))))
	}
	if f, ok := brut["position"].(float64); ok {
		pose(modele.Position, int(math.Round(f)))
	}
	if f, ok := brut["current_heating_setpoint"].(float64); ok {
		pose(modele.Consigne, f)
	}
	if f, ok := brut["temperature"].(float64); ok {
		pose(modele.Temperature, f)
	}
	if f, ok := brut["humidity"].(float64); ok {
		pose(modele.Humidite, f)
	}
	if b, ok := brut["contact"].(bool); ok {
		pose(modele.Ouvert, !b)
	}
	return e
}
