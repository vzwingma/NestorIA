//go:debug rsa1024min=0

package tydom

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom/faux"
)

const (
	salon      = "01a29b0c-8a94-7efc-aa91-7878b2c369da"
	chambre    = "01a29b0c-8a9e-7325-b547-1c3a9e966b65"
	adrSalon   = "1001/1001"
	adrChambre = "1002/1001"
	chauffage  = "01a29b0c-8ab0-7000-8000-00000000c0f0"
)

var (
	relais   string // programme construit une fois pour tous les tests
	cle      = secrets.Cle(bytes.Repeat([]byte{7}, secrets.TailleCle))
	declares = []modele.Equipement{
		{ID: salon, Nom: "Volet Salon", Type: modele.Volet, Protocole: Protocole, Adresse: adrSalon},
		{ID: chambre, Nom: "Volet Chambre", Type: modele.Volet, Protocole: Protocole, Adresse: adrChambre},
		{ID: chauffage, Nom: "Chauffage", Type: modele.Thermostat, Protocole: Protocole, Adresse: faux.AdresseThermostat},
	}
)

func TestMain(m *testing.M) {
	if os.Getenv("NESTOR_IA_TEST_BOX") != "" {
		box, adresse, _ := servirBox(20 * time.Millisecond)
		fmt.Println(adresse, box.Empreinte())
		_, _ = os.Stdin.Read(make([]byte, 1)) // jusqu'à la fin du test
		return
	}
	dir, err := os.MkdirTemp("", "relais")
	if err != nil {
		panic(err)
	}
	relais = filepath.Join(dir, programmeRelais)
	if s, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", relais, "../../cmd/nestor-ia-tydom-tls").CombinedOutput(); err != nil {
		panic(string(s))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func servirBox(duree time.Duration) (*faux.Box, netip.AddrPort, func()) {
	box, err := faux.Nouvelle(duree)
	if err != nil {
		panic(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	return box, l.Addr().(*net.TCPAddr).AddrPort(), servirSur(box, l)
}

func servirSur(box *faux.Box, l net.Listener) func() {
	s := &http.Server{Handler: box, TLSConfig: box.TLS(), ErrorLog: slog.NewLogLogger(slog.DiscardHandler, 0)}
	go func() { _ = s.ServeTLS(l, "", "") }()
	return func() { _ = s.Close(); box.Regler(faux.Reglages{Couper: true}) }
}

type tampon struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (t *tampon) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.b.Write(p)
}
func (t *tampon) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.b.String()
}

type banc struct {
	*Adaptateur
	box  *faux.Box
	hote netip.AddrPort
	logs *tampon
	o    Options
}

func dureesTest() *durees {
	d := dureesDefaut
	d.accuse, d.attenteMin, d.attenteMax = 400*time.Millisecond, 20*time.Millisecond, 50*time.Millisecond
	d.acces, d.entretien = 20*time.Millisecond, 10*time.Millisecond
	d.repos = 150 * time.Millisecond
	return &d
}

func monter(t *testing.T, regler func(*Options, *Acces)) *banc {
	t.Helper()
	box, hote, arreter := servirBox(80 * time.Millisecond)
	t.Cleanup(arreter)
	b := &banc{box: box, hote: hote, logs: &tampon{}}
	b.o = Options{Hote: hote, Cle: cle, CheminAcces: filepath.Join(t.TempDir(), FichierAcces), Relais: relais, durees: dureesTest()}
	acces := Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: box.Empreinte()}
	if regler != nil {
		regler(&b.o, &acces)
	}
	if acces != (Acces{}) {
		if err := acces.Ecrire(cle, b.o.CheminAcces); err != nil {
			t.Fatal(err)
		}
	}
	b.Adaptateur = Nouveau(b.o, declares, slog.New(slog.NewTextHandler(b.logs, nil)))
	t.Cleanup(func() {
		b.Fermer()
		for _, a := range box.Journal() { // E02-REQ-19, AD-3
			if !a.Permis() {
				t.Errorf("appel interdit vers la box : %+v", a)
			}
		}
		if s := b.logs.String(); strings.Contains(s, faux.MotDePasse) || strings.Contains(s, faux.Identifiant) {
			t.Errorf("identifiant ou mot de passe dans les logs : %s", s)
		}
	})
	return b
}

