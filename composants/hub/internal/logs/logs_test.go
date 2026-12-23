package logs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func ligne(t *testing.T, quand time.Time, niveau slog.Level, rubrique, message string, args ...any) string {
	t.Helper()
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	r := slog.NewRecord(quand, niveau, message, 0)
	r.Add(args...)
	if err := Pour(Nouveau(&b, paris), rubrique).Handler().Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// E01-REQ-79, 80 : heure de Paris, été comme hiver, colonnes alignées.
func TestLigne(t *testing.T) {
	hiver := time.Date(2026, 12, 23, 13, 7, 44, 324e6, time.UTC)
	ete := time.Date(2026, 7, 14, 13, 0, 0, 0, time.UTC)
	for _, c := range []struct{ eu, attendu string }{
		{ligne(t, hiver, slog.LevelInfo, Tydom, "connecté à la box Tydom : 4 volets"),
			"2026-12-23 14:07:44.324 INFO  Tydom           connecté à la box Tydom : 4 volets\n"},
		{ligne(t, ete, slog.LevelWarn, Presence, "x"), "2026-07-14 15:00:00.000 WARN  Présence        x\n"},
		{ligne(t, hiver, slog.LevelError, Hub, "écriture impossible", "erreur", errors.New("disque plein"), "action", "commande"),
			"2026-12-23 14:07:44.324 ERROR Hub             écriture impossible (action=commande) : disque plein\n"},
	} {
		if c.eu != c.attendu {
			t.Errorf("\n eu      %q\n attendu %q", c.eu, c.attendu)
		}
	}
}

// E01-REQ-84 : un texte étranger tient sur une ligne, sans code de contrôle.
func TestTexteEtranger(t *testing.T) {
	l := ligne(t, time.Now(), slog.LevelInfo, Zigbee, "nom a\nb \x1b[31mrouge\u202e", "erreur", errors.New("c\r\nd"))
	if strings.Count(l, "\n") != 1 || strings.ContainsAny(l, "\x1b\r\u202e") || !strings.Contains(l, `a\nb \x1b[31mrouge\u202e : c\r\nd`) {
		t.Fatalf("%q", l)
	}
}

func TestNiveauDebugMuet(t *testing.T) {
	var b bytes.Buffer
	Nouveau(&b, time.UTC).Debug("x")
	if b.Len() != 0 {
		t.Fatalf("%q", b.String())
	}
}
