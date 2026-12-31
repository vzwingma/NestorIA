package linky

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Formats des dates d'Enedis, à l'heure de Paris.
const (
	formatPoint = "2006-01-02 15:04:05"
	quart       = 15 * time.Minute
	pasCourbe   = "PT15M"
)

// Jour de consommation, à l'heure de Paris.
type Jour struct {
	Date string // AAAA-MM-JJ
	// Wh du jour ; nil s'il manque des quarts d'heure.
	Wh *int
	// W : puissance moyenne de chaque quart d'heure (96 valeurs, 92 ou 100 au
	// changement d'heure), nil si elle manque ; vide pour un jour connu par son
	// seul total.
	W []*int
}

// Point rendu par Conso API, tel quel.
type point struct {
	valeur int
	date   string
	pas    string
}

// joursDe range les points d'une courbe par jour. La date d'un point est la fin
// de son quart d'heure. Seuls les jours de « de » (compris) à « a » (exclu)
// sont rendus, et seulement s'ils ont au moins une valeur.
func joursDe(points []point, de, a time.Time) []Jour {
	type place struct{ jour, rang int }
	var jours []Jour
	places := map[string][]place{}
	for d := de; d.Before(a); d = d.AddDate(0, 0, 1) {
		demain := d.AddDate(0, 0, 1)
		j := Jour{Date: d.Format(time.DateOnly), W: make([]*int, int(demain.Sub(d)/quart))}
		for rang := range j.W {
			debut := d.Add(time.Duration(rang) * quart)
			p := place{len(jours), rang}
			fin := debut.Add(quart).Format(formatPoint)
			places[fin] = append(places[fin], p)
			// Au changement d'heure, la fin d'un quart d'heure s'écrit de deux
			// façons : l'heure d'avant ou celle d'après.
			if autre := finSansChangement(debut); autre != fin {
				places[autre] = append(places[autre], p)
			}
		}
		jours = append(jours, j)
	}
	for _, p := range points {
		if p.pas != pasCourbe {
			continue
		}
		// L'heure doublée de fin octobre : le premier point va au premier
		// quart d'heure libre, le second au suivant.
		for _, l := range places[p.date] {
			if w := jours[l.jour].W; w[l.rang] == nil {
				w[l.rang] = &p.valeur
				break
			}
		}
	}
	out := jours[:0]
	for _, j := range jours {
		if connus, total := additionner(j.W); connus > 0 {
			if connus == len(j.W) {
				j.Wh = &total
			}
			out = append(out, j)
		}
	}
	return out
}

func finSansChangement(debut time.Time) string {
	return time.Date(debut.Year(), debut.Month(), debut.Day(), debut.Hour(), debut.Minute(), 0, 0, time.UTC).
		Add(quart).Format(formatPoint)
}

// additionner rend le nombre de quarts d'heure connus et leur énergie en Wh.
func additionner(w []*int) (connus, wh int) {
	somme := 0
	for _, v := range w {
		if v != nil {
			connus++
			somme += *v
		}
	}
	return connus, int(math.Round(float64(somme) * quart.Hours()))
}

// totauxDe rend les totaux par jour, de « de » (compris) à « a » (exclu).
func totauxDe(points []point, de, a string) []Jour {
	var out []Jour
	for _, p := range points {
		date := p.date
		if len(date) > len(time.DateOnly) {
			date = date[:len(time.DateOnly)]
		}
		if _, err := time.Parse(time.DateOnly, date); err == nil && date >= de && date < a {
			out = append(out, Jour{Date: date, Wh: &p.valeur})
		}
	}
	return out
}

// lireValeur : un nombre positif, entre guillemets ou non.
func lireValeur(brut []byte) (int, bool) {
	v, err := strconv.ParseFloat(strings.Trim(string(brut), `"`), 64)
	if err != nil || math.IsNaN(v) || v < 0 || v > math.MaxInt32 {
		return 0, false
	}
	return int(math.Round(v)), true
}
