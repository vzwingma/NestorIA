package linky

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/linky/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

func contient(s string, interdits ...string) bool {
	return slices.ContainsFunc(interdits, func(i string) bool { return strings.Contains(s, i) })
}

// memoire remplace MongoDB, avec les mêmes règles.
type memoire struct {
	jours map[string]Jour
	panne error
}

func (m *memoire) Repondre(context.Context) error { return m.panne }
func (m *memoire) RangerDetail(_ context.Context, jours []Jour) error {
	for _, j := range jours {
		m.jours[j.Date] = j
	}
	return m.panne
}
func (m *memoire) RangerTotaux(_ context.Context, jours []Jour) error {
	for _, j := range jours {
		if m.jours[j.Date].Wh == nil {
			m.jours[j.Date] = j
		}
	}
	return m.panne
}
func (m *memoire) Lire(_ context.Context, de, a string, detail bool) ([]Jour, error) {
	var out []Jour
	for _, d := range m.dates() {
		if d >= de && d < a {
			j := m.jours[d]
			if !detail {
				j.W = nil
			}
			out = append(out, j)
		}
	}
	return out, m.panne
}
func (m *memoire) Bornes(context.Context) (Bornes, error) {
	d := m.dates()
	if len(d) == 0 {
		return Bornes{}, m.panne
	}
	b := Bornes{Premiere: d[0], Derniere: d[len(d)-1]}
	for _, j := range d {
		if m.jours[j].W != nil {
			b.DetailDepuis = j
			break
		}
	}
	return b, m.panne
}
func (m *memoire) dates() []string {
	var d []string
	for k := range m.jours {
		d = append(d, k)
	}
	slices.Sort(d)
	return d
}

// maison : le service, un faux Conso API, une base en mémoire et une horloge
// que le test fait avancer.
type maison struct {
	t          *testing.T
	faux       *faux.Faux
	base       *memoire
	registre   *alertes.Registre
	service    *Service
	o          Options
	maintenant time.Time
	logs       bytes.Buffer
	disque     error
}

func ouvrir(t *testing.T, debut string) *maison {
	t.Helper()
	m := &maison{t: t, base: &memoire{jours: map[string]Jour{}}, registre: alertes.Nouveau(nil), maintenant: jourA(t, debut).Add(20 * time.Hour)}
	m.faux = &faux.Faux{Fuseau: paris(t), Premier: "2010-01-01"}
	serveur := httptest.NewServer(m.faux)
	t.Cleanup(serveur.Close)
	acces, err := LireAcces(faux.Jeton, faux.PRM)
	if err != nil {
		t.Fatal(err)
	}
	m.o = Options{
		Acces: acces, Adresse: serveur.URL, Base: m.base, Fuseau: paris(t), Alertes: m.registre,
		Chemin: filepath.Join(t.TempDir(), Fichier),
		EcrireFichier: func(chemin string, data []byte) error {
			if m.disque != nil {
				return m.disque
			}
			return secrets.EcrireAtomique(chemin, data)
		},
		Horloge: func() time.Time { return m.maintenant }, Synchronisee: func() (bool, error) { return true, nil },
		Log: slog.New(slog.NewTextHandler(&m.logs, nil)),
	}
	m.redemarrer()
	return m
}

func (m *maison) redemarrer() { m.service = Nouveau(m.o) }

// passer avance de quart d'heure en quart d'heure ; Enedis publie la veille
// à 8 h, sauf si « publie » dit non.
func (m *maison) passer(duree time.Duration, publie bool) {
	for fin := m.maintenant.Add(duree); m.maintenant.Before(fin); m.maintenant = m.maintenant.Add(quart) {
		if publie && m.maintenant.Hour() >= 8 {
			m.faux.Dernier = m.maintenant.AddDate(0, 0, -1).Format(time.DateOnly)
		}
		m.service.Tour(context.Background())
	}
}

func (m *maison) jusqua(date string, publie bool) {
	m.passer(jourA(m.t, date).Add(20*time.Hour).Sub(m.maintenant), publie)
}

// nouvelles demandes depuis la dernière fois.
func (m *maison) demandes(depuis int) []faux.Demande {
	d, doublee := m.faux.Demandes()
	if doublee {
		m.t.Error("deux requêtes à la fois")
	}
	return d[depuis:]
}

func (m *maison) ouverte(typ string) bool { return m.registre.EstOuverte(typ, cible) }

