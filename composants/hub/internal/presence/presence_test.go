package presence

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var muet = slog.New(slog.NewTextHandler(io.Discard, nil))

const tel = "aa:bb:cc:00:00:01"

// connus : des empreintes fixes ; l'adresse en minuscules en tient lieu.
func connus(complet bool, empreintes ...string) func() Comptes {
	return func() Comptes { return Comptes{Empreintes: empreintes, Complet: complet} }
}

type banc struct {
	t *testing.T
	m *Moniteur
	r *alertes.Registre
	h time.Time
}

func nouveau(t *testing.T, chemin string) *banc {
	r := alertes.Nouveau(nil)
	m := Nouveau(Options{Telephones: connus(true, tel), Empreinte: strings.ToLower, Alertes: r, Depot: etats.Ouvrir(chemin, muet), Log: muet,
		Mesures: []modele.MesureDeclaree{{Cle: modele.MesurePlayer, Nom: "Player", NomFreebox: "Player"}}})
	return &banc{t, m, r, time.Now()}
}

func (b *banc) releve(connecte bool, connexion string, player bool) {
	r := freebox.Releve{Connexion: connexion, Appareils: map[string]bool{"Player": player}}
	if connecte {
		r.Stations = []freebox.Station{{MAC: "AA:BB:CC:00:00:01"}}
	}
	b.h = b.h.Add(Periode)
	b.m.Appliquer(r, nil, b.h)
}

func (b *banc) echec(err error) {
	b.h = b.h.Add(Periode)
	b.m.Appliquer(freebox.Releve{}, err, b.h)
}

func (b *banc) presence(attendu string) {
	b.t.Helper()
	if v := b.m.Statuts()[0].Valeur; v != attendu {
		b.t.Fatalf("présence %s, attendu %s", v, attendu)
	}
}

func (b *banc) ouvertes(attendu ...string) {
	b.t.Helper()
	o := b.r.Lister(alertes.Ouverte, 10)
	if len(o) != len(attendu) {
		b.t.Fatalf("alertes %v, attendu %v", o, attendu)
	}
	for i, a := range o {
		if a.Type != attendu[i] {
			b.t.Fatalf("alerte %s, attendu %s", a.Type, attendu[i])
		}
	}
}

// E01-REQ-17 et E01-REQ-18.
func TestPresence(t *testing.T) {
	b := nouveau(t, "")
	b.presence(Inconnue)
	b.releve(true, "up", true)
	b.presence(Presents)
	b.releve(false, "up", true)
	b.presence(Presents)
	b.echec(errors.New("panne"))
	b.releve(false, "up", true)
	b.presence(Presents) // le relevé raté remet le compte à zéro
	b.releve(false, "up", true)
	b.presence(Absents)
	b.releve(true, "up", true)
	b.presence(Presents)
}

// E01-REQ-19, E01-REQ-21, E01-REQ-22 et E01-REQ-24.
func TestAlertes(t *testing.T) {
	b := nouveau(t, "")
	b.releve(true, "up", true)
	b.releve(true, "down", true)
	b.ouvertes()
	b.releve(true, "going_up", true)
	b.releve(true, "down", true)
	b.ouvertes(alertes.InternetCoupe)
	b.releve(true, "up", true)
	b.ouvertes()
	panne := errors.New("panne")
	b.echec(panne)
	b.echec(panne)
	b.ouvertes()
	b.echec(panne)
	b.ouvertes(alertes.FreeboxMuette)
	b.presence(Presents)
	b.echec(freebox.ErrNonAutorisee)
	b.ouvertes(alertes.FreeboxNonAutorisee)
	b.releve(true, "up", true)
	b.ouvertes()
}

// E01-REQ-20 : Player éteint, sans alerte.
func TestPlayer(t *testing.T) {
	b := nouveau(t, "")
	if m := b.m.Mesures()[1]; m.Etat != "" || m.MisAJour != nil {
		t.Fatalf("jamais lu : %+v", m)
	}
	b.releve(true, "up", false)
	if m := b.m.Mesures()[1]; m.Etat != Injoignable {
		t.Fatalf("%+v", m)
	}
	b.ouvertes()
}

