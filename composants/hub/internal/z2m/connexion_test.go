package z2m

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var muet = slog.New(slog.NewTextHandler(io.Discard, nil))

var lampe = modele.Equipement{ID: "l1", Type: modele.LumiereSwitch, Adresse: "lampe", Capacites: []modele.Capacite{modele.Marche}}

func demarrerBroker(t *testing.T, adresse string) *mochi.Server {
	t.Helper()
	b := mochi.New(&mochi.Options{Logger: muet})
	_ = b.AddHook(new(auth.AllowHook), nil)
	if err := b.AddListener(listeners.NewTCP(listeners.Config{ID: "t", Address: adresse})); err != nil {
		t.Fatal(err)
	}
	go func() { _ = b.Serve() }()
	return b
}

func adresseLibre(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// equipementReel joue la lampe : note les commandes reçues et répond ON.
func equipementReel(t *testing.T, adresse string, repond bool) (mqtt.Client, func() int) {
	t.Helper()
	c := mqtt.NewClient(mqtt.NewClientOptions().AddBroker("tcp://" + adresse).SetClientID("lampe"))
	if tok := c.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		t.Fatalf("connexion de la lampe : %v", tok.Error())
	}
	var mu sync.Mutex
	n := 0
	c.Subscribe(Racine+"/lampe/set", 0, func(c mqtt.Client, _ mqtt.Message) {
		mu.Lock()
		n++
		mu.Unlock()
		if repond {
			c.Publish(Racine+"/lampe", 0, false, `{"state":"ON"}`)
		}
	}).Wait()
	t.Cleanup(func() { c.Disconnect(50) })
	return c, func() int { mu.Lock(); defer mu.Unlock(); return n }
}

func attendreQue(t *testing.T, quoi string, vrai func() bool) {
	t.Helper()
	for fin := time.Now().Add(10 * time.Second); time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		if vrai() {
			return
		}
	}
	t.Fatalf("délai dépassé : %s", quoi)
}