func attendre(t *testing.T, quoi string, f func() bool) {
	t.Helper()
	for fin := time.Now().Add(5 * time.Second); time.Now().Before(fin); time.Sleep(5 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatalf("attendu : %s", quoi)
}

func (b *banc) pret(t *testing.T) *banc {
	t.Helper()
	attendre(t, "volets disponibles", func() bool {
		return b.Etat(salon).Disponibilite == modele.Disponible && b.Etat(chambre).Disponibilite == modele.Disponible
	})
	return b
}

func (b *banc) arrive(t *testing.T, id string, position int) {
	t.Helper()
	attendre(t, fmt.Sprintf("volet arrêté à %d", position), func() bool {
		i := b.Etat(id)
		return i.Mouvement == nil && i.Etat[modele.Position] == position
	})
}

func (b *banc) memoire(t *testing.T, id string, position int) {
	t.Helper()
	attendre(t, fmt.Sprintf("position %d mémorisée", position), func() bool {
		p := b.Etat(id).PositionMemorisee
		return p != nil && *p == position
	})
}

func positionsEnvoyees(box *faux.Box, adresse string) (out []string) {
	ap, ep, _ := strings.Cut(adresse, "/")
	for _, a := range box.Journal() {
		if a.Chemin == "/devices/"+ap+"/endpoints/"+ep+"/data" {
			v, _ := strings.CutPrefix(a.Corps, `[{"name":"position","value":`)
			out = append(out, strings.TrimSuffix(v, "}]"))
		}
	}
	return out
}

func ptr[T any](v T) *T { return &v }

func (b *banc) commander(t *testing.T, id string, c modele.Capacite, v any) {
	t.Helper()
	if _, err := b.Commander(context.Background(), id, c, v); err != nil {
		t.Fatalf("%s = %v : %v", c, v, err)
	}
}

// Tydom_volets_setPosition.lua : la position va à la box, puis le volet arrive
// (E02-REQ-01, 04, 05).
func TestPositionTydomVoletsSetPositionLua(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.commander(t, salon, modele.Position, 40)
	m := b.Etat(salon).Mouvement
	if m == nil || m.Cible != 40 || time.Since(m.Depuis) > time.Second {
		t.Fatalf("mouvement vers 40 attendu : %+v", m)
	}
	b.arrive(t, salon, 40)
	b.memoire(t, salon, 40)
	// Déjà en place, à 1 % près : rien n'est envoyé.
	b.commander(t, salon, modele.Position, 41)
	if e := positionsEnvoyees(b.box, adrSalon); fmt.Sprint(e) != "[40]" || b.Etat(salon).Mouvement != nil {
		t.Fatalf("positions envoyées %v", e)
	}
}

// Tydom_volets_setPosition.lua : fermer envoie 0 et garde la mémoire, ouvrir la
// renvoie ; 100 sans mémoire (E02-REQ-02, 03).
func TestFermerPuisOuvrirTydomVoletsSetPositionLua(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.commander(t, salon, modele.Position, 50)
	b.arrive(t, salon, 50)
	b.commander(t, salon, modele.Ouvert, false)
	b.arrive(t, salon, 0)
	if i := b.Etat(salon); i.Etat[modele.Ouvert] != false || i.PositionMemorisee == nil || *i.PositionMemorisee != 50 {
		t.Fatalf("fermé, mémoire 50 attendue : %+v", i)
	}
	b.commander(t, salon, modele.Ouvert, true)
	b.arrive(t, salon, 50)
	if e := positionsEnvoyees(b.box, adrSalon); fmt.Sprint(e) != "[50 0 50]" {
		t.Fatalf("positions envoyées %v", e)
	}
}

// Demander la position où le volet est déjà la mémorise, sans rien envoyer.
func TestDejaEnPlaceMemorise(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) { o.durees.repos = time.Hour }).pret(t)
	b.commander(t, chambre, modele.Position, 60)
	b.commander(t, chambre, modele.Ouvert, false)
	b.arrive(t, chambre, 0)
	b.commander(t, chambre, modele.Ouvert, true)
	if e := positionsEnvoyees(b.box, adrChambre); fmt.Sprint(e) != "[0 60]" {
		t.Fatalf("positions envoyées %v", e)
	}
}

