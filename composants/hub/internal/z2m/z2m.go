// Package z2m pilote les équipements Zigbee2MQTT par le broker MQTT local
// (Mosquitto) : suivi de l'état et de la disponibilité, commande par le sujet
// `/set` et attente de l'accusé (E01-REQ-05, E01-REQ-06, E01-REQ-09). Il donne
// aussi la santé, la carte, le hors inventaire, les appuis de bouton et
// l'archive de Zigbee2MQTT (E04 AD-4 à AD-10).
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

// delaiAbonnement : attente de la confirmation du broker, puis d'un nouvel
// essai s'il a refusé (E01-REQ-60, AD-12).
const delaiAbonnement = 5 * time.Second

// delaiConnexion : durée d'un essai de connexion. Un broker en cours d'arrêt
// peut accepter la connexion sans jamais répondre : sans cette borne, paho
// attend 30 s avant le nouvel essai.
const delaiConnexion = 5 * time.Second

// refusAbonnement : code du broker pour un sujet refusé (MQTT 3.1.1, SUBACK).
const refusAbonnement = 0x80

type attente struct {
	depuis   time.Time // début de l'envoi : un état reçu avant ne confirme rien (AD-13)
	capacite modele.Capacite
	valeur   any
	fin      chan modele.Etat
	remplace chan struct{}
	coupe    chan struct{} // fermé quand le broker est perdu (ErrInjoignable)
}

// Adaptateur relie les équipements Zigbee2MQTT déclarés au broker MQTT.
type Adaptateur struct {
	client          mqtt.Client
	delaiAccuse     time.Duration
	delaiAbonnement time.Duration
	delaiPont       time.Duration
	log             *slog.Logger
	ferme           chan struct{}
	fermer          sync.Once

	mu         sync.Mutex
	equipement map[string]modele.Equipement // par id
	parAdresse map[string]string            // adresse -> id
	etats      map[string]modele.Etat
	dispo      map[string]modele.Disponibilite
	misAJour   map[string]time.Time // dernière émission (last_seen), jamais la réception
	piles      map[string]int
	attentes   map[string][]*attente
	connecte   bool                    // liaison ouverte et abonnement confirmé (AD-12)
	session    int                     // change à chaque connexion et à chaque perte du broker
	pont       modele.Disponibilite    // Zigbee2MQTT lui-même, d'après bridge/state
	appaires   []appaire               // bridge/devices ; nil : pas encore reçu
	vus        map[string]time.Time    // première vue d'un équipement non déclaré
	demandes   map[string]chan reponse // demandes à Zigbee2MQTT, par transaction
	appui      func(equipementID, appui string)
}

// Options de connexion.
type Options struct {
	Broker      string        // ex. tcp://127.0.0.1:1883
	ClientID    string        // ex. nestor-ia-hub
	Utilisateur string        // facultatif
	MotDePasse  string        // facultatif
	DelaiAccuse time.Duration // attente de l'accusé d'une commande
	// Initial : derniers états connus, repris au démarrage (AD-27). La
	// disponibilité reste inconnue jusqu'au premier message.
	Initial map[string]modele.Instantane
}

// Nouveau crée l'adaptateur et se connecte au broker en arrière-plan, sans fin
// : un broker absent ne retarde pas le hub, ses équipements sont injoignables
// (E04 AD-4). Seule une adresse de broker illisible est une erreur.
func Nouveau(opts Options, equipements []modele.Equipement, log *slog.Logger) (*Adaptateur, error) {
	if opts.DelaiAccuse <= 0 {
		opts.DelaiAccuse = 2 * time.Second
	}
	a := nouvelAdaptateur(opts.DelaiAccuse, equipements, log)
	a.restaurer(opts.Initial)
	co := mqtt.NewClientOptions().
		AddBroker(opts.Broker).
		SetClientID(opts.ClientID).
		SetUsername(opts.Utilisateur).
		SetPassword(opts.MotDePasse).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetConnectTimeout(delaiConnexion).
		SetOrderMatters(false).
		SetOnConnectHandler(func(c mqtt.Client) { a.abonner(c) }).
		SetConnectionLostHandler(func(c mqtt.Client, err error) {
			log.Warn("connexion MQTT perdue : équipements injoignables jusqu'à la reconnexion", "erreur", err)
			a.perdre(c.IsConnectionOpen)
		})
	if len(co.Servers) == 0 {
		return nil, fmt.Errorf("broker MQTT %q : adresse illisible (attendu : tcp://hôte:1883)", opts.Broker)
	}
	a.client = mqtt.NewClient(co)
	a.client.Connect()
	return a, nil
}

