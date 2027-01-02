// Package distant tient la liaison sortante du hub avec AWS IoT Core (E05) :
// il reçoit les commandes à distance, les fait exécuter par « commandes » et
// publie la réponse. Aucun port n'est ouvert (INV-2) et aucune erreur de la
// liaison n'arrête le hub (AD-8).
package distant

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// CleMesure est la mesure technique de la liaison (AD-11).
const (
	CleMesure   = "acces_distant"
	normale     = "normale"
	injoignable = "injoignable"
)

// Délais par défaut.
const (
	repriseMin   = time.Second
	repriseMax   = time.Minute
	delaiAlerte  = 5 * time.Minute
	signeDeVie   = 30 * time.Second
	connexionMax = 10 * time.Second
)

// Options de la liaison. Les délais nuls prennent leur valeur par défaut.
type Options struct {
	Reglages    Reglages
	Cle         secrets.Cle
	CheminCle   string
	HubID       string
	Equipements []modele.Equipement
	Commandes   *commandes.Service
	Alertes     *alertes.Registre
	// Servir fait traiter une requête par l'API locale : statut et corps JSON,
	// vide s'il n'y en a pas. « distant » ne dépend pas d'« api » (AD-19).
	Servir func(ctx context.Context, q Requete, recu time.Time) (int, []byte)
	// Role rend le rôle appliqué à cette personne, écrit au journal (E06 AD-62).
	Role func(sujet, role string) string
	// Personne que désigne un compte ; faux s'il est inconnu. Nil : le compte
	// est la personne.
	Personne func(compte string) (string, bool)
	// TicketAttendu répond au portier (E05 AD-55) ; nil : jamais.
	TicketAttendu func() bool
	Log           *slog.Logger

	RepriseMin, RepriseMax, DelaiAlerte time.Duration
}

// Liaison avec AWS.
type Liaison struct {
	o       Options
	annuler context.CancelFunc
	boucle  sync.WaitGroup

	mu       sync.Mutex
	ouverte  bool
	depuis   time.Time
	misAJour time.Time
	arret    bool
	encours  sync.WaitGroup // commandes reçues, menées jusqu'au bout (AD-4)
}

// Nouvelle prépare la liaison, fermée.
func Nouvelle(o Options) *Liaison {
	if o.RepriseMin == 0 {
		o.RepriseMin = repriseMin
	}
	if o.RepriseMax == 0 {
		o.RepriseMax = repriseMax
	}
	if o.DelaiAlerte == 0 {
		o.DelaiAlerte = delaiAlerte
	}
	return &Liaison{o: o, depuis: time.Now()}
}

// Demarrer lance la liaison sans attendre qu'elle s'ouvre.
func (l *Liaison) Demarrer() {
	ctx, annuler := context.WithCancel(context.Background())
	l.annuler = annuler
	l.boucle.Add(2)
	go func() { defer l.boucle.Done(); l.maintenir(ctx) }()
	go func() { defer l.boucle.Done(); l.surveiller(ctx) }()
}

// Arreter laisse finir les commandes reçues, publie leurs réponses puis ferme
// la liaison. À appeler avant de fermer les passerelles (E01 AD-11).
func (l *Liaison) Arreter() {
	l.mu.Lock()
	l.arret = true
	l.mu.Unlock()
	l.encours.Wait()
	l.annuler()
	l.boucle.Wait()
}

// Mesures donne l'état de la liaison (AD-11).
func (l *Liaison) Mesures() []modele.Mesure {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := modele.Mesure{Cle: CleMesure, Nom: "Accès distant", Etat: injoignable}
	if l.ouverte {
		m.Etat = normale
	}
	depuis := l.depuis.UTC()
	m.Depuis = &depuis
	if !l.misAJour.IsZero() {
		t := l.misAJour.UTC()
		m.MisAJour = &t
	}
	return []modele.Mesure{m}
}

func (l *Liaison) noter(ouverte bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.misAJour = time.Now()
	if ouverte != l.ouverte {
		l.ouverte, l.depuis = ouverte, l.misAJour
	}
}