func TestOuvrirSansMemoire(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) { o.durees.repos = time.Hour }).pret(t)
	b.commander(t, chambre, modele.Ouvert, true) // à 60, jamais mémorisé
	if e := positionsEnvoyees(b.box, adrChambre); fmt.Sprint(e) != "[100]" {
		t.Fatalf("100 attendu : %v", e)
	}
}

// AD-27, AD-7 : l'état et la mémoire survivent au redémarrage, sans mouvement.
func TestRepriseApresRedemarrage(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) {
		o.Initial = map[string]modele.Instantane{salon: {Etat: modele.Etat{modele.Ouvert: false, modele.Position: 0}, PositionMemorisee: ptr(70)}}
		o.Hote = netip.AddrPortFrom(o.Hote.Addr(), 1) // box injoignable
	})
	attendre(t, "volet injoignable", func() bool { return b.Etat(salon).Disponibilite == modele.Injoignable })
	i := b.Etat(salon)
	if i.Etat[modele.Position] != 0 || i.PositionMemorisee == nil || *i.PositionMemorisee != 70 || i.Mouvement != nil {
		t.Fatalf("état repris : %+v", i)
	}
	if _, err := b.Commander(context.Background(), salon, modele.Position, 40); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("injoignable attendu : %v", err)
	}
	if err := b.Repond(context.Background()); err == nil || errors.Is(err, modele.ErrNonAutorisee) {
		t.Fatalf("box muette attendue, pas un refus : %v", err)
	}
}

// Tydom_volets_getPosition.lua : une fermeture à la télécommande est suivie, et
// ses positions de passage ne sont pas mémorisées (E02-REQ-09, AD-7).
func TestTelecommandeTydomVoletsGetPositionLua(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.memoire(t, salon, 100)
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{Position: ptr(0)})
	b.arrive(t, salon, 0)
	b.commander(t, salon, modele.Ouvert, true)
	b.arrive(t, salon, 100)
	if e := positionsEnvoyees(b.box, adrSalon); fmt.Sprint(e) != "[100]" {
		t.Fatalf("réouverture à 100 attendue : %v", e)
	}
	// Arrêté à mi-course à la télécommande : mémorisé une fois au repos.
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{Position: ptr(30)})
	b.memoire(t, salon, 30)
}

// Des volets ouverts en grand s'arrêtent à 99 % : c'est 100 % (AD-7).
func TestOuvertEnGrandA99(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) {
		o.Initial = map[string]modele.Instantane{salon: {Etat: modele.Etat{modele.Ouvert: false, modele.Position: 0}, PositionMemorisee: ptr(99)}}
	}).pret(t)
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{Position: ptr(98)})
	b.arrive(t, salon, 98)
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{Position: ptr(99)})
	b.arrive(t, salon, 100)
	// Déjà ouvert en grand : rien ne part vers la box.
	b.commander(t, salon, modele.Position, 100)
	b.commander(t, salon, modele.Ouvert, false)
	b.arrive(t, salon, 0)
	b.commander(t, salon, modele.Ouvert, true)
	b.arrive(t, salon, 100)
	if e := positionsEnvoyees(b.box, adrSalon); fmt.Sprint(e) != "[0 100]" {
		t.Fatalf("positions envoyées %v", e)
	}
}

// E02-REQ-06, AD-6 : volet bloqué, le mouvement s'efface au bout du délai.
func TestVoletNonArrive(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) { o.durees.mouvement = 300 * time.Millisecond }).pret(t)
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{BloquerA: ptr(60)})
	b.commander(t, salon, modele.Position, 0)
	attendre(t, "volet bloqué à 60", func() bool { return b.Etat(salon).Etat[modele.Position] == 60 })
	if b.Etat(salon).Mouvement == nil {
		t.Fatal("mouvement encore attendu avant la fin du délai")
	}
	b.arrive(t, salon, 60)
	if !strings.Contains(b.logs.String(), "volet non arrivé") {
		t.Error("ligne de log attendue")
	}
}