func nouvelAdaptateur(delaiAccuse time.Duration, equipements []modele.Equipement, log *slog.Logger) *Adaptateur {
	a := &Adaptateur{
		delaiAccuse:     delaiAccuse,
		delaiAbonnement: delaiAbonnement,
		delaiPont:       delaiPont,
		log:             log,
		ferme:           make(chan struct{}),
		equipement:      map[string]modele.Equipement{},
		parAdresse:      map[string]string{},
		etats:           map[string]modele.Etat{},
		dispo:           map[string]modele.Disponibilite{},
		misAJour:        map[string]time.Time{},
		piles:           map[string]int{},
		attentes:        map[string][]*attente{},
		pont:            modele.Inconnue,
		vus:             map[string]time.Time{},
		demandes:        map[string]chan reponse{},
	}
	for _, e := range equipements {
		a.equipement[e.ID] = e
		a.parAdresse[e.Adresse] = e.ID
		a.etats[e.ID] = modele.Etat{}
		a.dispo[e.ID] = modele.Inconnue
	}
	return a
}

// restaurer reprend les derniers états connus, sans rien envoyer.
func (a *Adaptateur) restaurer(initial map[string]modele.Instantane) {
	for id, i := range initial {
		if etat, ok := a.etats[id]; ok {
			for c, v := range i.Etat {
				etat[c] = v
			}
			a.misAJour[id] = i.MisAJour
		}
	}
}

// Fermer coupe la connexion au broker.
func (a *Adaptateur) Fermer() {
	a.fermer.Do(func() {
		close(a.ferme)
		a.client.Disconnect(250)
	})
}

// abonner s'abonne aux équipements à chaque connexion. Tant que le broker n'a
// pas confirmé, les équipements restent injoignables et l'abonnement est
// retenté : sans lui, le hub n'entendrait plus rien (AD-12).
func (a *Adaptateur) abonner(c mqtt.Client) {
	session := a.ouvrirSession()
	filtres := map[string]byte{sujetPont: 0, sujetAppaires: 0, sujetReponses + demandeCarte: 0, sujetReponses + demandeArchive: 0}
	for adr := range a.parAdresse {
		filtres[Racine+"/"+adr] = 0
		filtres[Racine+"/"+adr+"/availability"] = 0
	}
	for {
		essai := time.NewTimer(a.delaiAbonnement)
		err := attendreAbonnement(c.SubscribeMultiple(filtres, a.recevoir), a.delaiAbonnement)
		if err == nil {
			essai.Stop()
			if a.confirmer(session) {
				a.log.Info("connecté au broker MQTT", "equipements", len(a.parAdresse))
			}
			return
		}
		a.log.Error("abonnement MQTT non confirmé : équipements injoignables, nouvel essai", "erreur", err)
		select {
		case <-essai.C:
		case <-a.ferme:
			essai.Stop()
			return
		}
		if !a.enCours(session) {
			return // broker perdu : la reconnexion relance l'abonnement
		}
	}
}

func attendreAbonnement(tok mqtt.Token, delai time.Duration) error {
	if !tok.WaitTimeout(delai) {
		return fmt.Errorf("aucune confirmation du broker en %v", delai)
	}
	if err := tok.Error(); err != nil {
		return err
	}
	if abo, ok := tok.(interface{ Result() map[string]byte }); ok {
		for sujet, code := range abo.Result() {
			if code == refusAbonnement {
				return fmt.Errorf("sujet %s refusé par le broker", sujet)
			}
		}
	}
	return nil
}

// ouvrirSession clôt la connexion précédente et oublie ses disponibilités :
// chacune reprend au premier message reçu (E01-REQ-58).
func (a *Adaptateur) ouvrirSession() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.couper()
	a.pont = modele.Inconnue
	for id := range a.dispo {
		a.dispo[id] = modele.Inconnue
	}
	return a.session
}