// E01-REQ-20 : une absence de moins de 15 min ne change ni l'état, ni les logs.
func TestPlayerDelai(t *testing.T) {
	var sortie strings.Builder
	b := nouveau(t, "")
	b.m.o.Log = slog.New(slog.NewTextHandler(&sortie, nil))
	releve := func(apres time.Duration, actif bool, attendu string) {
		t.Helper()
		b.h = b.h.Add(apres)
		b.m.Appliquer(freebox.Releve{Connexion: "up", Appareils: map[string]bool{"Player": actif}}, nil, b.h)
		if m := b.m.Mesures()[1]; m.Etat != attendu || !m.MisAJour.Equal(b.h) {
			t.Fatalf("%+v, attendu %s", m, attendu)
		}
	}
	releve(0, true, Normale)
	releve(Periode, false, Normale)
	releve(14*time.Minute, false, Normale)
	releve(Periode, true, Normale) // le retour remet le délai à zéro
	releve(Periode, false, Normale)
	releve(15*time.Minute-time.Second, false, Normale)
	if n := strings.Count(sortie.String(), `msg="Player : `); n != 1 {
		t.Fatalf("%d lignes avant le délai, attendu 1 :\n%s", n, sortie.String())
	}
	releve(time.Second, false, Injoignable)
	releve(Periode, false, Injoignable)
	releve(Periode, true, Normale) // le retour est immédiat
	if n := strings.Count(sortie.String(), `msg="Player : `); n != 3 {
		t.Fatalf("%d lignes, attendu 3 :\n%s", n, sortie.String())
	}
	b.ouvertes()
}

// E01-REQ-23 : la présence survit au redémarrage.
func TestRedemarrage(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "etats.json")
	b := nouveau(t, chemin)
	b.releve(false, "up", true)
	b.releve(false, "up", true)
	b.presence(Absents)
	nouveau(t, chemin).presence(Absents)
}

type source struct{ version string }

func (s source) Lire(context.Context) (freebox.Releve, error) {
	return freebox.Releve{Connexion: "up"}, nil
}
func (s source) Version(context.Context) (string, error) { return s.version, nil }

// AD-31 : une version plus ancienne ouvre freebox_muette.
func TestVersionAncienne(t *testing.T) {
	r := alertes.Nouveau(nil)
	m := Nouveau(Options{Source: source{"15.0"}, Alertes: r, Depot: etats.Ouvrir("", muet), Log: muet})
	m.Relever(context.Background())
	if o := r.Lister(alertes.Ouverte, 10); len(o) != 1 || o[0].Type != alertes.FreeboxMuette {
		t.Fatal(o)
	}
	if v := m.Mesures()[0].VersionAPI; v != "15.0" {
		t.Fatal(v)
	}
}

// Le log de présence donne le nombre et le nom des téléphones connectés,
// jamais leur adresse (AD-25).
func TestLogPresence(t *testing.T) {
	var sortie strings.Builder
	m := Nouveau(Options{Telephones: connus(true, tel), Empreinte: strings.ToLower, Alertes: alertes.Nouveau(nil), Depot: etats.Ouvrir("", muet),
		Log: slog.New(slog.NewTextHandler(&sortie, nil))})
	r := freebox.Releve{Connexion: "up", Stations: []freebox.Station{{MAC: strings.ToUpper(tel), Nom: "Pixel de Caro"}}}
	m.Appliquer(r, nil, time.Now())
	m.Appliquer(r, nil, time.Now())
	log := sortie.String()
	if strings.Count(log, `msg="présents`) != 1 || !strings.Contains(log, "présents : Pixel de Caro (1 sur 1)") {
		t.Fatal(log)
	}
	m.Appliquer(freebox.Releve{Connexion: "up"}, nil, time.Now())
	if log = sortie.String(); !strings.Contains(log, "(0 sur 1)") || strings.Contains(strings.ToLower(log), tel) {
		t.Fatal(log)
	}
}