// AD-6 : le délai réel est de 90 s.
func TestDelaiDeMouvement(t *testing.T) {
	a := &Adaptateur{d: dureesDefaut, log: slog.New(slog.DiscardHandler), volets: map[string]*volet{}}
	t0 := time.Now()
	v := &volet{mouvement: &modele.Mouvement{Cible: 0, Depuis: t0}, joignable: true, position: ptr(60), stableLe: t0}
	a.volets[salon] = v
	a.appliquerTemps(t0.Add(89 * time.Second))
	if v.mouvement == nil {
		t.Fatal("mouvement effacé avant 90 s")
	}
	a.appliquerTemps(t0.Add(90 * time.Second))
	if v.mouvement != nil || *v.position != 60 {
		t.Fatalf("arrêt à 60 attendu : %+v", v)
	}
}

// E02-REQ-07 : une nouvelle commande change la cible pendant la course.
func TestChangementDAvis(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.box.Regler(faux.Reglages{DureeMs: ptr(400)})
	b.commander(t, salon, modele.Ouvert, false)
	attendre(t, "descente", func() bool { return b.Etat(salon).Etat[modele.Position] == 75 })
	b.commander(t, salon, modele.Position, 80)
	if m := b.Etat(salon).Mouvement; m == nil || m.Cible != 80 {
		t.Fatalf("cible 80 attendue : %+v", m)
	}
	b.arrive(t, salon, 80)
}

// AD-5 : 409 seulement si l'autre commande arrive avant la réponse de la box ;
// E02-REQ-08 : 504 sans réponse, puis une réponse tardive ne change plus rien.
func TestSansAccuseEtRemplacee(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.box.Regler(faux.Reglages{TaireCommandes: ptr(true)})
	premiere := make(chan error, 1)
	go func() {
		_, err := b.Commander(context.Background(), salon, modele.Position, 10)
		premiere <- err
	}()
	attendre(t, "première commande reçue", func() bool { return len(positionsEnvoyees(b.box, adrSalon)) == 1 })
	_, err := b.Commander(context.Background(), salon, modele.Position, 20)
	if !errors.Is(err, modele.ErrSansAccuse) {
		t.Fatalf("sans accusé attendu : %v", err)
	}
	if err := <-premiere; !errors.Is(err, modele.ErrRemplacee) {
		t.Fatalf("remplacée attendu : %v", err)
	}
	if b.Etat(salon).Mouvement != nil {
		t.Fatal("aucun mouvement attendu")
	}
	ctx, annuler := context.WithCancel(context.Background())
	annuler()
	if _, err := b.Commander(ctx, salon, modele.Position, 30); !errors.Is(err, context.Canceled) {
		t.Fatalf("annulation du client attendue : %v", err)
	}
}

func TestCommandeRefusee(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.box.Regler(faux.Reglages{RefuserCommandes: ptr(true)})
	if _, err := b.Commander(context.Background(), salon, modele.Position, 10); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("injoignable attendu : %v", err)
	}
	if b.Etat(salon).Mouvement != nil {
		t.Fatal("aucun mouvement attendu")
	}
	if _, err := b.Commander(context.Background(), salon, modele.Marche, true); err == nil {
		t.Fatal("capacité non prévue acceptée")
	}
}

