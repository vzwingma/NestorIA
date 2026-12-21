package deconz

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const cleTest = "cle-secrete-0123456789"

// Équipements deconz de tests/config/, servis par les données fixes du faux.
var (
	lumiere   = equipement("lumiere", modele.Lumiere, "00:17:88:01:00:00:00:01-0b")
	prise     = equipement("prise", modele.Prise, "54:ef:44:10:00:00:00:02-01")
	climat    = equipement("climat", modele.CapteurClimat, "00:15:8d:00:00:00:00:03-01")
	ouverture = equipement("ouverture", modele.CapteurOuverture, "00:15:8d:00:00:00:00:04-01")
)

func equipement(id string, t modele.Type, adr string) modele.Equipement {
	caps, _ := modele.CapacitesDe(t)
	return modele.Equipement{ID: id, Nom: id, Type: t, Protocole: Protocole, Adresse: adr, Capacites: caps}
}

func demarrer(t *testing.T, delai time.Duration) (*Adaptateur, *faux.Faux) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f := faux.Nouveau(cleTest, log)
	return demarrerSur(t, delai, f, httptest.NewServer(f))
}

// demarrerSur connecte un adaptateur au faux f servi par ts.
func demarrerSur(t *testing.T, delai time.Duration, f *faux.Faux, ts *httptest.Server) (*Adaptateur, *faux.Faux) {
	t.Helper()
	t.Cleanup(ts.Close)
	f.DefinirPortWebSocket(ts.Listener.Addr().(*net.TCPAddr).Port)
	a := connecter(t, delai, ts.URL)
	attendre(t, func() bool { return a.Etat(lumiere.ID).Disponibilite == modele.Disponible }, "connexion au faux deCONZ")
	return a, f
}

func connecter(t *testing.T, delai time.Duration, url string) *Adaptateur {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := Nouveau(Options{URL: url, Cle: cleTest, DelaiAccuse: delai},
		[]modele.Equipement{lumiere, prise, climat, ouverture}, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Fermer)
	return a
}