func (m *maison) etat(attendu string) {
	m.t.Helper()
	if e := m.service.Mesures()[0].Etat; e != attendu {
		m.t.Errorf("mesure %q, attendu %q", e, attendu)
	}
}

const (
	detail = "courbe_de_charge_consommation"
	parDay = "consommation_quotidienne"
)

// E08-REQ-01, 04 : rien le premier jour, puis un relevé et un lot par matin,
// jusqu'à 36 mois.
func TestMiseEnService(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.passer(3*time.Hour, true)
	if d := m.demandes(0); len(d) != 0 {
		t.Fatalf("requêtes le premier jour : %v", d)
	}
	m.jusqua("2026-12-31", true)
	attendu := []faux.Demande{
		{Mesure: detail, De: "2026-12-21", A: "2026-12-28"}, {Mesure: parDay, De: "2025-12-21", A: "2026-12-21"},
		{Mesure: detail, De: "2026-12-22", A: "2026-12-29"}, {Mesure: parDay, De: "2024-12-21", A: "2025-12-21"},
		{Mesure: detail, De: "2026-12-23", A: "2026-12-30"}, {Mesure: parDay, De: "2023-12-30", A: "2024-12-21"},
		{Mesure: detail, De: "2026-12-24", A: "2026-12-31"},
	}
	if d := m.demandes(0); !slices.Equal(d, attendu) {
		t.Fatalf("%v", d)
	}
	dates := m.base.dates()
	if len(dates) != 1097 || dates[0] != "2023-12-30" || dates[len(dates)-1] != "2026-12-30" {
		t.Errorf("%d jours, de %s à %s", len(dates), dates[0], dates[len(dates)-1])
	}
	if j := m.base.jours["2026-12-30"]; len(j.W) != 96 || *j.Wh != faux.Watts("2026-12-30")*24 {
		t.Errorf("%+v", j)
	}
	m.etat("normale")
	if i, err := os.Stat(m.o.Chemin); err != nil || i.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", i, err)
	}
	m.sansSecret()
}

// sansSecret : ni jeton ni compteur dans les logs, le carnet ou les alertes (E08-REQ-09).
func (m *maison) sansSecret() {
	m.t.Helper()
	carnet, _ := os.ReadFile(m.o.Chemin)
	dit := m.logs.String() + string(carnet)
	for _, a := range m.registre.Conserver() {
		dit += a.Message
	}
	if contient(dit, faux.Jeton, faux.PRM, faux.PRM[:8]) {
		m.t.Errorf("secret visible : %s", dit)
	}
}

// E08-REQ-04 : un compteur récent, ou un lot plus court que prévu.
func TestLotRefuse(t *testing.T) {
	m := ouvrir(t, "2026-12-01")
	m.faux.Premier, m.faux.LotMax = "2026-09-01", 100
	m.jusqua("2026-12-20", true)
	if d := m.base.dates(); d[0] > "2026-09-08" {
		t.Errorf("repris depuis %s seulement", d[0])
	}
	if !m.service.carnet.Passe.Fini {
		t.Errorf("reprise sans fin : %+v", m.service.carnet.Passe)
	}
	m.sansSecret()
}

// E08-REQ-02 : erreurs répétées et redémarrages.
func TestLimiteDuJour(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.faux.Statut = 500
	for range 10 {
		m.passer(2*time.Hour+25*time.Minute, true)
		m.redemarrer()
	}
	d := m.demandes(0)
	if len(d) != 2 || d[0].Mesure != detail || d[1] != d[0] {
		t.Fatalf("%v", d)
	}
	m.jusqua("2026-12-29", true)
	if d := m.demandes(0); len(d) != 4 {
		t.Fatalf("%v", d)
	}
	m.sansSecret()
}

// La veille publiée en retard, une seule reprise, puis le lot.
func TestVeilleEnRetard(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.faux.Dernier = "2026-12-26"
	m.jusqua("2026-12-28", false)
	d := m.demandes(0)
	if len(d) != 3 || d[1].Mesure != detail || d[2].Mesure != parDay {
		t.Fatalf("%v", d)
	}
	if m.service.carnet.Dernier != "2026-12-26" {
		t.Error(m.service.carnet.Dernier)
	}
}