// E02-REQ-16, 17, AD-8 : coupure, volets injoignables, puis états relus. Un
// volet en erreur ou absent est injoignable, l'autre reste disponible.
func TestCoupureEtRetour(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.box.Regler(faux.Reglages{DureeMs: ptr(2000)})
	depart := b.box.Position(adrSalon)
	b.commander(t, salon, modele.Ouvert, false)
	// La box répond avant de lancer la course : sans cette attente, une course
	// partie en retard remplacerait le déplacement simulé plus bas.
	attendre(t, "course commencée", func() bool { return b.box.Position(adrSalon) != depart })
	b.box.Regler(faux.Reglages{RefuserConnexions: ptr(true), Couper: true})
	attendre(t, "volets injoignables", func() bool { return b.Etat(salon).Disponibilite == modele.Injoignable })
	if b.Etat(salon).Mouvement != nil {
		t.Fatal("mouvement encore présent après la coupure")
	}
	b.box.Regler(faux.Reglages{DureeMs: ptr(40)})
	b.box.ReglerVolet(adrSalon, faux.ReglagesVolet{Position: ptr(33)}) // bougé pendant la coupure
	attendre(t, "volet bougé", func() bool { return b.box.Position(adrSalon) == 33 })
	b.box.Regler(faux.Reglages{RefuserConnexions: ptr(false)})
	b.pret(t)
	if p := b.Etat(salon).Etat[modele.Position]; p != 33 {
		t.Fatalf("position relue 33 attendue avant la disponibilité : %v", p)
	}
	b.box.ReglerVolet(adrChambre, faux.ReglagesVolet{Erreur: ptr(1)})
	attendre(t, "volet en erreur injoignable", func() bool { return b.Etat(chambre).Disponibilite == modele.Injoignable })
	if s, _ := b.Sante(context.Background()); s[chambre].Joignable || !s[salon].Joignable {
		t.Fatalf("santé : %+v", s)
	}
}

// AD-8 : une box qui ne répond plus au ping est injoignable. Tydom_refresh_values.lua :
// les moteurs sont réinterrogés à la connexion puis régulièrement.
func TestPingEtTydomRefreshValuesLua(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) {
		o.durees.ping, o.durees.pingMax, o.durees.rafraichir = 40*time.Millisecond, 100*time.Millisecond, 60*time.Millisecond
		o.durees.connexion = 2 * time.Second
	}).pret(t)
	attendre(t, "rafraîchissements", func() bool {
		n := 0
		for _, a := range b.box.Journal() {
			if a.Chemin == cheminRafraichir {
				n++
			}
		}
		return n >= 3
	})
	b.box.Regler(faux.Reglages{Muette: ptr(true)})
	attendre(t, "box muette", func() bool { return b.Repond(context.Background()) != nil })
	if dureesDefaut.rafraichir != 12*time.Minute || dureesDefaut.ping != 30*time.Second {
		t.Error("rythmes d'AD-8 modifiés")
	}
}

// E02-REQ-13, 14 : autre certificat, mauvais mot de passe, accès absent ou
// adresse manquante : volets injoignables, accès dit non autorisé.
func TestAccesRefuse(t *testing.T) {
	for nom, regler := range map[string]func(*Options, *Acces){
		"autre certificat":     func(_ *Options, a *Acces) { a.Empreinte = strings.Repeat("00", 32) },
		"mauvais mot de passe": func(_ *Options, a *Acces) { a.MotDePasse = "autre" },
		"accès absent":         func(_ *Options, a *Acces) { *a = Acces{} },
		"autre clé":            func(o *Options, _ *Acces) { o.Cle = bytes.Repeat([]byte{8}, 32) },
		"sans clé":             func(o *Options, _ *Acces) { o.Cle = nil },
		"sans adresse":         func(o *Options, _ *Acces) { o.Hote = netip.AddrPort{} },
	} {
		t.Run(nom, func(t *testing.T) {
			b := monter(t, regler)
			attendre(t, "accès non autorisé", func() bool { return errors.Is(b.Repond(context.Background()), modele.ErrNonAutorisee) })
			if d := b.Etat(salon).Disponibilite; d != modele.Injoignable {
				t.Fatalf("disponibilité %s", d)
			}
			if len(b.box.Journal()) != 0 {
				t.Fatalf("appels reçus par la box : %v", b.box.Journal())
			}
		})
	}
}

// AD-4 : un accès enregistré ensuite est pris en compte sans redémarrer.
func TestAccesEnregistreEnsuite(t *testing.T) {
	b := monter(t, func(_ *Options, a *Acces) { a.MotDePasse = "ancien" })
	attendre(t, "refus", func() bool { return errors.Is(b.Repond(context.Background()), modele.ErrNonAutorisee) })
	bon := Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: b.box.Empreinte()}
	if err := bon.Ecrire(cle, b.o.CheminAcces); err != nil {
		t.Fatal(err)
	}
	b.pret(t)
	// E02-REQ-12 : illisible en clair, réservé au hub.
	data, _ := os.ReadFile(b.o.CheminAcces)
	info, _ := os.Stat(b.o.CheminAcces)
	if bytes.Contains(data, []byte(faux.MotDePasse)) || info.Mode().Perm() != 0o600 {
		t.Fatalf("fichier d'accès : droits %v", info.Mode())
	}
}