func attendre(t *testing.T, ok func() bool, quoi string) {
	t.Helper()
	fin := time.Now().Add(5 * time.Second)
	for time.Now().Before(fin) {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("délai dépassé : %s", quoi)
}

func oui() *bool { b := true; return &b }
func non() *bool { b := false; return &b }

// E01-REQ-35 : allumer une lumière variable au niveau mémorisé (40 %) envoie
// {on: true, bri: 102} et répond à l'événement du flux qui porte on: true.
// Parité dzVents (E01-REQ-34) : règle du niveau mémorisé reprise de
// getLevelFromState (global_data.lua) : éteindre garde le niveau, allumer y revient.
func TestAllumerLumiereNiveauMemorise(t *testing.T) {
	a, f := demarrer(t, 2*time.Second)
	if n := a.Etat(lumiere.ID).Etat[modele.Niveau]; n != 40 {
		t.Fatalf("niveau mémorisé relu : %v, attendu 40", n)
	}
	etat, err := a.Commander(context.Background(), lumiere.ID, modele.Marche, true)
	if err != nil {
		t.Fatal(err)
	}
	if etat[modele.Marche] != true || etat[modele.Niveau] != 40 {
		t.Fatalf("état confirmé %v", etat)
	}
	j := f.Journal()
	der := j[len(j)-1]
	if der.Methode != "PUT" || der.Chemin != "/api/***/lights/1/state" || der.Corps != `{"bri":102,"on":true}` {
		t.Fatalf("requête %+v", der)
	}
	// Niveau 70 puis éteindre : la mémoire reste à 70.
	if etat, err = a.Commander(context.Background(), lumiere.ID, modele.Niveau, 70); err != nil || etat[modele.Niveau] != 70 {
		t.Fatalf("niveau 70 : %v %v", etat, err)
	}
	if etat, err = a.Commander(context.Background(), lumiere.ID, modele.Niveau, 0); err != nil || etat[modele.Marche] != false || etat[modele.Niveau] != 70 {
		t.Fatalf("niveau 0 : %v %v", etat, err)
	}
	// Prise : on seul.
	if etat, err = a.Commander(context.Background(), prise.ID, modele.Marche, true); err != nil || etat[modele.Marche] != true {
		t.Fatalf("prise : %v %v", etat, err)
	}
	if j := f.Journal(); j[len(j)-1].Corps != `{"on":true}` {
		t.Fatalf("prise : %+v", j[len(j)-1])
	}
}

// deCONZ n'émet rien quand l'état ne change pas : la réponse au PUT confirme.
func TestCommandeSansChangement(t *testing.T) {
	a, _ := demarrer(t, 500*time.Millisecond)
	if _, err := a.Commander(context.Background(), prise.ID, modele.Marche, false); err != nil {
		t.Fatalf("prise déjà éteinte : %v", err)
	}
}

// E01-REQ-35 : flux muet, 504 sans accusé.
func TestSansAccuse(t *testing.T) {
	a, f := demarrer(t, 300*time.Millisecond)
	f.Regler(faux.Reglages{Muet: oui()})
	debut := time.Now()
	_, err := a.Commander(context.Background(), lumiere.ID, modele.Marche, true)
	if !errors.Is(err, modele.ErrSansAccuse) {
		t.Fatalf("erreur %v", err)
	}
	if d := time.Since(debut); d < 300*time.Millisecond || d > time.Second {
		t.Fatalf("délai %v", d)
	}
}

// E01-REQ-35 : ressource injoignable ou erreur deCONZ, 503.
func TestInjoignable(t *testing.T) {
	a, f := demarrer(t, time.Second)
	f.Changer("lights", "2", map[string]any{"reachable": false}, nil)
	attendre(t, func() bool { return a.Etat(prise.ID).Disponibilite == modele.Injoignable }, "prise injoignable")
	if _, err := a.Commander(context.Background(), prise.ID, modele.Marche, true); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("erreur %v", err)
	}
	f.Regler(faux.Reglages{ErreurPut: oui()})
	_, err := a.Commander(context.Background(), lumiere.ID, modele.Marche, true)
	if !errors.Is(err, modele.ErrInjoignable) || strings.Contains(err.Error(), cleTest) {
		t.Fatalf("erreur %v", err)
	}
	f.Changer("sensors", "1", nil, map[string]any{"reachable": false})
	attendre(t, func() bool { return a.Etat(climat.ID).Disponibilite == modele.Injoignable }, "capteur injoignable")
}

// E01-REQ-36 : un changement venu d'ailleurs (Domoticz) suit dans le hub.
func TestChangementExterne(t *testing.T) {
	a, f := demarrer(t, time.Second)
	f.Changer("lights", "1", map[string]any{"on": true, "bri": 254}, nil)
	attendre(t, func() bool {
		e := a.Etat(lumiere.ID).Etat
		return e[modele.Marche] == true && e[modele.Niveau] == 100
	}, "lumière allumée à 100 %")
	f.Changer("sensors", "4", map[string]any{"open": true}, nil)
	attendre(t, func() bool { return a.Etat(ouverture.ID).Etat[modele.Ouvert] == true }, "ouverture")
}

// E01-REQ-36, AD-4 : flux coupé, équipements injoignables ; reconnexion puis relecture.
func TestFluxCoupe(t *testing.T) {
	a, f := demarrer(t, time.Second)
	f.Regler(faux.Reglages{RefuserFlux: oui(), CouperFlux: true})
	attendre(t, func() bool { return a.Etat(climat.ID).Disponibilite == modele.Injoignable }, "équipements injoignables")
	if _, err := a.Commander(context.Background(), lumiere.ID, modele.Marche, true); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("commande pendant la coupure : %v", err)
	}
	// Changement pendant la coupure : vu à la relecture.
	f.Changer("lights", "2", map[string]any{"on": true}, nil)
	avant := len(f.Journal())
	f.Regler(faux.Reglages{RefuserFlux: non()})
	attendre(t, func() bool { return a.Etat(prise.ID).Disponibilite == modele.Disponible }, "reconnexion")
	if a.Etat(prise.ID).Etat[modele.Marche] != true {
		t.Fatal("état non relu après reconnexion")
	}
	lus := map[string]bool{}
	for _, r := range f.Journal()[avant:] {
		lus[r.Methode+" "+r.Chemin] = true
	}
	if !lus["GET /api/***/lights"] || !lus["GET /api/***/sensors"] {
		t.Fatalf("relecture absente : %v", lus)
	}
}

