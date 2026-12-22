package phases

import (
	"slices"
	"strconv"
	"testing"
)

// E03-REQ-04, 47 : les onze fériés des années 2026 à 2030 (calendrier
// officiel) ; reprend JoursFeries_API.lua sans son API internet.
func TestJoursFeriesJoursFeriesAPILua(t *testing.T) {
	for annee, mobiles := range map[int][3]string{ // lundi de Pâques, Ascension, lundi de Pentecôte
		2026: {"04-06", "05-14", "05-25"},
		2027: {"03-29", "05-06", "05-17"},
		2028: {"04-17", "05-25", "06-05"},
		2029: {"04-02", "05-10", "05-21"},
		2030: {"04-22", "05-30", "06-10"},
	} {
		attendu := []string{"01-01", "05-01", "05-08", "07-14", "08-15", "11-01", "11-11", "12-25", mobiles[0], mobiles[1], mobiles[2]}
		slices.Sort(attendu)
		var dates []string
		for _, f := range JoursFeries(annee) {
			if f.Nom == "" || f.Date[:4] != strconv.Itoa(annee) {
				t.Errorf("%d : %+v", annee, f)
			}
			dates = append(dates, f.Date[5:])
		}
		if !slices.Equal(dates, attendu) {
			t.Errorf("%d : %v, attendu %v", annee, dates, attendu)
		}
	}
}
