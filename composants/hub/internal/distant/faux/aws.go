// Package faux joue AWS IoT Core pour les tests du hub : liaison MQTT en TLS
// avec certificat client, message direct au hub et lecture de sa réponse.
package faux

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"
)

// Erreurs d'envoi.
var (
	ErrAbsent      = errors.New("hub non connecté")
	ErrSansReponse = errors.New("aucune réponse du hub")
)

// AWS simulé.
type AWS struct {
	serveur *mochi.Server
	adresse string

	mu       sync.Mutex
	attentes map[string]chan []byte // par commandeId
	recus    [][]byte               // messages envoyés au hub et réponses
	fermer   sync.Once
}

// Demarrer écoute en TLS sur adresse et exige un certificat signé par
// autorite.
func Demarrer(adresse string, autorite *Autorite, serveur tls.Certificate) (*AWS, error) {
	clients := x509.NewCertPool()
	clients.AppendCertsFromPEM(autorite.PEM)
	a := &AWS{
		serveur:  mochi.New(&mochi.Options{InlineClient: true, Logger: slog.New(slog.DiscardHandler)}),
		attentes: map[string]chan []byte{},
	}
	if err := a.serveur.AddHook(new(auth.AllowHook), nil); err != nil {
		return nil, err
	}
	l := listeners.NewTCP(listeners.Config{ID: "tls", Address: adresse, TLSConfig: &tls.Config{
		MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{serveur},
		ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clients,
	}})
	if err := a.serveur.AddListener(l); err != nil {
		return nil, err
	}
	if err := a.serveur.Serve(); err != nil {
		return nil, err
	}
	a.adresse = l.Address()
	err := a.serveur.Subscribe("nestor-ia/+/reponses/+", 1, func(_ *mochi.Client, _ packets.Subscription, pk packets.Packet) {
		corps := append([]byte(nil), pk.Payload...)
		id := pk.TopicName[strings.LastIndex(pk.TopicName, "/")+1:]
		a.mu.Lock()
		defer a.mu.Unlock()
		a.recus = append(a.recus, corps)
		if c, ok := a.attentes[id]; ok {
			delete(a.attentes, id)
			c <- corps
		}
	})
	return a, err
}

// Adresse d'écoute réelle.
func (a *AWS) Adresse() string { return a.adresse }

// Fermer arrête le faux AWS.
func (a *AWS) Fermer() { a.fermer.Do(func() { _ = a.serveur.Close() }) }

func (a *AWS) client(hubID string) (*mochi.Client, bool) {
	c, ok := a.serveur.Clients.Get(hubID)
	if !ok || c.Closed() {
		return nil, false
	}
	return c, true
}

// Connecte dit si le hub tient sa liaison.
func (a *AWS) Connecte(hubID string) bool {
	_, ok := a.client(hubID)
	return ok
}

// Envoyer remet un message direct au hub, sans file d'attente.
func (a *AWS) Envoyer(hubID, sujet string, corps []byte) error {
	c, ok := a.client(hubID)
	if !ok {
		return ErrAbsent
	}
	a.mu.Lock()
	a.recus = append(a.recus, append([]byte(nil), corps...))
	a.mu.Unlock()
	return c.WritePacket(packets.Packet{
		FixedHeader: packets.FixedHeader{Type: packets.Publish}, ProtocolVersion: c.Properties.ProtocolVersion,
		TopicName: sujet, Payload: corps,
	})
}

// Commander envoie une commande et attend la réponse portant ce commandeId.
func (a *AWS) Commander(hubID, commandeID string, corps []byte, delai time.Duration) ([]byte, error) {
	return a.CommanderSur("nestor-ia/"+hubID+"/commandes", hubID, commandeID, corps, delai)
}

// CommanderSur fait comme Commander, sur le sujet donné (celui de l'assistant).
func (a *AWS) CommanderSur(sujet, hubID, commandeID string, corps []byte, delai time.Duration) ([]byte, error) {
	c := make(chan []byte, 1)
	a.mu.Lock()
	a.attentes[commandeID] = c
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.attentes, commandeID)
		a.mu.Unlock()
	}()
	if err := a.Envoyer(hubID, sujet, corps); err != nil {
		return nil, err
	}
	select {
	case r := <-c:
		return r, nil
	case <-time.After(delai):
		return nil, ErrSansReponse
	}
}

// Messages renvoie tout ce qui est passé par le faux AWS.
func (a *AWS) Messages() [][]byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([][]byte(nil), a.recus...)
}

// ServeHTTP pilote le faux AWS de la pile de tests : POST /commandes/{hubId}
// envoie le corps (qui porte commandeId) et renvoie la réponse du hub.
func (a *AWS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	hubID, ok := strings.CutPrefix(r.URL.Path, "/commandes/")
	if !ok || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	corps, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	var c struct {
		CommandeID string `json:"commandeId"`
	}
	if err == nil {
		err = json.Unmarshal(corps, &c)
	}
	if err != nil {
		http.Error(w, "commande illisible", http.StatusBadRequest)
		return
	}
	rep, err := a.Commander(hubID, c.CommandeID, corps, 7*time.Second)
	switch {
	case errors.Is(err, ErrAbsent):
		http.Error(w, err.Error(), http.StatusNotFound)
	case err != nil:
		http.Error(w, err.Error(), http.StatusGatewayTimeout)
	default:
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(rep)
	}
}