// Une nouvelle commande remplace celle qui attend encore son accusé.
func TestCommandeRemplacee(t *testing.T) {
	f := faux.Nouveau(cleTest, nil)
	recu, liberer := make(chan struct{}), make(chan struct{})
	var puts atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/lights/1/state") && puts.Add(1) == 1 {
			close(recu)
			<-liberer
		}
		f.ServeHTTP(w, r)
	}))
	a, _ := demarrerSur(t, 4*time.Second, f, ts)
	// Fermer la barrière avant la fermeture du serveur, même en cas d'échec.
	t.Cleanup(func() { ouvrir(liberer) })
	premiere := commanderEnFond(a, lumiere.ID, modele.Marche, true)
	recevoir(t, recu)
	// Un autre appareil n'attend pas le PUT retenu.
	if _, err := a.Commander(context.Background(), prise.ID, modele.Marche, true); err != nil {
		t.Fatal(err)
	}
	intermediaire := commanderEnFond(a, lumiere.ID, modele.Niveau, 20)
	if r := recevoir(t, premiere); !errors.Is(r.err, modele.ErrRemplacee) {
		t.Fatalf("première : %+v", r)
	}
	derniere := commanderEnFond(a, lumiere.ID, modele.Marche, false)
	if r := recevoir(t, intermediaire); !errors.Is(r.err, modele.ErrRemplacee) {
		t.Fatalf("commande en file : %+v", r)
	}
	if n := puts.Load(); n != 1 {
		t.Errorf("%d PUT avant la libération du premier", n)
	}
	ouvrir(liberer)
	if r := recevoir(t, derniere); r.err != nil || r.etat[modele.Marche] != false {
		t.Fatalf("dernière commande : %+v", r)
	}
	var commandes []string
	for _, r := range f.Journal() {
		if r.Chemin == "/api/***/lights/1/state" {
			commandes = append(commandes, r.Corps)
		}
	}
	if strings.Join(commandes, ",") != `{"bri":102,"on":true},{"on":false}` {
		t.Fatalf("ordre des PUT de la lumière : %v", commandes)
	}
}

func ouvrir(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

func recevoir[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("délai dépassé en attendant l'étape du test")
		var zero T
		return zero
	}
}

type resultatCommande struct {
	etat modele.Etat
	err  error
}

func commanderEnFond(a *Adaptateur, id string, c modele.Capacite, v any) <-chan resultatCommande {
	ch := make(chan resultatCommande, 1)
	go func() {
		etat, err := a.Commander(context.Background(), id, c, v)
		ch <- resultatCommande{etat, err}
	}()
	return ch
}

// E01-REQ-51, E01-REQ-52 : un capteur climat rassemble température et
// humidité (÷ 100) ; la pression est ignorée. Parité dzVents (E01-REQ-34) :
// Devices_TempHumidity.lua fusionnait température et humidité d'un capteur
// Xiaomi en un dispositif par pièce.
func TestCapteurClimat(t *testing.T) {
	a, _ := demarrer(t, time.Second)
	i := a.Etat(climat.ID)
	if i.Etat[modele.Temperature] != 21.5 || i.Etat[modele.Humidite] != 48.0 || len(i.Etat) != 2 {
		t.Fatalf("mesure %v", i.Etat)
	}
	if !i.MisAJour.Equal(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("misAJour %v", i.MisAJour)
	}
	if _, err := a.Commander(context.Background(), climat.ID, modele.Marche, true); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("capteur commandé : %v", err)
	}
}

