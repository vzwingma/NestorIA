package phases

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// E03-REQ-05 : chaque jour de 2027, dans trois villes, le coucher est à
// 2 minutes près d'une référence indépendante.
func TestCoucherDuSoleil(t *testing.T) {
	f, err := os.Open("testdata/couchers-2027.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	jours, pire := 0, time.Duration(0)
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if strings.HasPrefix(sc.Text(), "#") {
			continue
		}
		c := strings.Split(sc.Text(), ",")
		lat, _ := strconv.ParseFloat(c[1], 64)
		lon, _ := strconv.ParseFloat(c[2], 64)
		attendu, err := time.Parse("2006-01-02 15:04", c[3]+" "+c[4])
		if err != nil {
			t.Fatal(err)
		}
		a, m, j := attendu.Date()
		ecart := coucher(Position{lat, lon}, a, m, j).Sub(attendu).Abs()
		pire = max(pire, ecart)
		if ecart > 2*time.Minute {
			t.Errorf("%s %s : écart %v", c[0], c[3], ecart)
		}
		jours++
	}
	if jours != 3*365 {
		t.Fatalf("%d jours lus", jours)
	}
	t.Logf("pire écart : %v", pire)
}

// E03-REQ-12 : position en métropole, arrondie au dixième de degré.
func TestLirePosition(t *testing.T) {
	for s, attendu := range map[string]Position{
		"2.35,48.86": {48.9, 2.4}, " -5.5 , 41 ": {41, -5.5}, "9.8,51.5": {51.5, 9.8}, "-4.52,48.44": {48.4, -4.5},
	} {
		if p, err := LirePosition(s); err != nil || p != attendu {
			t.Errorf("%q : %v %v", s, p, err)
		}
	}
	for _, s := range []string{"", "47.7", "2.3;47.7", "a,b", "2,", "2,NaN", "NaN,47", "2,Inf", "2,40.9", "2,51.6", "-5.6,47", "9.9,47", "2,47,3", "48.9,2.3"} {
		if p, err := LirePosition(s); err == nil {
			t.Errorf("%q accepté : %v", s, p)
		}
	}
}