// E01-REQ-58, E01-REQ-59 : broker coupé en pleine commande, puis relancé sans
// aucun message retenu.
func TestCoupureEtRetourDuBroker(t *testing.T) {
	adresse := adresseLibre(t)
	b := demarrerBroker(t, adresse)
	a, err := Nouveau(Options{Broker: "tcp://" + adresse, ClientID: "hub", DelaiAccuse: 8 * time.Second}, []modele.Equipement{lampe}, muet)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fermer()
	attendreQue(t, "abonnement confirmé", func() bool { return a.Etat("l1").Disponibilite == modele.Inconnue })

	enCours := make(chan error, 1)
	go func() {
		_, err := a.Commander(context.Background(), "l1", modele.Marche, true)
		enCours <- err
	}()
	attendreQue(t, "commande en attente", func() bool { a.mu.Lock(); defer a.mu.Unlock(); return len(a.attentes["l1"]) == 1 })
	_ = b.Close()
	select {
	case err := <-enCours:
		if !errors.Is(err, ErrInjoignable) {
			t.Fatalf("commande en attente à la coupure : %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("commande en attente non libérée à la coupure")
	}
	if d := a.Etat("l1").Disponibilite; d != modele.Injoignable {
		t.Fatalf("broker coupé : %s", d)
	}
	if _, err := a.Commander(context.Background(), "l1", modele.Marche, true); !errors.Is(err, ErrInjoignable) {
		t.Fatalf("commande broker coupé : %v", err)
	}

	b2 := demarrerBroker(t, adresse)
	defer b2.Close()
	lampeMQTT, recues := equipementReel(t, adresse, true)
	attendreQue(t, "reconnexion", func() bool { return a.Etat("l1").Disponibilite == modele.Inconnue })
	if n := recues(); n != 0 {
		t.Fatalf("%d commande(s) publiée(s) à la reprise", n)
	}
	lampeMQTT.Publish(Racine+"/lampe", 0, false, `{"state":"OFF"}`)
	attendreQue(t, "disponible au premier message", func() bool { return a.Etat("l1").Disponibilite == modele.Disponible })
	if e, err := a.Commander(context.Background(), "l1", modele.Marche, true); err != nil || e[modele.Marche] != true {
		t.Fatalf("commande après le retour : %v, %v", e, err)
	}
}

// E01-REQ-61 : ni un état reçu avant l'envoi, ni un message retenu ne
// confirment une commande ; un état postérieur la confirme.
func TestAccusePosterieurALEnvoi(t *testing.T) {
	a := nouvelAdaptateur(time.Second, []modele.Equipement{lampe}, muet)
	at := &attente{depuis: time.Now(), capacite: modele.Marche, valeur: true, fin: make(chan modele.Etat, 1)}
	a.attentes["l1"] = []*attente{at}
	allume := map[string]any{"state": "ON"}
	a.majEtat("l1", allume, at.depuis.Add(-time.Millisecond), false)
	a.majEtat("l1", allume, at.depuis.Add(time.Millisecond), true)
	if len(at.fin) != 0 {
		t.Fatal("commande confirmée par un état antérieur ou retenu")
	}
	a.majEtat("l1", allume, at.depuis.Add(time.Millisecond), false)
	if len(at.fin) != 1 {
		t.Fatal("commande non confirmée par l'état postérieur")
	}
}

// E01-REQ-61 : l'état demandé est déjà connu et retenu, l'équipement ne répond
// pas : la commande n'est pas confirmée.
func TestEtatAnterieurSansAccuse(t *testing.T) {
	adresse := adresseLibre(t)
	b := demarrerBroker(t, adresse)
	defer b.Close()
	c, recues := equipementReel(t, adresse, false)
	c.Publish(Racine+"/lampe", 0, true, `{"state":"ON"}`).Wait()
	attendreRangement(t, c)
	a, err := Nouveau(Options{Broker: "tcp://" + adresse, ClientID: "hub", DelaiAccuse: 300 * time.Millisecond}, []modele.Equipement{lampe}, muet)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fermer()
	attendreQue(t, "état retenu reçu", func() bool { return a.Etat("l1").Etat[modele.Marche] == true })
	if _, err := a.Commander(context.Background(), "l1", modele.Marche, true); !errors.Is(err, ErrSansAccuse) {
		t.Fatalf("erreur %v, sans accusé attendu", err)
	}
	if recues() != 1 {
		t.Fatalf("%d commande(s) reçue(s) par l'équipement", recues())
	}
}

// jetonAbonnement : réponse du broker à un abonnement (nil = jamais).
type jetonAbonnement struct {
	*mqtt.DummyToken
	muet  bool
	codes map[string]byte
}

func (j jetonAbonnement) WaitTimeout(d time.Duration) bool {
	if j.muet {
		time.Sleep(d)
	}
	return !j.muet
}
func (j jetonAbonnement) Result() map[string]byte { return j.codes }

type clientAbonnement struct {
	mqtt.Client
	reponses []jetonAbonnement
}

func (c *clientAbonnement) SubscribeMultiple(map[string]byte, mqtt.MessageHandler) mqtt.Token {
	r := c.reponses[0]
	c.reponses = c.reponses[1:]
	return r
}

// E01-REQ-60 : abonnement sans réponse, puis refusé : deux erreurs consignées,
// équipements injoignables, puis nouvel essai confirmé.
func TestAbonnementNonConfirme(t *testing.T) {
	var journal bytes.Buffer
	a := nouvelAdaptateur(time.Second, []modele.Equipement{lampe}, slog.New(slog.NewTextHandler(&journal, nil)))
	a.delaiAbonnement = 20 * time.Millisecond
	c := &clientAbonnement{reponses: []jetonAbonnement{{muet: true}, {codes: map[string]byte{"x": refusAbonnement}}, {}}}
	if d := a.Etat("l1").Disponibilite; d != modele.Injoignable {
		t.Fatalf("avant l'abonnement : %s", d)
	}
	a.abonner(c)
	if n := strings.Count(journal.String(), "level=ERROR"); n != 2 || len(c.reponses) != 0 {
		t.Fatalf("%d erreurs consignées, %d essais restants\n%s", n, len(c.reponses), journal.String())
	}
	if d := a.Etat("l1").Disponibilite; d != modele.Inconnue {
		t.Fatalf("après l'abonnement : %s", d)
	}
	// Broker perdu pendant l'abonnement : sa confirmation tardive ne compte pas.
	session := a.ouvrirSession()
	a.perdre(func() bool { return false })
	if a.confirmer(session) || a.Etat("l1").Disponibilite != modele.Injoignable {
		t.Fatal("abonnement d'une connexion perdue pris en compte")
	}
}

// AD-12 : signalée après la reconnexion, une perte ne coupe pas la nouvelle
// liaison ; la commande de l'ancienne est libérée à la reconnexion.
func TestPerteSignaleeApresReconnexion(t *testing.T) {
	a := nouvelAdaptateur(time.Second, []modele.Equipement{lampe}, muet)
	at := &attente{coupe: make(chan struct{})}
	a.attentes["l1"] = []*attente{at}
	session := a.ouvrirSession()
	select {
	case <-at.coupe:
	default:
		t.Fatal("commande de l'ancienne liaison non libérée")
	}
	a.perdre(func() bool { return true })
	if !a.confirmer(session) {
		t.Fatal("nouvelle liaison coupée par une perte signalée en retard")
	}
}

// E01-REQ-58 : une reconnexion acceptée par un broker qui s'arrête, sans
// réponse de sa part, n'empêche pas l'essai suivant.
func TestReconnexionApresBrokerMuet(t *testing.T) {
	adresse := adresseLibre(t)
	b := demarrerBroker(t, adresse)
	a, err := Nouveau(Options{Broker: "tcp://" + adresse, ClientID: "hub"}, []modele.Equipement{lampe}, muet)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fermer()
	attendreQue(t, "abonnement confirmé", func() bool { return a.Etat("l1").Disponibilite == modele.Inconnue })
	_ = b.Close()

	var silencieux net.Listener
	attendreQue(t, "port libéré", func() bool {
		silencieux, err = net.Listen("tcp", adresse)
		return err == nil
	})
	enSuspens, err := silencieux.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer enSuspens.Close()
	_ = silencieux.Close()

	b2 := demarrerBroker(t, adresse)
	defer b2.Close()
	attendreQue(t, "reconnexion", func() bool { return a.Etat("l1").Disponibilite == modele.Inconnue })
}