// confirmer rend les équipements joignables si la connexion est toujours celle
// de l'abonnement.
func (a *Adaptateur) confirmer(session int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session != session {
		return false
	}
	a.connecte = true
	return true
}

func (a *Adaptateur) enCours(session int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.session == session
}

// perdre marque la perte du broker. paho signale la perte et la reconnexion
// sans ordre garanti : si la liaison est déjà rouverte, ouvrirSession a clos ou
// va clore l'ancienne, et la nouvelle ne doit pas être coupée.
func (a *Adaptateur) perdre(rouverte func() bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !rouverte() {
		a.couper()
	}
}

// couper clôt la connexion en cours et libère les commandes en attente
// d'accusé : elles ne le recevront plus (503 injoignable, comme deCONZ).
// Appelé sous a.mu.
func (a *Adaptateur) couper() {
	a.session++
	a.connecte = false
	for id, l := range a.attentes {
		for _, at := range l {
			close(at.coupe)
		}
		delete(a.attentes, id)
	}
	a.libererDemandes()
}

// disponibilite d'un équipement : aucun ne répond sans le broker ou sans
// Zigbee2MQTT. Appelé sous a.mu.
func (a *Adaptateur) disponibilite(id string) modele.Disponibilite {
	if !a.connecte || a.pont == modele.Injoignable {
		return modele.Injoignable
	}
	return a.dispo[id]
}

func (a *Adaptateur) recevoir(_ mqtt.Client, m mqtt.Message) {
	recu := time.Now()
	if a.recevoirPont(m.Topic(), m.Payload()) {
		return
	}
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
	a.majEtat(id, brut, recu, m.Retained())
	a.signalerAppui(id, brut, m.Retained())
}

// emisLe lit last_seen : date ISO 8601 ou millisecondes, selon le réglage de
// Zigbee2MQTT.
func emisLe(v any) (time.Time, bool) {
	switch v := v.(type) {
	case string:
		t, err := time.Parse(time.RFC3339, v)
		return t.UTC(), err == nil
	case float64:
		return time.UnixMilli(int64(v)).UTC(), v > 0
	}
	return time.Time{}, false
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

func (a *Adaptateur) majDispo(id string, d modele.Disponibilite) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dispo[id] = d
}

// majEtat fusionne un état reçu et libère les commandes qu'il confirme : celles
// envoyées avant sa réception recu, jamais par un message retenu (AD-13).
// L'état est daté de sa dernière émission : un message retenu n'est pas une
// preuve de vie (E04 AD-5).
func (a *Adaptateur) majEtat(id string, brut map[string]any, recu time.Time, retenu bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	eq := a.equipement[id]
	valeurs := DepuisZ2M(eq, brut)
	if t, ok := emisLe(brut["last_seen"]); ok {
		a.misAJour[id] = t
	}
	if f, ok := brut["battery"].(float64); ok {
		a.piles[id] = int(f)
	}
	etat := a.etats[id]
	for c, v := range valeurs {
		etat[c] = v
	}
	// Un message d'état en direct prouve que l'équipement répond.
	if !retenu && a.dispo[id] == modele.Inconnue {
		a.dispo[id] = modele.Disponible
	}
	restantes := a.attentes[id][:0]
	for _, at := range a.attentes[id] {
		if v, ok := valeurs[at.capacite]; ok && !retenu && !recu.Before(at.depuis) && modele.MemeValeur(at.valeur, v) {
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

// Etat renvoie l'état connu, la disponibilité et l'heure de la dernière
// émission d'un équipement.
func (a *Adaptateur) Etat(id string) modele.Instantane {
	a.mu.Lock()
	defer a.mu.Unlock()
	return modele.Instantane{Etat: copie(a.etats[id]), Disponibilite: a.disponibilite(id), MisAJour: a.misAJour[id]}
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
	// Pendant une reconnexion, la bibliothèque abandonne un message sans erreur.
	if a.disponibilite(id) == modele.Injoignable || !a.client.IsConnectionOpen() {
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
	at := &attente{
		depuis: time.Now(), capacite: capAccuse, valeur: valAccuse,
		fin: make(chan modele.Etat, 1), remplace: make(chan struct{}), coupe: make(chan struct{}),
	}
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
	case <-at.coupe:
		return nil, ErrInjoignable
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