// E02-REQ-20 : un équipement de la box non déclaré est publié, pas commandable.
func TestHorsInventaire(t *testing.T) {
	b := monter(t, nil).pret(t)
	l := b.HorsInventaire()
	if len(l) != 1 || l[0].UniqueID != faux.AdresseInconnue || l[0].NomPasserelle != "Lumière garage" || l[0].Protocole != Protocole {
		t.Fatalf("hors inventaire : %+v", l)
	}
	if _, err := b.Commander(context.Background(), faux.AdresseInconnue, modele.Position, 1); err == nil {
		t.Fatal("commande acceptée hors inventaire")
	}
}

// AD-11 : valeurs hors bornes, messages inconnus ou abîmés sont ignorés, et
// aucun ne déclenche de commande.
func TestMessagesNonSurs(t *testing.T) {
	b := monter(t, nil).pret(t)
	pousser := func(ligne, corps string) {
		b.box.Diffuser(fmt.Sprintf("%s HTTP/1.1\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", ligne, len(corps), corps))
	}
	etat := func(id, valeur, validite string) string {
		return `[{"id":` + id + `,"endpoints":[{"id":1001,"error":0,"data":[{"name":"position","validity":"` + validite + `","value":` + valeur + `}]}]}]`
	}
	for _, v := range []string{"101", "-1", "12.5", `"40"`, "null", "true", "1e300"} {
		pousser("PUT /devices/data", etat("1001", v, "upToDate"))
	}
	pousser("PUT /devices/data", etat("1001", "10", "expired"))
	pousser("PUT /devices/data", etat("999", "10", "upToDate"))
	pousser("PUT /devices/data", `{"pas":"une liste"}`)
	pousser("POST /devices/data", etat("1001", "10", "upToDate"))
	pousser("PUT /devices/1001/endpoints/1001/data", etat("1001", "10", "upToDate"))
	b.box.Diffuser("\x00\x01")
	b.box.Diffuser("HTTP/1.1 200 OK\r\nTransac-Id: 1\r\nContent-Length: 0\r\n\r\n")
	b.box.Diffuser("PUT /devices/data HTTP/1.1\r\nContent-Length: 500\r\n\r\n[")
	pousser("PUT /devices/data", etat("1002", "77", "upToDate")) // repère : tout le reste est lu
	attendre(t, "message valide appliqué", func() bool { return b.Etat(chambre).Etat[modele.Position] == 77 })
	if p := b.Etat(salon).Etat[modele.Position]; p != 100 {
		t.Fatalf("position %v", p)
	}
	if len(b.HorsInventaire()) != 1 || len(positionsEnvoyees(b.box, adrSalon)) != 0 {
		t.Fatal("un message de la box a changé l'inventaire ou envoyé une commande")
	}
}

