package machine

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var seuils = modele.SeuilsRaspberryPi{MemoirePct: 90, ProcesseurPct: 90, TemperatureC: 75, DisquePct: 85}

func releveur(racine string, disque int, registre *alertes.Registre) *Releveur {
	return Nouveau(Options{Racine: racine, Seuils: seuils, Alertes: registre,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Disque: func(string) (int, error) { return disque, nil }})
}

func ecrire(t *testing.T, racine, chemin, contenu string) {
	t.Helper()
	p := filepath.Join(racine, chemin)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenu), 0o600); err != nil {
		t.Fatal(err)
	}
}

func ouvertes(r *alertes.Registre) map[string]bool {
	out := map[string]bool{}
	for _, a := range r.Lister(alertes.Ouverte, 20) {
		out[a.Type] = true
	}
	return out
}

// E01-REQ-29 : les quatre mesures sont lues dans les fichiers d'exemple ; le
// processeur est la moyenne entre deux relevés.
func TestMesures(t *testing.T) {
	racine := t.TempDir()
	for _, f := range []string{"proc/meminfo", "proc/stat", "sys/class/thermal/thermal_zone0/temp"} {
		b, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		ecrire(t, racine, f, string(b))
	}
	r := releveur(racine, 42, alertes.Nouveau(nil))
	t0 := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	r.Relever(t0)
	if p := r.Mesures()[0].Pi; p.ProcesseurPct != nil {
		t.Fatalf("processeur sans point de comparaison : %d", *p.ProcesseurPct)
	}
	ecrire(t, racine, "proc/stat", "cpu  1300 0 600 8500 600 0 0 0 0 0\n")
	r.Relever(t0.Add(time.Minute))
	m := r.Mesures()[0]
	p := m.Pi
	if m.Cle != "raspberry_pi" || m.Etat != "normale" || !m.Depuis.Equal(t0) {
		t.Fatalf("mesure %+v", m)
	}
	if *p.MemoirePct != 50 || *p.MemoireDisponibleMo != 461 || *p.MemoireDisponibleMin != 461 ||
		*p.ProcesseurPct != 40 || *p.TemperatureC != 48.3 || *p.DisquePct != 42 {
		t.Fatalf("relevé %d %d %d %d %v %d", *p.MemoirePct, *p.MemoireDisponibleMo, *p.MemoireDisponibleMin,
			*p.ProcesseurPct, *p.TemperatureC, *p.DisquePct)
	}
}

// E01-REQ-30 : 5 relevés au seuil ouvrent l'alerte, 5 relevés à 5 points
// dessous la résolvent ; une mesure illisible n'en change aucune.
func TestSeuils(t *testing.T) {
	racine := t.TempDir()
	temperature := func(c int) {
		ecrire(t, racine, "sys/class/thermal/thermal_zone0/temp", strconv.Itoa(c*1000))
	}
	registre := alertes.Nouveau(nil)
	r := releveur(racine, 85, registre)
	n := func(fois int) {
		for range fois {
			r.Relever(time.Now())
		}
	}
	temperature(75)
	n(4)
	if len(ouvertes(registre)) != 0 {
		t.Fatalf("alerte avant 5 relevés : %v", ouvertes(registre))
	}
	n(1)
	if o := ouvertes(registre); !o[alertes.PiTemperature] || !o[alertes.PiDisque] || len(o) != 2 {
		t.Fatalf("alertes %v", o)
	}
	if m := r.Mesures()[0]; m.Etat != "degradee" || m.Pi.MemoirePct != nil {
		t.Fatalf("mesure %+v", m)
	}

	// Entre le seuil et la marge : l'alerte reste.
	temperature(72)
	n(10)
	if !ouvertes(registre)[alertes.PiTemperature] {
		t.Fatal("alerte résolue trop tôt")
	}
	// Illisible : aucun changement.
	ecrire(t, racine, "sys/class/thermal/thermal_zone0/temp", "?")
	n(10)
	if !ouvertes(registre)[alertes.PiTemperature] {
		t.Fatal("alerte résolue sans mesure")
	}
	// Après un redémarrage, l'alerte ouverte reste comptée puis se résout.
	temperature(70)
	r = releveur(racine, 80, registre)
	n(4)
	if len(ouvertes(registre)) != 2 || r.Mesures()[0].Etat != "degradee" {
		t.Fatalf("après redémarrage : %v", ouvertes(registre))
	}
	n(1)
	if len(ouvertes(registre)) != 0 || r.Mesures()[0].Etat != "normale" {
		t.Fatalf("alertes %v", ouvertes(registre))
	}
}
