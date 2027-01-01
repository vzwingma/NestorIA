package historique

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	porte  = "01a29939-0000-7000-8000-000000000001"
	climat = "01a29939-0000-7000-8000-000000000002"
	volet  = "01a29939-0000-7000-8000-000000000003"
)

var paris = func() *time.Location {
	l, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		panic(err)
	}
	return l
}()

// memoire est une base simulée ; panne la rend injoignable.
type memoire struct {
	mu        sync.Mutex
	points    map[string]map[int64]float64
	ecrits    int
	panne     error
	lente     bool
	taille    int64
	tailleLue int
	illisible error
}

func (m *memoire) Taille(context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tailleLue++
	return m.taille, m.illisible
}

func (m *memoire) Ecrire(_ context.Context, points []Point) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.panne != nil {
		return m.panne
	}
	for _, p := range points {
		if m.points[p.Serie] == nil {
			m.points[p.Serie] = map[int64]float64{}
		}
		m.points[p.Serie][p.Heure.UnixMilli()] = p.Valeur
		m.ecrits++
	}
	return nil
}

func (m *memoire) de(serie string) []Point {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Point
	for ms, v := range m.points[serie] {
		out = append(out, Point{serie, time.UnixMilli(ms), v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Heure.Before(out[j].Heure) })
	return out
}

func (m *memoire) Lire(ctx context.Context, series []string, _, _ time.Time, recevoir func(Point)) error {
	if m.lente {
		<-ctx.Done()
		return ctx.Err()
	}
	if m.panne != nil {
		return m.panne
	}
	for _, s := range series {
		for _, p := range m.de(s) {
			recevoir(p)
		}
	}
	return nil
}

func (m *memoire) Premiere(_ context.Context, serie string) (time.Time, error) {
	for _, p := range m.de(serie) {
		if !math.IsNaN(p.Valeur) {
			return p.Heure, nil
		}
	}
	return time.Time{}, nil
}

func (m *memoire) Fermer(context.Context) { /* rien à fermer */ }

type maison struct {
	t        *testing.T
	base     *memoire
	etats    map[string]modele.Instantane
	pi       modele.MesuresPi
	date     time.Time
	sure     bool
	registre *alertes.Registre
	o        Options
	s        *Service
}

func nouvelle(t *testing.T, chemin string) *maison {
	m := &maison{t: t, base: &memoire{points: map[string]map[int64]float64{}}, sure: true,
		date:  time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC),
		etats: map[string]modele.Instantane{}, registre: alertes.Nouveau(nil)}
	m.o = Options{
		Base: m.base, Etat: func(id string) modele.Instantane { return m.etats[id] },
		Equipements: []modele.Equipement{
			{ID: porte, Type: modele.CapteurOuverture, Capacites: []modele.Capacite{modele.Ouvert}},
			{ID: climat, Type: modele.CapteurClimat, Capacites: []modele.Capacite{modele.Temperature}},
			{ID: volet, Type: modele.Volet, Capacites: []modele.Capacite{modele.Position}},
			{ID: "thermostat", Type: modele.Thermostat, Capacites: []modele.Capacite{modele.Regime}},
		},
		Pi:     func() []modele.Mesure { return []modele.Mesure{{Cle: modele.MesurePi, Pi: &m.pi}} },
		Fuseau: paris, Alertes: m.registre, Chemin: chemin,
		EcrireFichier: func(c string, b []byte) error { return os.WriteFile(c, b, 0o600) },
		Horloge:       func() time.Time { return m.date },
		Synchronisee:  func() (bool, error) { return m.sure, nil },
		Log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	m.s = Nouveau(m.o)
	m.s.relire()
	return m
}

func (m *maison) poser(id string, c modele.Capacite, v any) {
	m.etats[id] = modele.Instantane{Etat: modele.Etat{c: v}, Disponibilite: modele.Disponible, MisAJour: m.date}
}

// apres fait passer le temps, seconde par seconde.
func (m *maison) apres(d time.Duration, chaque func()) {
	for fin := m.date.Add(d); m.date.Before(fin); {
		m.date = m.date.Add(time.Second)
		if chaque != nil {
			chaque()
		}
		m.s.Relever()
	}
}

func (m *maison) attente(serie string) []Point {
	var out []Point
	for _, p := range m.s.file.points {
		if p.Serie == serie {
			out = append(out, p)
		}
	}
	return out
}

func (m *maison) vider() error {
	for {
		reste, err := m.s.envoyerPaquet(context.Background())
		if err != nil || !reste {
			return err
		}
	}
}

// E05-REQ-36 : une ouverture de 5 s donne ses deux passages ; une température
// qui bouge sans cesse, un point toutes les 5 minutes.
func TestReleve(t *testing.T) {
	m := nouvelle(t, "")
	m.poser(porte, modele.Ouvert, false)
	m.s.Relever()
	m.poser(porte, modele.Ouvert, true)
	m.apres(5*time.Second, nil)
	m.poser(porte, modele.Ouvert, false)
	m.apres(5*time.Second, nil)
	if p := m.attente(porte + ".ouvert"); len(p) != 3 || p[1].Valeur != 1 || p[2].Valeur != 0 || p[2].Heure.Sub(p[1].Heure) != 5*time.Second {
		t.Fatalf("%+v", p)
	}
	n := 0
	m.apres(time.Hour, func() { n++; m.poser(climat, modele.Temperature, 19+float64(n%7)/10) })
	if p := m.attente(climat + ".temperature"); len(p) != 12 || p[1].Heure.Sub(p[0].Heure) != cadence {
		t.Fatalf("%d points", len(p))
	}
}

// AD-72 : sans heure sûre, rien ; un volet en route attend son arrêt ; le régime
// d'un thermostat n'est pas une série.
func TestReleveEcarte(t *testing.T) {
	m := nouvelle(t, "")
	m.poser(porte, modele.Ouvert, true)
	m.sure = false
	m.apres(time.Minute, nil)
	if len(m.s.file.points) != 0 {
		t.Fatalf("%+v", m.s.file.points)
	}
	m.sure = true
	m.poser(volet, modele.Position, 40)
	i := m.etats[volet]
	i.Mouvement = &modele.Mouvement{Cible: 80}
	m.etats[volet] = i
	m.apres(time.Minute, nil)
	if len(m.attente(volet+".position")) != 0 {
		t.Fatal("volet relevé en route")
	}
	// À la télécommande, aucun mouvement n'est annoncé : seul l'arrêt compte.
	for p := 41; p <= 80; p++ {
		m.poser(volet, modele.Position, p)
		m.apres(time.Second, nil)
	}
	m.apres(repos, nil)
	if p := m.attente(volet + ".position"); len(p) != 1 || p[0].Valeur != 80 {
		t.Fatalf("%+v", p)
	}
	if m.s.parNom["thermostat.regime"] != nil {
		t.Fatal("régime suivi")
	}
}

// E05-REQ-70, 73 : répétition horaire, équipement injoignable, climat muet.
func TestStableInjoignableMuet(t *testing.T) {
	m := nouvelle(t, "")
	m.poser(porte, modele.Ouvert, false)
	m.poser(climat, modele.Temperature, 19.5)
	m.apres(3*time.Hour+time.Second, nil)
	if p := m.attente(porte + ".ouvert"); len(p) != 4 { // le premier, puis un par heure
		t.Fatalf("%+v", p)
	}
	p := m.attente(climat + ".temperature")
	if len(p) != 4 || !math.IsNaN(p[3].Valeur) || p[3].Heure.Sub(m.etats[climat].MisAJour) != silence {
		t.Fatalf("%+v", p)
	}
	m.etats[porte] = modele.Instantane{Etat: modele.Etat{modele.Ouvert: false}, Disponibilite: modele.Injoignable}
	m.apres(3*time.Hour, nil)
	if p := m.attente(porte + ".ouvert"); len(p) != 5 || !math.IsNaN(p[4].Valeur) {
		t.Fatalf("%+v", p)
	}
	m.poser(porte, modele.Ouvert, false)
	m.apres(time.Second, nil)
	if p := m.attente(porte + ".ouvert"); len(p) != 6 || p[5].Valeur != 0 {
		t.Fatalf("%+v", p)
	}
}

func TestRaspberryPi(t *testing.T) {
	m := nouvelle(t, "")
	temp, cpu := 48.2, 7
	m.pi = modele.MesuresPi{TemperatureC: &temp, ProcesseurPct: &cpu}
	m.s.Relever()
	if len(m.s.file.points) != 2 || m.attente(piTemperature)[0].Valeur != temp || m.attente(piProcesseur)[0].Valeur != 7 {
		t.Fatalf("%+v", m.s.file.points)
	}
}

// E05-REQ-38, 74 : 2 heures sans internet, redémarrage pendant la coupure, puis
// tous les points, à leur heure, une seule fois.
func TestCoupureEtRedemarrage(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), Fichier)
	m := nouvelle(t, chemin)
	m.base.panne = errors.New("coupure")
	ouvert := false
	bascule := func() {
		if m.date.Unix()%600 == 0 {
			ouvert = !ouvert
			m.poser(porte, modele.Ouvert, ouvert)
		}
	}
	m.apres(30*time.Minute, bascule)
	if err := m.vider(); err == nil {
		t.Fatal("envoi réussi pendant la coupure")
	}
	if b, err := os.Stat(chemin); err != nil || b.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", b, err)
	}
	m.apres(30*time.Minute, bascule)
	attendus := len(m.attente(porte + ".ouvert"))
	m.s.annuler = func() { /* boucles non lancées */ }
	m.s.Arreter()
	m.s = Nouveau(m.o)
	m.s.relire()
	if n := len(m.attente(porte + ".ouvert")); n != attendus || n != 6 {
		t.Fatalf("%d points relus, %d attendus", n, attendus)
	}
	m.apres(time.Hour, bascule)
	m.base.panne = nil
	garde := append([]Point(nil), m.s.file.points...)
	if err := m.vider(); err != nil {
		t.Fatal(err)
	}
	if p := m.base.de(porte + ".ouvert"); len(p) != 13 { // 12 bascules, et une relecture au redémarrage
		t.Fatalf("%d points", len(p))
	}
	if _, err := os.Stat(chemin); !os.IsNotExist(err) {
		t.Fatal("le fichier reste après la confirmation")
	}
	if err := m.base.Ecrire(context.Background(), garde); err != nil || len(m.base.de(porte+".ouvert")) != 13 {
		t.Fatal("doublon")
	}
}