// E08-REQ-02 : sans base, sans disque ou sans internet, rien ne part.
func TestRienNePart(t *testing.T) {
	for nom, panne := range map[string]func(*maison, bool){
		"base": func(m *maison, oui bool) {
			m.base.panne = nil
			if oui {
				m.base.panne = errors.New("injoignable")
			}
		},
		"disque": func(m *maison, oui bool) {
			m.disque = nil
			if oui {
				m.disque = errors.New("plein")
			}
		},
		"internet": func(m *maison, oui bool) {
			if oui {
				m.registre.Ouvrir(alertes.InternetCoupe, internet, "coupé")
			} else {
				m.registre.Resoudre(alertes.InternetCoupe, internet)
			}
		},
		"horloge": func(m *maison, oui bool) {
			m.o.Synchronisee = func() (bool, error) { return !oui, nil }
			m.redemarrer()
		},
	} {
		t.Run(nom, func(t *testing.T) {
			m := ouvrir(t, "2026-12-27")
			m.passer(time.Hour, true)
			panne(m, true)
			m.passer(17*time.Hour, true)
			if d := m.demandes(0); len(d) != 0 {
				t.Fatalf("%v", d)
			}
			panne(m, false)
			m.passer(2*time.Hour, true)
			if d := m.demandes(0); len(d) != 2 {
				t.Fatalf("après la panne : %v", d)
			}
		})
	}
}

// Une horloge qui recule ne rend aucune requête ; un carnet abîmé non plus.
func TestCarnetPrudent(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.jusqua("2026-12-28", true)
	n := len(m.demandes(0))
	m.maintenant = m.maintenant.AddDate(0, 0, -2)
	m.passer(3*time.Hour, false)
	if err := os.WriteFile(m.o.Chemin, []byte(`{"heure":600`), 0o600); err != nil {
		t.Fatal(err)
	}
	m.maintenant = jourA(t, "2026-12-29").Add(9 * time.Hour)
	m.redemarrer()
	m.passer(10*time.Hour, true)
	if d := m.demandes(n); len(d) != 0 {
		t.Fatalf("%v", d)
	}
	if !strings.Contains(m.logs.String(), "carnet du Linky illisible") {
		t.Error(m.logs.String())
	}
}

// E08-REQ-03 : 4 jours de panne se rattrapent en un relevé ; 12 jours, en plus
// d'un lot de 7 jours par matin.
func TestPannes(t *testing.T) {
	m := ouvrir(t, "2026-11-01")
	m.jusqua("2026-11-10", true)
	couper := func(jours int) int {
		m.maintenant = m.maintenant.AddDate(0, 0, jours)
		m.redemarrer()
		return len(m.demandes(0))
	}
	complets := func(jusque string) {
		t.Helper()
		for d := "2026-11-02"; d <= jusque; d = lendemain(d) {
			if len(m.base.jours[d].W) != 96 {
				t.Errorf("%s sans détail", d)
			}
		}
	}
	n := couper(4)
	m.jusqua("2026-11-15", true)
	if d := m.demandes(n); len(d) != 1 && len(d) != 2 {
		t.Fatalf("%v", d)
	}
	complets("2026-11-14")
	n = couper(20) // retour le 5 au soir : relevé dû aussitôt
	m.jusqua("2026-12-08", true)
	courbe := func(de, a string) faux.Demande { return faux.Demande{Mesure: detail, De: de, A: a} }
	attendu := []faux.Demande{
		courbe("2026-11-28", "2026-12-05"), courbe("2026-11-15", "2026-11-22"),
		courbe("2026-11-29", "2026-12-06"), courbe("2026-11-22", "2026-11-28"),
		courbe("2026-11-30", "2026-12-07"), courbe("2026-12-01", "2026-12-08"),
	}
	if d := m.demandes(n); !slices.Equal(d, attendu) {
		t.Errorf("%v", d)
	}
	complets("2026-12-07")
}

// E08-REQ-03 : un jour jamais complet sort de la semaine relue ; son total est
// alors demandé. Il ne compte pas comme un jour nouveau.
func TestJourJamaisComplet(t *testing.T) {
	m := ouvrir(t, "2026-11-01")
	m.faux.Incomplet = "2026-11-08"
	m.jusqua("2026-11-09", true)
	if m.service.carnet.Dernier != "2026-11-07" {
		t.Errorf("dernier jour complet : %s", m.service.carnet.Dernier)
	}
	n := len(m.demandes(0))
	m.jusqua("2026-11-20", true)
	var lots []faux.Demande
	for _, d := range m.demandes(n) {
		if d.De == "2026-11-08" && d.A == "2026-11-09" {
			lots = append(lots, d)
		}
	}
	if len(lots) != 2 || lots[0].Mesure != detail || lots[1].Mesure != parDay {
		t.Errorf("%v", lots)
	}
	if j := m.base.jours["2026-11-08"]; j.Wh == nil || *j.Wh != faux.Watts("2026-11-08")*24 {
		t.Errorf("%+v", j)
	}
	if c := m.service.carnet; len(c.Trous) != 0 || c.Suite != "2026-11-20" {
		t.Errorf("%+v", c)
	}
}

