package linky

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

func paris(t *testing.T) *time.Location {
	t.Helper()
	l, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func jourA(t *testing.T, date string) time.Time {
	t.Helper()
	j, err := time.ParseInLocation(time.DateOnly, date, paris(t))
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func lireFichier(t *testing.T, nom string) []point {
	t.Helper()
	corps, err := os.ReadFile("testdata/" + nom)
	if err != nil {
		t.Fatal(err)
	}
	points, err := lirePoints(corps)
	if err != nil {
		t.Fatal(err)
	}
	return points
}

// E08-REQ-01 : la courbe et les totaux d'Enedis donnent la même énergie.
func TestReponsesReelles(t *testing.T) {
	jours := joursDe(lireFichier(t, "200_courbe_de_charge_consommation.json"), jourA(t, "2026-11-23"), jourA(t, "2026-11-26"))
	quotidien := totauxDe(lireFichier(t, "200_consommation_quotidienne.json"), "2026-11-23", "2026-11-26")
	attendus := []int{5248, 6159, 5071}
	if len(jours) != 3 || len(quotidien) != 3 {
		t.Fatalf("%d et %d jours", len(jours), len(quotidien))
	}
	for i, wh := range attendus {
		date := "2026-11-" + strconv.Itoa(23+i)
		if j := jours[i]; j.Date != date || j.Wh == nil || *j.Wh != wh || len(j.W) != 96 {
			t.Errorf("courbe : %+v, attendu %s %d Wh", j, date, wh)
		}
		if q := quotidien[i]; q.Date != date || *q.Wh != wh {
			t.Errorf("total : %+v, attendu %s %d Wh", q, date, wh)
		}
	}
	if *jours[0].W[0] != 148 {
		t.Errorf("premier quart d'heure : %d W", *jours[0].W[0])
	}
}

// E08-REQ-01 : jours de 23 et 25 heures, quelle que soit la façon d'écrire la
// fin du quart d'heure qui touche le changement.
func TestChangementDHeure(t *testing.T) {
	for _, c := range []struct {
		date   string
		quarts int
	}{{"2026-03-29", 92}, {"2026-10-25", 100}, {"2026-12-30", 96}} {
		for _, autre := range []bool{false, true} {
			de := jourA(t, c.date)
			a := de.AddDate(0, 0, 1)
			var points []point
			somme := 0
			for u := de; u.Before(a); u = u.Add(quart) {
				fin := u.Add(quart).Format(formatPoint)
				if autre {
					fin = finSansChangement(u)
				}
				v := 100 + 4*len(points)
				somme += v
				points = append(points, point{v, fin, pasCourbe})
			}
			jours := joursDe(points, de, a)
			if len(jours) != 1 || len(jours[0].W) != c.quarts || jours[0].Wh == nil || *jours[0].Wh != somme/4 {
				t.Fatalf("%s (%v) : %+v", c.date, autre, jours)
			}
			for i, w := range jours[0].W {
				if *w != 100+4*i {
					t.Fatalf("%s (%v) : quart d'heure %d à %d W", c.date, autre, i, *w)
				}
			}
		}
	}
}

func TestJourIncomplet(t *testing.T) {
	de := jourA(t, "2026-12-29")
	points := []point{
		{100, "2026-12-29 00:15:00", pasCourbe}, {200, "2026-12-29 00:30:00", "PT30M"},
		{300, "2026-12-28 23:00:00", pasCourbe}, {400, "illisible", pasCourbe},
	}
	jours := joursDe(points, de, de.AddDate(0, 0, 2))
	if len(jours) != 1 || jours[0].Wh != nil || *jours[0].W[0] != 100 || jours[0].W[1] != nil {
		t.Fatalf("%+v", jours)
	}
}

func TestLireReponse(t *testing.T) {
	for _, corps := range []string{"", "[]", "{}", "<html>"} {
		if _, err := lirePoints([]byte(corps)); err == nil {
			t.Errorf("%q admis", corps)
		}
	}
	p, err := lirePoints([]byte(`{"grandeur":[{"grandeurMetier":"PROD","points":[{"v":"9","d":"2026-01-01"}]},
		{"grandeurMetier":"CONS","points":[{"v":12,"d":"2026-01-01"},{"v":"-1","d":"2026-01-02"},{"v":null,"d":"2026-01-03"},{"v":"NaN","d":"2026-01-04"}]}]}`))
	if err != nil || len(p) != 1 || p[0].valeur != 12 {
		t.Fatalf("%+v %v", p, err)
	}
}

// E08-REQ-09 : les deux variables ensemble, jamais citées.
func TestLireAcces(t *testing.T) {
	if a, err := LireAcces("", ""); a != nil || err != nil {
		t.Fatalf("%v %v", a, err)
	}
	for _, c := range [][2]string{{"secret", ""}, {"", "12345678901234"}, {"secret", "1234567890123"}, {"secret", "1234567890123x"}, {"sec ret", "12345678901234"}, {"secret\n", "12345678901234"}} {
		if _, err := LireAcces(c[0], c[1]); err == nil || contient(err.Error(), "secret", "123456") {
			t.Errorf("%q : %v", c, err)
		}
	}
	a, err := LireAcces("secret", "12345678901234")
	if err != nil {
		t.Fatal(err)
	}
	if dit := fmt.Sprintf("%v %+v %#v", a, a, a); contient(dit, "secret", "1234567") {
		t.Error(dit)
	}
}