// AD-74 : au-delà de 30 jours, les plus anciens sont abandonnés, même pendant
// un envoi.
func TestTrenteJours(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), Fichier)
	m := nouvelle(t, chemin)
	debut := m.date
	for h := range 24 * 30 {
		m.s.file.ajouter(Point{porte + ".ouvert", debut.Add(time.Duration(h) * time.Hour), 0})
	}
	m.date = debut.Add(gardeMax + time.Minute)
	m.s.Relever()
	if n := len(m.s.file.points); n != 24*29-1 || m.s.file.oublies != 25 {
		t.Fatalf("%d points, %d oubliés", n, m.s.file.oublies)
	}
	m.s = Nouveau(m.o)
	m.s.relire()
	if n := len(m.s.file.points); n != 24*29-1 {
		t.Fatalf("%d points relus", n)
	}
}

// Une ligne coupée par une panne de courant ne perd que ce point.
func TestFichierAbime(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), Fichier)
	h := "1798192800000"
	if err := os.WriteFile(chemin, []byte(`{"s":"a.marche","t":`+h+`,"v":1}`+"\n"+`{"s":"b.marche","t":`+h+`,"v":null}`+"\n"+`{"s":"c.mar`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := nouvelle(t, chemin)
	if p := m.s.file.points; len(p) != 2 || p[0].Valeur != 1 || !math.IsNaN(p[1].Valeur) {
		t.Fatalf("%+v", p)
	}
	if b, _ := os.ReadFile(chemin); strings.Count(string(b), "\n") != 2 {
		t.Fatalf("%s", b)
	}
}

// Fichier impossible à écrire : les points restent en mémoire.
func TestFichierImpossible(t *testing.T) {
	m := nouvelle(t, filepath.Join(t.TempDir(), "absent", Fichier))
	m.poser(porte, modele.Ouvert, true)
	m.apres(20*time.Minute, nil)
	if len(m.s.file.points) != 1 || m.s.file.ecrits != 0 || !m.s.file.echec {
		t.Fatalf("%+v", m.s.file)
	}
}

func TestPaquet(t *testing.T) {
	var f file
	for i := range 3 * documentsParPaquet {
		f.ajouter(Point{Serie: string(rune('a' + i)), Heure: time.UnixMilli(1)})
	}
	if n := len(f.paquet()); n != documentsParPaquet {
		t.Fatalf("%d documents", n)
	}
	f = file{}
	for i := range 2 * pointsParPaquet {
		f.ajouter(Point{Serie: "a", Heure: time.UnixMilli(int64(i))})
	}
	if n := len(f.paquet()); n != pointsParPaquet {
		t.Fatalf("%d points", n)
	}
}

// E05-REQ-77, AD-78.
func TestMesureEtAlerte(t *testing.T) {
	m := nouvelle(t, "")
	internet := &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	attendre := func(etat string, alerte bool) {
		t.Helper()
		if e := m.s.Mesures()[0].Etat; e != etat || m.registre.EstOuverte(alertes.HistoriqueEnRetard, cible) != alerte {
			t.Fatalf("%s, alerte : %v", e, !alerte)
		}
	}
	m.poser(porte, modele.Ouvert, true)
	m.s.Relever()
	attendre(normale, false)
	m.apres(16*time.Minute, nil)
	attendre(injoignable, false)
	// Internet coupé : le délai ne court pas, et l'envoi reprend au retour.
	m.registre.Ouvrir(alertes.InternetCoupe, internet, "coupé")
	m.date = m.date.Add(48 * time.Hour)
	m.s.Relever()
	attendre(injoignable, false)
	m.registre.Resoudre(alertes.InternetCoupe, internet)
	m.apres(time.Minute, nil)
	attendre(injoignable, false)
	select {
	case <-m.s.reveil:
	default:
		t.Fatal("pas d'envoi au retour d'internet")
	}
	m.date = m.date.Add(24 * time.Hour)
	m.s.Relever()
	attendre(injoignable, true)
	if err := m.vider(); err != nil {
		t.Fatal(err)
	}
	m.s.Relever()
	attendre(normale, false)
	if m.s.Mesures()[0].MisAJour == nil {
		t.Fatal("date d'envoi absente")
	}
}

// E06-REQ-127, AD-104 : les points en attente à chaque lecture ; la place prise
// au plus une fois par heure, gardée si elle devient illisible.
func TestPlaceDeLaBase(t *testing.T) {
	m := nouvelle(t, "")
	if x := Nouveau(m.o).Mesures()[0]; x.EnAttente != nil { // fichier pas encore repris
		t.Fatalf("%+v", x)
	}
	m.poser(porte, modele.Ouvert, true)
	m.s.Relever()
	if x := m.s.Mesures()[0]; x.Base != nil || *x.EnAttente != 1 {
		t.Fatalf("%+v", x)
	}
	ctx := context.Background()
	m.base.taille = 460_225
	m.s.mesurerTaille(ctx)
	m.base.taille = 900_000
	m.date = m.date.Add(59 * time.Minute)
	m.s.mesurerTaille(ctx)
	if b := m.s.Mesures()[0].Base; m.base.tailleLue != 1 || b.UtiliseOctets != 460_225 || b.OffertsOctets != 512<<20 {
		t.Fatalf("%d %+v", m.base.tailleLue, b)
	}
	lu := m.s.Mesures()[0].Base.ReleveLe
	m.base.illisible = errors.New("refus")
	m.date = m.date.Add(time.Minute)
	m.s.mesurerTaille(ctx)
	if x := m.s.Mesures()[0]; m.base.tailleLue != 2 || x.Base.UtiliseOctets != 460_225 || !x.Base.ReleveLe.Equal(lu) || x.Etat != normale {
		t.Fatalf("%+v", x)
	}
	m.base.illisible = nil
	m.date = m.date.Add(time.Hour)
	m.s.mesurerTaille(ctx)
	if b := m.s.Mesures()[0].Base; b.UtiliseOctets != 900_000 {
		t.Fatalf("%+v", b)
	}
}

// Sans base : rien n'est relevé, la mesure manque, la lecture est refusée.
func TestNonRegle(t *testing.T) {
	m := nouvelle(t, "")
	m.registre.Ouvrir(alertes.HistoriqueEnRetard, cible, "ancienne")
	m.o.Base = nil
	s := Nouveau(m.o)
	s.Demarrer()
	defer s.Arreter()
	if len(s.Mesures()) != 0 || m.registre.EstOuverte(alertes.HistoriqueEnRetard, cible) {
		t.Fatal("historique annoncé")
	}
	_, err := s.Lire(context.Background(), modele.DemandeHistorique{Series: []string{porte + ".ouvert"}, Periode: "jour", Date: "2026-12-25", Role: modele.Utilisateur})
	motif(t, err, modele.HistoriqueInjoignable)
}

// Le service en marche : relevé, envoi et arrêt.
func TestBoucles(t *testing.T) {
	m := nouvelle(t, filepath.Join(t.TempDir(), Fichier))
	m.o.Horloge, m.o.Periode = time.Now, 20*time.Millisecond
	m.poser(porte, modele.Ouvert, true)
	s := Nouveau(m.o)
	s.Demarrer()
	for fin := time.Now().Add(5 * time.Second); len(m.base.de(porte+".ouvert")) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatal("rien n'est envoyé")
		}
	}
	s.Arreter()
}