// Un trou qu'Enedis ne rend plus est passé, sans bloquer la suite.
func TestTrouPerdu(t *testing.T) {
	m := ouvrir(t, "2026-11-01")
	m.jusqua("2026-11-10", true)
	m.maintenant = m.maintenant.AddDate(0, 0, 30)
	m.faux.Premier = "2026-11-25"
	m.jusqua("2026-12-20", true)
	if n := len(m.service.carnet.Trous); n != 0 {
		t.Fatalf("%+v", m.service.carnet.Trous)
	}
	if len(m.base.jours["2026-12-01"].W) != 96 {
		t.Error("1er décembre non relu")
	}
}

// E08-REQ-08 : jeton refusé, dit aussitôt et sans insister ; puis résolu.
func TestJetonRefuse(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.faux.Statut = 401
	m.jusqua("2026-12-28", true)
	if d := m.demandes(0); len(d) != 1 || !m.ouverte(alertes.LinkyRefuse) {
		t.Fatalf("%v", d)
	}
	m.etat("refuse")
	m.redemarrer()
	m.etat("refuse")
	m.jusqua("2027-01-02", true)
	if m.ouverte(alertes.LinkyEnRetard) {
		t.Error("deux alertes pour un jeton refusé")
	}
	m.faux.Statut = 0
	m.faux.Dernier = "2026-12-20" // jeton admis, même sans jour nouveau
	m.jusqua("2027-01-03", false)
	if m.ouverte(alertes.LinkyRefuse) {
		t.Error("alerte restée ouverte")
	}
	m.etat("en_retard")
	m.jusqua("2027-01-04", true)
	m.etat("normale")
	m.sansSecret()
}

// E08-REQ-08 : 3 jours sans jour nouveau.
func TestEnRetard(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	m.jusqua("2026-12-28", true)
	m.jusqua("2026-12-30", false)
	if m.ouverte(alertes.LinkyEnRetard) {
		t.Fatal("trop tôt")
	}
	m.jusqua("2026-12-31", false)
	if !m.ouverte(alertes.LinkyEnRetard) {
		t.Fatal("alerte absente")
	}
	m.etat("en_retard")
	m.jusqua("2027-01-01", true)
	if m.ouverte(alertes.LinkyEnRetard) {
		t.Fatal("alerte restée ouverte")
	}
	m.etat("normale")
}

// Une longue absence n'alerte pas avant que le relevé ait eu sa chance.
func TestRetourSansAlerte(t *testing.T) {
	m := ouvrir(t, "2026-12-10")
	m.jusqua("2026-12-11", true)
	m.maintenant = m.maintenant.AddDate(0, 0, 6)
	m.redemarrer()
	m.passer(2*time.Hour, true)
	if len(m.registre.Conserver()) != 0 {
		t.Errorf("%+v", m.registre.Conserver())
	}
}

// INV-1 : sans accès ou sans base, rien ne tourne et l'alerte est résolue.
func TestNonRegle(t *testing.T) {
	m := ouvrir(t, "2026-12-27")
	for _, changer := range []func(*Options){func(o *Options) { o.Acces = nil }, func(o *Options) { o.Base = nil }} {
		o := m.o
		changer(&o)
		m.registre.Ouvrir(alertes.LinkyRefuse, cible, "ancienne")
		s := Nouveau(o)
		s.Demarrer()
		s.Arreter()
		if len(s.Mesures()) != 0 || m.ouverte(alertes.LinkyRefuse) {
			t.Error("Linky encore actif")
		}
	}
	m.service.Demarrer()
	m.service.Arreter()
}

func ref[T any](v T) *T { return &v }

