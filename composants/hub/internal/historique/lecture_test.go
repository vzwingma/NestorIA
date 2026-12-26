package historique

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

func motif(t *testing.T, err error, attendu string) {
	t.Helper()
	var r *modele.RefusHistorique
	if !errors.As(err, &r) || r.Motif != attendu || r.Detail == "" {
		t.Fatalf("%v, %s attendu", err, attendu)
	}
}

func heure(s string) time.Time {
	h, err := time.ParseInLocation("2006-01-02 15:04", s, paris)
	if err != nil {
		panic(err)
	}
	return h
}

func (m *maison) mesurer(serie, h string, v float64) {
	_ = m.base.Ecrire(context.Background(), []Point{{serie, heure(h), v}})
}

func (m *maison) lire(d modele.DemandeHistorique) *modele.Historique {
	m.t.Helper()
	if d.Role == "" {
		d.Role = modele.Utilisateur
	}
	h, err := m.s.Lire(context.Background(), d)
	if err != nil {
		m.t.Fatal(err)
	}
	for _, s := range h.Series {
		if len(s.Moy) != len(h.Debuts) {
			m.t.Fatalf("%d valeurs pour %d intervalles", len(s.Moy), len(h.Debuts))
		}
	}
	return h
}

// E05-REQ-37, 71 : bornes à l'heure de Paris, intervalles depuis minuit, jours
// de 23 et 25 heures.
func TestPeriodes(t *testing.T) {
	m := nouvelle(t, "")
	m.date = heure("2027-06-01 12:00")
	for _, c := range []struct {
		periode, date, pas, de, a string
		n                         int
	}{
		{"jour", "2026-12-24", "PT10M", "2026-12-24 00:00", "2026-12-25 00:00", 144},
		{"jour", "2026-10-25", "PT10M", "2026-10-25 00:00", "2026-10-26 00:00", 150},
		{"jour", "2027-03-28", "PT10M", "2027-03-28 00:00", "2027-03-29 00:00", 138},
		{"semaine", "2026-12-27", "PT1H", "2026-12-21 00:00", "2026-12-28 00:00", 168},
		{"semaine", "2026-12-21", "PT1H", "2026-12-21 00:00", "2026-12-28 00:00", 168},
		{"semaine", "2026-10-25", "PT1H", "2026-10-19 00:00", "2026-10-26 00:00", 169},
		{"mois", "2027-03-31", "PT3H", "2027-03-01 00:00", "2027-04-01 00:00", 31 * 8},
		{"mois", "2026-10-02", "PT3H", "2026-10-01 00:00", "2026-11-01 00:00", 31*8 + 1},
		{"annee", "2026-12-25", "P1D", "2026-01-01 00:00", "2027-01-01 00:00", 365},
	} {
		h := m.lire(modele.DemandeHistorique{Series: []string{climat + ".temperature"}, Periode: c.periode, Date: c.date})
		if !h.De.Equal(heure(c.de)) || !h.A.Equal(heure(c.a)) || h.Pas != c.pas || len(h.Debuts) != c.n {
			t.Errorf("%s %s : %v à %v, %s, %d intervalles", c.periode, c.date, h.De, h.A, h.Pas, len(h.Debuts))
		}
	}
	// En cours : la fin reste calendaire, les intervalles s'arrêtent à maintenant.
	h := m.lire(modele.DemandeHistorique{Series: []string{climat + ".temperature"}, Periode: "jour", Date: "2027-06-01"})
	if !h.A.Equal(heure("2027-06-02 00:00")) || len(h.Debuts) != 73 {
		t.Errorf("%v, %d", h.A, len(h.Debuts))
	}
}

func egal(p *float64, v float64) bool { return p != nil && *p == v }