// E01-REQ-53, 56 : NAS éteint puis rallumé ; sans Freebox, rien ne change.
func TestNas(t *testing.T) {
	r := alertes.Nouveau(nil)
	o := Options{Alertes: r, Depot: etats.Ouvrir("", muet), Log: muet,
		Mesures: []modele.MesureDeclaree{{Cle: modele.MesureNas, Nom: "NAS", NomFreebox: "NAS"}}}
	b := &banc{t, Nouveau(o), r, time.Now()}
	releve := func(apres time.Duration, actif bool) {
		b.h = b.h.Add(apres)
		b.m.Appliquer(freebox.Releve{Connexion: "up", Appareils: map[string]bool{"NAS": actif}}, nil, b.h)
	}
	releve(0, false)
	releve(5*time.Minute-time.Second, false)
	b.ouvertes()
	releve(time.Second, false)
	b.ouvertes(alertes.NasInjoignable)
	if m := b.m.Mesures()[1]; m.Cle != "nas" || m.Etat != Injoignable {
		t.Fatalf("%+v", m)
	}
	releve(Periode, true)
	b.ouvertes()

	// Freebox muette : le NAS garde son état, sans alerte.
	releve(Periode, false)
	b.h = b.h.Add(10 * time.Minute)
	b.m.Appliquer(freebox.Releve{}, errors.New("muette"), b.h)
	b.ouvertes(alertes.FreeboxMuette)

	// NAS retiré de la configuration : son alerte est résolue au démarrage.
	r.Ouvrir(alertes.NasInjoignable, cibleNas, "NAS")
	o.Mesures = nil
	Nouveau(o)
	b.ouvertes(alertes.FreeboxMuette)
}

// E07-REQ-11, INV-10 : un invité présent empêche le passage en Absents ; à la
// fin de son accès, la présence est réévaluée.
func TestInvitePresent(t *testing.T) {
	b := nouveau(t, "")
	invite := true
	b.m.o.Invite = func() bool { return invite }
	for range 3 {
		b.releve(false, "up", true)
		b.presence(Presents)
	}
	invite = false
	b.releve(false, "up", true)
	b.presence(Presents)
	b.releve(false, "up", true)
	b.presence(Absents)
}

// E05-REQ-82 : tant qu'un adulte n'a pas de téléphone reconnu, la maison n'est
// jamais « absents » ; un téléphone en Wi-Fi ou un invité suffit à « présents ».
func TestAdulteSansTelephone(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "etats.json")
	b := nouveau(t, chemin)
	b.releve(false, "up", true)
	b.releve(false, "up", true)
	b.presence(Absents)

	// « absents » repris du disque sans certitude : « inconnue ».
	b = nouveau(t, chemin)
	b.m.o.Telephones = connus(false, tel)
	b.releve(false, "up", true)
	b.presence(Inconnue)

	b.releve(true, "up", true)
	b.presence(Presents)
	b.releve(false, "up", true)
	b.presence(Presents) // deux relevés, comme avant
	for range 3 {
		b.releve(false, "up", true)
		b.presence(Inconnue)
	}
	// Le dernier adulte reconnu : le délai de départ repart.
	b.m.o.Telephones = connus(true, tel)
	b.releve(false, "up", true)
	b.presence(Inconnue)
	b.releve(false, "up", true)
	b.presence(Absents)
}

// E05-REQ-82 : sans aucun téléphone reconnu, « inconnue », sauf invité.
func TestAucunTelephone(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "etats.json")
	b := nouveau(t, chemin)
	b.releve(true, "up", true)
	b.presence(Presents)

	m := Nouveau(Options{Alertes: b.r, Depot: etats.Ouvrir(chemin, muet), Log: muet})
	b = &banc{t, m, b.r, time.Now()}
	b.presence(Inconnue)
	b.releve(false, "up", true)
	b.releve(false, "up", true)
	b.presence(Inconnue)
	invite := true
	b.m.o.Invite = func() bool { return invite }
	b.releve(false, "up", true)
	b.presence(Presents)
	invite = false
	b.releve(false, "up", true)
	b.releve(false, "up", true)
	b.presence(Inconnue)
}