// E01-REQ-39, E01-REQ-52 : ressources non déclarées publiées une fois par
// adresse ; pression, passerelle et capteurs virtuels absents.
func TestHorsInventaire(t *testing.T) {
	a, _ := demarrer(t, time.Second)
	h := a.HorsInventaire()
	if len(h) != 2 {
		t.Fatalf("2 équipements hors inventaire attendus : %+v", h)
	}
	if h[0].UniqueID != "00:15:8d:00:00:00:00:05-01" || h[0].Modele != "lumi.remote.b1acn01" || h[0].Protocole != "deconz" ||
		h[1].UniqueID != "00:17:88:01:00:00:00:06-0b" || h[1].NomPasserelle != "Lampe inconnue" || h[1].VuLe.IsZero() {
		t.Fatalf("hors inventaire %+v", h)
	}
}

// E01-REQ-38, AD-5 : le client ne fait que des GET et des PUT …/lights/<id>/state.
func TestLectureEtEtatSeulement(t *testing.T) {
	a, f := demarrer(t, time.Second)
	_, _ = a.Commander(context.Background(), lumiere.ID, modele.Marche, true)
	for _, r := range f.Journal() {
		if r.Methode == "GET" || (r.Methode == "PUT" && strings.HasPrefix(r.Chemin, "/api/***/lights/") && strings.HasSuffix(r.Chemin, "/state")) {
			continue
		}
		t.Errorf("requête interdite vers deCONZ : %+v", r)
	}
}

// AD-6 : la clé n'apparaît dans aucune erreur.
func TestCleMasquee(t *testing.T) {
	c := &client{base: "http://127.0.0.1:1", cle: cleTest, http: &httptestClient}
	err := c.lire(context.Background(), "/lights", &map[string]any{})
	if err == nil || strings.Contains(err.Error(), cleTest) || !strings.Contains(err.Error(), "***") {
		t.Fatalf("erreur %v", err)
	}
	err = c.commanderEtat(context.Background(), "1", map[string]any{"on": true})
	if err == nil || strings.Contains(err.Error(), cleTest) {
		t.Fatalf("erreur %v", err)
	}
	// Mauvaise clé : erreur deCONZ « unauthorized user », clé masquée.
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ts := httptest.NewServer(faux.Nouveau("autre", log))
	defer ts.Close()
	c.base = ts.URL
	err = c.lire(context.Background(), "/config", &map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "unauthorized") || strings.Contains(err.Error(), cleTest) {
		t.Fatalf("erreur %v", err)
	}
}

func TestOptionsInvalides(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := Nouveau(Options{URL: "192.168.1.83:9102", Cle: "x"}, nil, log); err == nil {
		t.Fatal("URL sans schéma acceptée")
	}
	if _, err := Nouveau(Options{URL: "http://192.168.1.83:9102"}, nil, log); err == nil {
		t.Fatal("clé absente acceptée")
	}
}

// Un équipement à plusieurs ressources : une heure plus ancienne venue de
// l'une d'elles ne fait pas reculer misAJour.
func TestMisAJourNeReculePas(t *testing.T) {
	a, _ := demarrer(t, time.Second)
	avant := a.Etat(climat.ID).MisAJour
	r := &relectures{}
	a.traiter(r, []byte(`{"t":"event","e":"changed","r":"sensors","id":"2","state":{"humidity":5000,"lastupdated":"2026-12-19T11:00:00"}}`), a.horodater())
	plusTard := avant.Add(time.Hour)
	a.traiter(r, []byte(`{"t":"event","e":"changed","r":"sensors","id":"1","state":{"temperature":1900,"lastupdated":"2026-12-19T10:30:00"}}`), a.horodater())
	a.traiter(r, []byte(`{"t":"event","e":"changed","r":"sensors","id":"1","state":{"temperature":1800,"lastupdated":"2026-12-19T10:15:00"}}`), a.horodater())
	if i := a.Etat(climat.ID); !i.MisAJour.Equal(plusTard) || i.Etat[modele.Temperature] != 19.0 || i.Etat[modele.Humidite] != 50.0 {
		t.Fatalf("misAJour %v (avant %v), état %v", i.MisAJour, avant, i.Etat)
	}
}