// maintenir ouvre la liaison et la rouvre après chaque coupure, avec un délai
// qui double jusqu'à RepriseMax.
func (l *Liaison) maintenir(ctx context.Context) {
	attente, dernier := l.o.RepriseMin, ""
	for ctx.Err() == nil {
		client, perdue, err := l.connecter()
		if err != nil {
			l.noter(false)
			if err.Error() != dernier { // une panne qui dure n'est dite qu'une fois
				l.o.Log.Warn("accès distant : liaison impossible", "erreur", err)
				dernier = err.Error()
			}
		} else {
			l.noter(true)
			l.o.Log.Info("accès distant : liaison ouverte")
			attente, dernier = l.o.RepriseMin, ""
			select {
			case <-ctx.Done():
				client.Disconnect(250)
				l.noter(false)
				return
			case err := <-perdue:
				l.noter(false)
				l.o.Log.Info("accès distant : liaison coupée", "erreur", err)
				client.Disconnect(0)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(attente):
		}
		attente = min(2*attente, l.o.RepriseMax)
	}
}

// connecter relit la clé à chaque essai : « distant preparer » n'oblige pas à
// redémarrer le hub.
func (l *Liaison) connecter() (mqtt.Client, <-chan error, error) {
	privee, err := lireCle(l.o.Cle, l.o.CheminCle)
	if err != nil {
		return nil, nil, errors.Join(errors.New("clé de la liaison absente ou illisible (« nestor-ia-hub distant preparer »)"), err)
	}
	perdue := make(chan error, 1)
	o := mqtt.NewClientOptions().
		AddBroker(l.o.Reglages.URL).
		SetClientID(l.o.HubID).
		SetCleanSession(true). // aucune commande mise en attente (AD-1)
		SetAutoReconnect(false).
		SetKeepAlive(signeDeVie).
		SetConnectTimeout(connexionMax).
		SetOrderMatters(false).
		SetTLSConfig(&tls.Config{
			MinVersion:   tls.VersionTLS12,
			ServerName:   l.o.Reglages.Serveur,
			RootCAs:      l.o.Reglages.Autorites,
			Certificates: []tls.Certificate{{Certificate: [][]byte{l.o.Reglages.Certificat}, PrivateKey: privee}},
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) { perdue <- err }).
		// Les messages directs arrivent sans abonnement.
		SetDefaultPublishHandler(l.recevoir)
	client := mqtt.NewClient(o)
	t := client.Connect()
	if !t.WaitTimeout(connexionMax + time.Second) {
		client.Disconnect(0)
		return nil, nil, errors.New("délai de connexion dépassé")
	}
	if t.Error() != nil {
		return nil, nil, t.Error()
	}
	return client, perdue, nil
}

func (l *Liaison) recevoir(client mqtt.Client, m mqtt.Message) {
	assistant := m.Topic() == SujetAssistant(l.o.HubID)
	if (!assistant && m.Topic() != SujetCommandes(l.o.HubID)) || m.Retained() {
		return
	}
	l.mu.Lock()
	if l.arret {
		l.mu.Unlock()
		return
	}
	l.encours.Add(1)
	l.mu.Unlock()
	defer l.encours.Done()
	// La commande va jusqu'au bout même si la liaison tombe (AD-4) : le délai
	// d'accusé de la passerelle la borne.
	commandeID, rep := l.traiter(context.Background(), m.Payload(), assistant)
	if rep == nil {
		return
	}
	corps, err := json.Marshal(rep)
	if err != nil {
		l.o.Log.Error("accès distant : réponse illisible", "erreur", err)
		return
	}
	t := client.Publish(SujetReponses(l.o.HubID)+commandeID, 0, false, corps)
	if !t.WaitTimeout(connexionMax) || t.Error() != nil {
		l.o.Log.Warn("accès distant : réponse non publiée", "commandeId", commandeID, "erreur", t.Error())
	}
}

// surveiller tient l'alerte « accès distant coupé » : ouverte après
// DelaiAlerte, sauf si internet est déjà signalé coupé.
func (l *Liaison) surveiller(ctx context.Context) {
	t := time.NewTicker(min(l.o.DelaiAlerte/10+time.Millisecond, 10*time.Second))
	defer t.Stop()
	cible := &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}
	// internet_coupe vise la Freebox (presence) ; après son retour, le délai
	// repart : la reprise a le temps de se faire.
	internet := &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	var sansInternet time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		l.mu.Lock()
		ouverte, depuis := l.ouverte, l.depuis
		l.mu.Unlock()
		if l.o.Alertes.EstOuverte(alertes.InternetCoupe, internet) {
			sansInternet = time.Now()
		}
		if sansInternet.After(depuis) {
			depuis = sansInternet
		}
		switch {
		case ouverte:
			l.o.Alertes.Resoudre(alertes.AccesDistantCoupe, cible)
		case time.Since(depuis) >= l.o.DelaiAlerte:
			l.o.Alertes.Ouvrir(alertes.AccesDistantCoupe, cible, "La liaison avec AWS est coupée : l'accès distant ne répond pas.")
		}
	}
}
