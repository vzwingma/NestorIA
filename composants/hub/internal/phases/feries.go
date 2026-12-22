package phases

import (
	"slices"
	"strings"
	"time"
)

// JourFerie de métropole.
type JourFerie struct {
	Date string `json:"date"` // AAAA-MM-JJ
	Nom  string `json:"nom"`
}

// paques renvoie le dimanche de Pâques (calcul grégorien de Meeus, Jones et
// Butcher).
func paques(annee int) time.Time {
	a, b, c := annee%19, annee/100, annee%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(annee, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}

// JoursFeries calcule les 11 jours fériés de métropole d'une année, dans
// l'ordre des dates, sans internet (E03 AD-3 ; remplace JoursFeries_API.lua).
func JoursFeries(annee int) []JourFerie {
	p := paques(annee)
	jour := func(mois time.Month, j int, nom string) JourFerie {
		return JourFerie{time.Date(annee, mois, j, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), nom}
	}
	mobile := func(apres int, nom string) JourFerie {
		return JourFerie{p.AddDate(0, 0, apres).Format(time.DateOnly), nom}
	}
	out := []JourFerie{
		jour(time.January, 1, "Jour de l'an"),
		mobile(1, "Lundi de Pâques"),
		jour(time.May, 1, "Fête du Travail"),
		jour(time.May, 8, "Victoire 1945"),
		mobile(39, "Ascension"),
		mobile(50, "Lundi de Pentecôte"),
		jour(time.July, 14, "Fête nationale"),
		jour(time.August, 15, "Assomption"),
		jour(time.November, 1, "Toussaint"),
		jour(time.November, 11, "Armistice 1918"),
		jour(time.December, 25, "Noël"),
	}
	slices.SortStableFunc(out, func(a, b JourFerie) int { return strings.Compare(a.Date, b.Date) })
	return out
}

// deRepos : samedi, dimanche ou jour férié, à la date locale du jour.
func deRepos(jour time.Time) bool {
	if w := jour.Weekday(); w == time.Saturday || w == time.Sunday {
		return true
	}
	date := jour.Format(time.DateOnly)
	return slices.ContainsFunc(JoursFeries(jour.Year()), func(f JourFerie) bool { return f.Date == date })
}