// AD-13, E01-REQ-61 : un état reçu avant l'envoi ne confirme rien ; un état
// postérieur confirme.
func TestAccusePosterieurALEnvoi(t *testing.T) {
	a, _ := demarrer(t, time.Second)
	avant, envoi, apres := a.horodater(), a.horodater(), a.horodater()
	at := &attente{depuis: envoi.heure, ordreEnvoi: envoi.ordre, lumiere: "1", attendu: modele.Etat{modele.Marche: true},
		observes: modele.Etat{}, fin: make(chan struct{}), annule: make(chan struct{})}
	a.mu.Lock()
	a.attentes[lumiere.ID] = at
	a.mu.Unlock()
	allumee := []byte(`{"t":"event","e":"changed","r":"lights","id":"1","state":{"on":true}}`)
	a.traiter(&relectures{}, allumee, reception{heure: at.depuis, ordre: avant.ordre})
	select {
	case <-at.fin:
		t.Fatal("commande confirmée par un état antérieur")
	default:
	}
	a.traiter(&relectures{}, allumee, reception{heure: at.depuis, ordre: apres.ordre})
	recevoir(t, at.fin)
}

// Flux coupé pendant l'attente de l'accusé : 503 injoignable, pas 504.
func TestCoupurePendantAttente(t *testing.T) {
	f := faux.Nouveau(cleTest, nil)
	recu, liberer := make(chan struct{}), make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			close(recu)
			<-liberer
		}
		f.ServeHTTP(w, r)
	}))
	a, _ := demarrerSur(t, 3*time.Second, f, ts)
	t.Cleanup(func() { ouvrir(liberer) })
	commande := commanderEnFond(a, prise.ID, modele.Marche, false) // déjà éteinte
	recevoir(t, recu)
	f.Regler(faux.Reglages{RefuserFlux: oui(), CouperFlux: true})
	if r := recevoir(t, commande); !errors.Is(r.err, modele.ErrInjoignable) || r.etat != nil {
		t.Fatalf("coupure pendant le PUT : %+v", r)
	}
}

// État « déjà atteint » avant le PUT, mais un événement contraire arrive
// pendant le PUT : la commande attend son événement et ne renvoie pas un état
// contradictoire.
func TestDejaAtteintPuisEvenementContraire(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f := faux.Nouveau(cleTest, log)
	d := 200
	f.Regler(faux.Reglages{DelaiMs: &d})
	var ref atomic.Pointer[Adaptateur]
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/lights/2/state") {
			// Domoticz allume la prise pendant le PUT d'extinction.
			f.Changer("lights", "2", map[string]any{"on": true}, nil)
			for fin := time.Now().Add(2 * time.Second); time.Now().Before(fin) && ref.Load().Etat(prise.ID).Etat[modele.Marche] != true; {
				time.Sleep(10 * time.Millisecond)
			}
		}
		f.ServeHTTP(w, r)
	}))
	a, _ := demarrerSur(t, 2*time.Second, f, ts)
	ref.Store(a)
	if a.Etat(prise.ID).Etat[modele.Marche] != false {
		t.Fatal("prise éteinte attendue au départ")
	}
	etat, err := a.Commander(context.Background(), prise.ID, modele.Marche, false)
	if err != nil || etat[modele.Marche] != false {
		t.Fatalf("état %v, erreur %v", etat, err)
	}
}

// websocketport absent ou nul : erreur claire, pas de connexion à ws://hôte:0.
func TestPortWebSocketAbsent(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ts := httptest.NewServer(faux.Nouveau(cleTest, log)) // port WebSocket non défini : 0
	defer ts.Close()
	a, err := Nouveau(Options{URL: ts.URL, Cle: cleTest}, nil, log)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fermer()
	if _, err := a.session(context.Background()); err == nil || !strings.Contains(err.Error(), "websocketport") {
		t.Fatalf("erreur %v", err)
	}
}