// Un total du passé n'écrase pas un jour connu : voir aussi TestLinkyDansMongoDB.
func TestLecture(t *testing.T) {
	m := ouvrir(t, "2026-12-31")
	m.o.Tarifs = []modele.Tarif{{Depuis: "2026-02-01", KwhEur: 0.2}, {Depuis: "2026-11-16", KwhEur: 0.25, AbonnementAnEur: ref(182.5)}}
	m.redemarrer()
	mettre := func(date string, wh int) { m.base.jours[date] = Jour{Date: date, Wh: &wh} }
	mettre("2026-01-31", 9000)
	mettre("2026-11-15", 5000)
	mettre("2026-11-16", 5000)
	mettre("2026-11-30", 1000)
	mettre("2026-12-01", 2000)
	w := make([]*int, 100)
	for i := range w {
		w[i] = ref(400)
	}
	w[0], w[1], w[2], w[3], w[4] = nil, nil, nil, nil, nil
	m.base.jours["2026-10-25"] = Jour{Date: "2026-10-25", W: w}

	lire := func(periode, date string) *modele.Energie {
		t.Helper()
		e, err := m.service.Lire(context.Background(), periode, date)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	n := lire("mois", "2026-11-20")
	if n.Pas != "P1D" || len(n.Debuts) != 30 || !n.De.Equal(jourA(t, "2026-11-01")) || !n.A.Equal(jourA(t, "2026-12-01")) {
		t.Fatalf("%+v", n)
	}
	if *n.Wh[14] != 5000 || *n.Eur[14] != 1 || *n.Eur[15] != 1.25 || n.Wh[0] != nil || n.Eur[0] != nil {
		t.Errorf("%v %v", n.Wh, n.Eur)
	}
	if s := n.Total; *s.Wh != 11000 || *s.Eur != 2.5 || s.JoursConnus != 3 || s.Jours != 30 || s.AbonnementEur != nil {
		t.Errorf("%+v", s)
	}
	if s := lire("mois", "2026-12-05").Total; *s.AbonnementEur != 15 || s.Jours != 30 || s.JoursConnus != 1 {
		t.Errorf("mois en cours : %+v", s) // le 31 n'est pas fini
	}
	a := lire("annee", "2026-06-01")
	if a.Pas != "P1M" || len(a.Debuts) != 12 || *a.Wh[10] != 11000 || *a.Eur[10] != 2.5 || a.Eur[0] != nil || *a.Wh[0] != 9000 || *a.Total.Wh != 22000 || a.Total.Eur != nil {
		t.Errorf("%+v", a)
	}
	s := lire("semaine", "2026-11-18")
	if len(s.Wh) != 7 || !s.De.Equal(jourA(t, "2026-11-16")) || *s.Wh[0] != 5000 || s.Total.AbonnementEur != nil {
		t.Errorf("%+v", s)
	}
	j := lire("jour", "2026-10-25")
	if j.Pas != "PT1H" || len(j.Wh) != 25 || j.Wh[0] != nil || *j.Wh[1] != 300 || *j.Wh[2] != 400 || *j.Eur[2] != 0.08 || j.Total.Wh != nil || j.Total.JoursConnus != 0 {
		t.Errorf("%+v", j)
	}
	if j := lire("jour", "2026-11-15"); *j.Total.Wh != 5000 || j.Wh[3] != nil {
		t.Errorf("total sans détail : %+v", j)
	}
	if *j.Premiere != "2026-01-31" || *j.Derniere != "2026-12-01" || *j.DetailDepuis != "2026-10-25" {
		t.Errorf("%s %s %s", *j.Premiere, *j.Derniere, *j.DetailDepuis)
	}
}

func TestLectureRefusee(t *testing.T) {
	m := ouvrir(t, "2026-12-31")
	motif := func(periode, date string) string {
		_, err := m.service.Lire(context.Background(), periode, date)
		var r *modele.RefusHistorique
		if !errors.As(err, &r) {
			t.Fatalf("%v", err)
		}
		return r.Motif
	}
	for _, c := range [][2]string{{"heure", "2026-12-30"}, {"jour", "hier"}, {"jour", "1999-01-01"}, {"jour", "2027-01-01"}} {
		if r := motif(c[0], c[1]); r != "requete_invalide" {
			t.Errorf("%v : %s", c, r)
		}
	}
	if e, err := m.service.Lire(context.Background(), "jour", "2026-12-31"); err != nil || e.Premiere != nil || e.Total.Wh != nil {
		t.Errorf("base vide : %+v %v", e, err)
	}
	m.base.panne = errors.New("injoignable")
	if r := motif("mois", "2026-12-30"); r != "historique_injoignable" {
		t.Error(r)
	}
	m.o.Base = nil
	m.redemarrer()
	if r := motif("mois", "2026-12-30"); r != "historique_injoignable" {
		t.Error(r)
	}
}