// E02-REQ-26, AD-2 : avec les réglages du hub, la clé de 512 bits est refusée en
// direct et acceptée par le relais, dont l'environnement est vide.
func TestChiffrementAncienIsole(t *testing.T) {
	boite := exec.Command(os.Args[0])
	boite.Env = append(os.Environ(), "NESTOR_IA_TEST_BOX=1")
	entree, _ := boite.StdinPipe()
	sortie, _ := boite.StdoutPipe()
	if err := boite.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = entree.Close(); _ = boite.Wait() }()
	ligne, err := bufio.NewReader(sortie).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	adresse, empreinte, _ := strings.Cut(strings.TrimSpace(ligne), " ")
	hote, err := netip.ParseAddrPort(adresse)
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("GODEBUG", "rsa1024min=1") // le réglage par défaut du hub
	if c, err := tls.Dial("tcp", adresse, &tls.Config{InsecureSkipVerify: true}); err == nil {
		_ = c.Close()
		t.Fatal("le hub accepte en direct une clé de 512 bits")
	} else if !strings.Contains(err.Error(), "512-bit") {
		t.Fatalf("refus de la clé courte attendu : %v", err)
	}

	ctx := context.Background()
	lue, err := LireEmpreinte(ctx, relais, hote)
	if err != nil || lue != empreinte {
		t.Fatalf("empreinte %q, %v", lue, err)
	}
	acces := Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: empreinte}
	l, err := connecter(ctx, relais, hote, acces)
	if err != nil {
		t.Fatal(err)
	}
	defer l.conn.CloseNow()
	if runtime.GOOS != "linux" {
		return
	}
	vus := 0
	dossiers, _ := filepath.Glob("/proc/[0-9]*")
	for _, d := range dossiers {
		if exe, err := os.Readlink(d + "/exe"); err != nil || exe != relais {
			continue
		}
		env, err := os.ReadFile(d + "/environ")
		commande, _ := os.ReadFile(d + "/cmdline")
		if err != nil {
			continue // arrêté entre-temps
		}
		vus++
		if len(env) != 0 || bytes.Contains(commande, []byte(faux.MotDePasse)) || bytes.Contains(commande, []byte(faux.Identifiant)) {
			t.Errorf("le relais connaît plus que l'adresse et l'empreinte : %q %q", env, commande)
		}
	}
	if vus == 0 {
		t.Error("relais introuvable")
	}
}

func TestVerifier(t *testing.T) {
	b := monter(t, nil)
	acces := Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: b.box.Empreinte()}
	l, err := Verifier(context.Background(), relais, b.hote, acces)
	if err != nil || len(l) != 4 || l[3].Adresse != adrSalon || l[3].Nom != "Volet Salon" {
		t.Fatalf("%+v, %v", l, err)
	}
	acces.MotDePasse = "faux-mot"
	if _, err := Verifier(context.Background(), relais, b.hote, acces); !errors.Is(err, modele.ErrNonAutorisee) {
		t.Fatalf("refus attendu : %v", err)
	}
	if _, err := Verifier(context.Background(), filepath.Join(t.TempDir(), "absent"), b.hote, acces); err == nil {
		t.Fatal("relais absent accepté")
	}
}

func TestEntrees(t *testing.T) {
	for s, ok := range map[string]bool{"1612171343/1612171343": true, "0/1": true, "1/": false, "a/1": false, "01/1": false, "1/2/3": false, "": false, "1/2\r\n": false} {
		if (ValiderAdresse(s) == nil) != ok {
			t.Errorf("adresse %q : valide attendu %v", s, ok)
		}
	}
	for s, attendu := range map[string]string{"192.168.1.20": "192.168.1.20:443", "127.0.0.1:9104": "127.0.0.1:9104", "box.local": "", "8.8.8.8": "", "": ""} {
		h, err := LireHote(s)
		if (err == nil) != (attendu != "") || (err == nil && h.String() != attendu) {
			t.Errorf("hôte %q : %v, %v", s, h, err)
		}
	}
	for s, attendu := range map[string]string{"00:1a:25:ff:ff:ff": "001A25FFFFFF", "001A25FFFFFF": "001A25FFFFFF", "001A25": "", "zz1A25FFFFFF": ""} {
		if id, err := NormaliserIdentifiant(s); id != attendu || (err == nil) != (attendu != "") {
			t.Errorf("identifiant %q : %q, %v", s, id, err)
		}
	}
	// Exemple de la RFC 2617, §3.5, avec « auth ».
	entete, err := repondreDefi(`Digest realm="testrealm@host.com", qop="auth,auth-int", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093", opaque="5ccc069c403ebaf9f0171e9517f40e41"`,
		"/dir/index.html", Acces{Identifiant: "Mufasa", MotDePasse: "Circle Of Life"}, "0a4f113b")
	if err != nil || !strings.Contains(entete, `response="6629fae49393a05397450978507c4ef1"`) || !strings.Contains(entete, `opaque="5ccc`) {
		t.Errorf("Digest : %s, %v", entete, err)
	}
	for _, defi := range []string{"", `Basic realm="x"`, `Digest realm="x"`, `Digest realm="x", nonce="y", algorithm=SHA-256`} {
		if _, err := repondreDefi(defi, "/", Acces{}, "c"); err == nil {
			t.Errorf("défi %q accepté", defi)
		}
	}
}