// Adresse du flux : IPv6 entre crochets, https vers wss, port nul refusé.
func TestURLFlux(t *testing.T) {
	for base, attendu := range map[string]string{
		"http://192.168.1.83:9102": "ws://192.168.1.83:9143",
		"http://[fe80::1]:9102":    "ws://[fe80::1]:9143",
		"https://deconz.local":     "wss://deconz.local:9143",
	} {
		if u, err := urlFlux(base, 9143); err != nil || u != attendu {
			t.Errorf("%s : %q %v, attendu %q", base, u, err, attendu)
		}
	}
	if _, err := urlFlux("http://192.168.1.83:9102", 0); err == nil {
		t.Fatal("port 0 accepté")
	}
}

// URL deCONZ en IPv6 : le flux se connecte (si la machine a IPv6).
func TestFluxIPv6(t *testing.T) {
	l, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 indisponible : %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f := faux.Nouveau(cleTest, log)
	ts := httptest.NewUnstartedServer(f)
	ts.Listener.Close()
	ts.Listener = l
	ts.Start()
	demarrerSur(t, time.Second, f, ts)
}

func TestPortWebSocketDistinct(t *testing.T) {
	f := faux.Nouveau(cleTest, nil)
	rest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.NotFound(w, r)
			return
		}
		f.ServeHTTP(w, r)
	}))
	t.Cleanup(rest.Close)
	flux := httptest.NewServer(f)
	t.Cleanup(flux.Close)
	f.DefinirPortWebSocket(flux.Listener.Addr().(*net.TCPAddr).Port)
	a := connecter(t, time.Second, rest.URL)
	attendre(t, func() bool { return a.Etat(lumiere.ID).Disponibilite == modele.Disponible }, "port du flux distinct")
	if _, err := a.Commander(t.Context(), lumiere.ID, modele.Marche, true); err != nil {
		t.Fatal(err)
	}
}

func TestCommandeSansChangementReponseInvalide(t *testing.T) {
	var redirections atomic.Int32
	cible := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirections.Add(1)
		_, _ = io.WriteString(w, `[{"success":{"/lights/2/state/on":false}}]`)
	}))
	t.Cleanup(cible.Close)
	for _, cas := range []struct{ nom, corps string }{
		{"redirection", ""},
		{"json tronqué", `[{"success":`},
		{"succès vide", `[{"success":{}}]`},
		{"mauvaise ressource", `[{"success":{"/lights/1/state/on":false}}]`},
		{"mauvaise valeur", `[{"success":{"/lights/2/state/on":true}}]`},
		{"refus dans HTTP 200", `[{"success":{"/lights/2/state/on":false}},{"error":{"type":201}}]`},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			f := faux.Nouveau(cleTest, nil)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					f.ServeHTTP(w, r)
				} else if cas.corps == "" {
					http.Redirect(w, r, cible.URL+r.URL.Path, http.StatusTemporaryRedirect)
				} else {
					_, _ = io.WriteString(w, cas.corps)
				}
			}))
			a, _ := demarrerSur(t, time.Second, f, ts)
			if _, err := a.Commander(t.Context(), prise.ID, modele.Marche, false); !errors.Is(err, modele.ErrInjoignable) {
				t.Fatalf("réponse invalide : %v", err)
			}
		})
	}
	if redirections.Load() != 0 {
		t.Fatal("le client deCONZ a suivi la redirection")
	}
}