// E05-REQ-70, 71 : moyenne pondérée par la durée, minimum, maximum, trous.
func TestResume(t *testing.T) {
	m := nouvelle(t, "")
	m.date = heure("2026-12-31 12:00")
	s := climat + ".temperature"
	m.mesurer(s, "2026-12-20 23:30", 18) // la veille : vaut encore à minuit
	m.mesurer(s, "2026-12-21 00:45", 20)
	m.mesurer(s, "2026-12-21 06:00", 21)
	m.mesurer(s, "2026-12-21 06:30", Inconnue)
	h := m.lire(modele.DemandeHistorique{Series: []string{s}, Periode: "semaine", Date: "2026-12-24"})
	r := h.Series[0]
	if r.Unite != celsius || r.Nombre != nil || !r.Premiere.Equal(heure("2026-12-20 23:30")) {
		t.Fatalf("%+v", r)
	}
	if !egal(r.Moy[0], 18.5) || !egal(r.Min[0], 18) || !egal(r.Max[0], 20) || !egal(r.Moy[1], 20) || !egal(r.Moy[2], 20) {
		t.Errorf("début : %v %v %v", *r.Moy[0], *r.Min[0], *r.Max[0])
	}
	// Le point de 0 h 45 vaut 2 heures : plus rien ensuite, jusqu'à 6 h.
	if r.Moy[3] != nil || r.Min[3] != nil || r.Moy[5] != nil || !egal(r.Moy[6], 21) || r.Moy[7] != nil {
		t.Error("trou mal rendu")
	}
}

// Booléens : part du temps et passages ; ni répétition ni retour d'inconnu.
func TestPassages(t *testing.T) {
	m := nouvelle(t, "")
	m.date = heure("2026-12-31 12:00")
	s := porte + ".ouvert"
	for _, p := range []struct {
		h string
		v float64
	}{{"21 00:00", 0}, {"21 00:10", 1}, {"21 00:25", 0}, {"21 00:40", 1}, {"21 01:00", 1}, {"21 01:30", 0},
		{"21 02:00", Inconnue}, {"21 02:30", 1}, {"21 02:40", 0}, {"21 08:00", 1}, {"21 09:00", 0}, {"21 09:59", 1}} {
		m.mesurer(s, "2026-12-"+p.h, p.v)
	}
	d := modele.DemandeHistorique{Series: []string{s}, Periode: "semaine", Date: "2026-12-21"}
	r := m.lire(d).Series[0]
	if r.Unite != proportion || !egal(r.Moy[0], 0.5833) || *r.Nombre[0] != 2 || *r.Nombre[1] != 0 || !egal(r.Moy[1], 0.5) {
		t.Errorf("%v %d", *r.Moy[0], *r.Nombre[0])
	}
	if *r.Nombre[2] != 0 || r.Nombre[6] != nil || *r.Nombre[8] != 0 || *r.Nombre[9] != 1 {
		t.Error("passage compté sans valeur connue avant lui, ou manqué")
	}
	d.Pas = "PT10M"
	h := m.lire(d)
	if r = h.Series[0]; h.Pas != "PT10M" || len(h.Debuts) != 7*144 || r.Min != nil || r.Max != nil || *r.Nombre[1] != 1 || !egal(r.Moy[1], 1) {
		t.Errorf("%s, %d intervalles", h.Pas, len(h.Debuts))
	}
}