// historique n'importe que modele et alertes : il ne commande rien (INV-1).
func TestAucunPilotage(t *testing.T) {
	const module = "github.com/vzwingma/NestorIA/composants/hub/internal/"
	sortie, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "list", "-f", `{{join .Imports "\n"}}`, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list : %v\n%s", err, sortie)
	}
	for _, imp := range strings.Fields(string(sortie)) {
		if strings.HasPrefix(imp, module) && imp != module+"modele" && imp != module+"alertes" {
			t.Errorf("historique importe %s", imp)
		}
	}
}

// Sans internet, le noyau se dit non synchronisé après quelques heures : le
// relevé continue (E05-REQ-38).
func TestHorlogeSureUneFois(t *testing.T) {
	m := nouvelle(t, "")
	m.poser(porte, modele.Ouvert, false)
	m.apres(time.Second, nil)
	m.sure = false
	m.poser(porte, modele.Ouvert, true)
	m.apres(time.Second, nil)
	if p := m.attente(porte + ".ouvert"); len(p) != 2 {
		t.Fatalf("%+v", p)
	}
}

// Abandon dont la réécriture échoue : ce qui n'est pas dans le fichier y va
// quand même ensuite.
func TestAbandonSansReecriture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), Fichier)
	m := nouvelle(t, chemin)
	f := &m.s.file
	f.ecrire = func(string, []byte) error { return errors.New("carte pleine") }
	for i := range 4 {
		f.ajouter(Point{"a.marche", m.date.Add(time.Duration(i) * 10 * 24 * time.Hour), float64(i)})
		if i == 2 {
			f.garder()
		}
	}
	f.oublier(m.date.Add(35 * 24 * time.Hour))
	if len(f.points) != 3 || f.ecrits != 2 {
		t.Fatalf("%d %d", len(f.points), f.ecrits)
	}
	f.garder()
	relu := file{chemin: chemin, log: m.o.Log}
	relu.relire(m.date)
	if len(relu.points) != 4 {
		t.Fatalf("%+v", relu.points)
	}
}

// Une très longue ligne de zéros, après une panne de courant, ne cache pas la suite.
func TestLigneDeZeros(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), Fichier)
	m := nouvelle(t, chemin)
	un := string(lignes([]Point{{"a.marche", m.date, 1}}))
	if err := os.WriteFile(chemin, []byte(un+strings.Repeat("\x00", 100_000)+"\n"+un), 0o600); err != nil {
		t.Fatal(err)
	}
	m.s.relire()
	if len(m.s.file.points) != 2 {
		t.Fatalf("%d", len(m.s.file.points))
	}
}