func TestAccuseEvenementiel(t *testing.T) {
	for _, cas := range []string{"instantané concordant", "rallumage au mauvais niveau", "niveau déjà connu"} {
		t.Run(cas, func(t *testing.T) {
			f := faux.Nouveau(cleTest, nil)
			f.Regler(faux.Reglages{Muet: oui()})
			putTermine := make(chan struct{})
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				f.ServeHTTP(w, r)
				if r.Method == http.MethodPut {
					close(putTermine)
				}
			}))
			a, _ := demarrerSur(t, time.Second, f, ts)
			commande := commanderEnFond(a, lumiere.ID, modele.Marche, true)
			recevoir(t, putTermine)
			f.Regler(faux.Reglages{Muet: non()})
			switch cas {
			case "instantané concordant":
				f.Ajouter("lights", "99", map[string]any{"uniqueid": "00:17:88:01:00:00:00:99-0b"})
				attendre(t, func() bool { return len(a.HorsInventaire()) == 3 }, "relecture à chaud")
				if a.Etat(lumiere.ID).Etat[modele.Marche] != true {
					t.Fatal("l'instantané concordant n'a pas été appliqué")
				}
			case "niveau déjà connu":
				f.Changer("lights", "1", map[string]any{"on": true}, nil)
				r := recevoir(t, commande)
				if r.err != nil || r.etat[modele.Marche] != true || r.etat[modele.Niveau] != 40 {
					t.Fatalf("rallumage au niveau déjà connu : %+v", r)
				}
				return
			case "rallumage au mauvais niveau":
				f.Changer("lights", "1", map[string]any{"on": true, "bri": 254.0}, nil)
				attendre(t, func() bool { return a.Etat(lumiere.ID).Etat[modele.Niveau] == 100 }, "événement du niveau erroné")
			}
			if r := recevoir(t, commande); !errors.Is(r.err, modele.ErrSansAccuse) {
				t.Fatalf("confirmation indue : %+v", r)
			}
		})
	}
}

func TestRelectureNeBloquePasLeFlux(t *testing.T) {
	for _, initiale := range []bool{true, false} {
		nom := "à chaud"
		if initiale {
			nom = "initiale"
		}
		t.Run(nom, func(t *testing.T) {
			f := faux.Nouveau(cleTest, nil)
			capture, liberer := make(chan struct{}), make(chan struct{})
			var bloquer atomic.Bool
			bloquer.Store(initiale)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/sensors") && bloquer.Swap(false) {
					rec := httptest.NewRecorder()
					f.ServeHTTP(rec, r)
					close(capture)
					<-liberer
					_, _ = w.Write(rec.Body.Bytes())
					return
				}
				f.ServeHTTP(w, r)
			}))
			t.Cleanup(ts.Close)
			f.DefinirPortWebSocket(ts.Listener.Addr().(*net.TCPAddr).Port)
			a := connecter(t, time.Second, ts.URL)
			t.Cleanup(func() { ouvrir(liberer) })
			if !initiale {
				attendre(t, func() bool { return a.Etat(lumiere.ID).Disponibilite == modele.Disponible }, "connexion")
				bloquer.Store(true)
				f.Ajouter("lights", "99", map[string]any{"uniqueid": "00:17:88:01:00:00:00:99-0b"})
			}
			recevoir(t, capture)
			f.Changer("sensors", "1", map[string]any{"temperature": 2300.0, "lastupdated": "2026-12-19T10:01:00"}, nil)
			if !initiale {
				attendre(t, func() bool { return a.Etat(climat.ID).Etat[modele.Temperature] == 23.0 }, "mesure pendant la relecture")
				if _, err := a.Commander(t.Context(), prise.ID, modele.Marche, true); err != nil {
					t.Fatalf("accusé bloqué par la relecture : %v", err)
				}
			}
			ouvrir(liberer)
			if !initiale {
				attendre(t, func() bool { return len(a.HorsInventaire()) == 3 }, "instantané appliqué")
			}
			attendre(t, func() bool { return a.Etat(climat.ID).Etat[modele.Temperature] == 23.0 }, "instantané ancien non prioritaire")
			if !initiale && a.Etat(prise.ID).Etat[modele.Marche] != true {
				t.Fatal("la relecture a annulé le nouvel état de la prise")
			}
		})
	}
}