// E05-REQ-72, 76 et demandes illisibles.
func TestRefus(t *testing.T) {
	m := nouvelle(t, "")
	bonne := func() modele.DemandeHistorique {
		return modele.DemandeHistorique{Series: []string{porte + ".ouvert"}, Periode: "jour", Date: "2026-12-25", Role: modele.Utilisateur}
	}
	neuf := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	for nom, c := range map[string]struct {
		changer func(*modele.DemandeHistorique)
		motif   string
	}{
		"période":            {func(d *modele.DemandeHistorique) { d.Periode = "siecle" }, modele.HistoriqueInvalide},
		"date":               {func(d *modele.DemandeHistorique) { d.Date = "25/12/2026" }, modele.HistoriqueInvalide},
		"date trop ancienne": {func(d *modele.DemandeHistorique) { d.Date = "0001-01-01" }, modele.HistoriqueInvalide},
		"futur":              {func(d *modele.DemandeHistorique) { d.Date = "2026-12-26" }, modele.HistoriqueInvalide},
		"aucune série":       {func(d *modele.DemandeHistorique) { d.Series = []string{""} }, modele.HistoriqueInvalide},
		"série vide":         {func(d *modele.DemandeHistorique) { d.Series = append(d.Series, "") }, modele.HistoriqueInvalide},
		"neuf séries":        {func(d *modele.DemandeHistorique) { d.Series = neuf }, modele.HistoriqueInvalide},
		"pas inconnu":        {func(d *modele.DemandeHistorique) { d.Pas, d.Periode = "PT1M", "semaine" }, modele.HistoriqueInvalide},
		"pas hors semaine":   {func(d *modele.DemandeHistorique) { d.Pas = "PT10M" }, modele.HistoriqueInvalide},
		"cinq séries fines":  {func(d *modele.DemandeHistorique) { d.Series, d.Pas, d.Periode = neuf[:5], "PT10M", "semaine" }, modele.HistoriqueInvalide},
		"série inconnue":     {func(d *modele.DemandeHistorique) { d.Series = []string{porte + ".niveau"} }, modele.SerieInconnue},
		"mesure technique":   {func(d *modele.DemandeHistorique) { d.Series = []string{piMemoire} }, modele.HistoriqueInterdit},
		"technique inexistant": {func(d *modele.DemandeHistorique) {
			d.Series, d.Role = []string{"raspberry_pi.age"}, modele.Administrateur
		}, modele.SerieInconnue},
	} {
		d := bonne()
		c.changer(&d)
		_, err := m.s.Lire(context.Background(), d)
		t.Run(nom, func(t *testing.T) { motif(t, err, c.motif) })
	}
	d := bonne()
	d.Series, d.Role = []string{piMemoire}, modele.Administrateur
	m.lire(d)
	m.base.panne = errors.New("coupure")
	_, err := m.s.Lire(context.Background(), bonne())
	motif(t, err, modele.HistoriqueInjoignable)
}

// E05-REQ-76, AD-75 : une base muette ne retient pas plus de 6 s, et une
// deuxième lecture attend son tour dans cette limite.
func TestLectureBornee(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := nouvelle(t, "")
		m.base.lente = true
		debut := time.Now()
		fini := make(chan error, 2)
		for range 2 {
			go func() {
				_, err := m.s.Lire(context.Background(), modele.DemandeHistorique{Series: []string{porte + ".ouvert"}, Periode: "jour", Date: "2026-12-25", Role: modele.Utilisateur})
				fini <- err
			}()
		}
		for range 2 {
			motif(t, <-fini, modele.HistoriqueInjoignable)
		}
		if d := time.Since(debut); d != lectureMax {
			t.Fatalf("%v", d)
		}
	})
}

// AD-75 : la plus grosse réponse tient dans les 100 ko de la liaison distante.
func TestTailleDeLaReponse(t *testing.T) {
	m := nouvelle(t, "")
	m.date = heure("2027-01-02 12:00")
	eqs := []modele.Equipement{}
	var series []string
	for i := range 8 {
		id := "01a29939-0000-7000-8000-00000000001" + string(rune('0'+i))
		eqs = append(eqs, modele.Equipement{ID: id, Type: modele.Lumiere, Capacites: []modele.Capacite{modele.Marche}})
		series = append(series, id+".marche")
	}
	m.o.Equipements = eqs
	m.s = Nouveau(m.o)
	for i, s := range series {
		for h := range 366 * 24 {
			t := heure("2026-01-01 00:00").Add(time.Duration(h)*time.Hour + time.Duration(i*h%50)*time.Minute)
			_ = m.base.Ecrire(context.Background(), []Point{{s, t, float64(h % 2)}})
		}
	}
	for _, d := range []modele.DemandeHistorique{
		{Series: series, Periode: "annee", Date: "2026-06-01"},
		{Series: series[:4], Periode: "semaine", Date: "2026-06-01", Pas: "PT10M"},
		{Series: series, Periode: "mois", Date: "2026-10-01"},
		{Series: series, Periode: "semaine", Date: "2026-06-01"},
	} {
		b, err := json.Marshal(m.lire(d))
		if err != nil || len(b) > 100_000 {
			t.Errorf("%s : %d octets, %v", d.Periode, len(b), err)
		}
		t.Log(d.Periode, d.Pas, len(b))
	}
}
