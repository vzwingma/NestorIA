package phases

// Ces tests rejouent le planificateur et les scripts Scene_1_PreparationChauffage,
// Scene_1_Reveil, Scene_2a/2b/2c (Journée), Scene_3_Soiree, Scene_4_Nuit,
// Device_Label_Scene_Phase.lua et Device_Mode_Domicile.lua.

import (
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

var (
	muet  = slog.New(slog.NewTextHandler(io.Discard, nil))
	paris = Position{48.9, 2.3}
)

// calendrierMaison : les valeurs de config/phases.yaml, contrôlées par
// config.TestPhasesDuDepot.
func calendrierMaison(t *testing.T) modele.Calendrier {
	t.Helper()
	lieu, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	h := func(h, m int) modele.Heure { return modele.Heure(h*60 + m) }
	return modele.Calendrier{
		Fuseau:     lieu,
		PetitMatin: modele.Horaire{Ouvre: h(7, 0), Repos: h(8, 0)},
		Reveil:     modele.Horaire{Ouvre: h(7, 45), Repos: h(10, 0)},
		Journee:    modele.Horaire{Ouvre: h(8, 5), Repos: h(10, 20)},
		Nuit:       modele.Horaire{Ouvre: h(23, 0), Repos: h(23, 59)},

		JourneeVacances: h(10, 0), JourneeEte: h(10, 0),
		CoucherEte: 45 * time.Minute,
	}
}

// maison : un moteur sur la configuration de la maison, à l'heure simulée.
type maison struct {
	*Moteur
	t          *testing.T
	heure      time.Time
	synchro    bool
	lieu       *time.Location
	chemin     string
	calendrier modele.Calendrier
}

func nouvelleMaison(t *testing.T, position Position) *maison {
	t.Helper()
	cal := calendrierMaison(t)
	h := &maison{t: t, synchro: true, calendrier: cal, lieu: cal.Fuseau, chemin: filepath.Join(t.TempDir(), "etats.json")}
	h.demarrer(position)
	return h
}

// demarrer (re)lance le moteur sur les mêmes états conservés.
func (h *maison) demarrer(position Position) {
	h.Moteur = Nouveau(Options{
		Calendrier: h.calendrier, Position: position, Depot: etats.Ouvrir(h.chemin, muet), Log: muet,
		Maintenant:   func() time.Time { return h.heure },
		Synchronisee: func() (bool, error) { return h.synchro, nil },
	})
}

// a place l'heure locale « AAAA-MM-JJ HH:MM ».
func (h *maison) a(s string) *maison {
	h.t.Helper()
	t, err := time.ParseInLocation("2006-01-02 15:04", s, h.lieu)
	if err != nil {
		h.t.Fatal(err)
	}
	h.heure = t
	return h
}

func (h *maison) statut(cle string) modele.Statut {
	h.t.Helper()
	for _, s := range h.Statuts() {
		if s.Cle == cle {
			return s
		}
	}
	h.t.Fatalf("statut %s absent", cle)
	return modele.Statut{}
}

func (h *maison) local(t time.Time) string { return t.In(h.lieu).Format("2006-01-02 15:04") }

func (h *maison) attendre(phase, depuis string) {
	h.t.Helper()
	s := h.statut(ClePhase)
	obtenu := ""
	if s.Depuis != nil {
		obtenu = h.local(*s.Depuis)
	}
	if s.Valeur != phase || (depuis != "" && obtenu != depuis) {
		h.t.Fatalf("à %s : %s depuis %s, attendu %s depuis %s", h.local(h.heure), s.Valeur, obtenu, phase, depuis)
	}
}

func (h *maison) choisir(cle, valeur string) {
	h.t.Helper()
	if _, err := h.Choisir(cle, valeur); err != nil {
		h.t.Fatal(err)
	}
}

// journee rejoue la journée minute par minute et renvoie les changements.
func (h *maison) journee(date string) (changements []string) {
	h.t.Helper()
	h.a(date + " 00:00")
	fin := h.heure.AddDate(0, 0, 1)
	derniere := h.statut(ClePhase).Valeur
	for ; h.heure.Before(fin); h.heure = h.heure.Add(time.Minute) {
		if v := h.statut(ClePhase).Valeur; v != derniere {
			derniere = v
			changements = append(changements, v+" "+h.heure.In(h.lieu).Format("15:04"))
		}
	}
	return changements
}

// E03-REQ-01, 02 : un mardi ordinaire, minute par minute (Scene_*.lua).
func TestMardiOrdinaireSceneLua(t *testing.T) {
	h := nouvelleMaison(t, paris)
	got := h.journee("2027-03-16")
	soiree := h.statut(ClePhase) // 23 h 59 : Nuit
	if soiree.Valeur != modele.PhaseNuit || len(got) != 5 {
		t.Fatal(got, soiree.Valeur)
	}
	got[3] = got[3][:len("soiree")] // heure vérifiée par TestDecalageSoiree
	attendu := []string{"petit_matin 07:00", "reveil 07:45", "journee 08:05", "soiree", "nuit 23:00"}
	if !slices.Equal(got, attendu) {
		t.Fatalf("%v, attendu %v", got, attendu)
	}
}

// E03-REQ-03, 04 : Ascension, samedi et dimanche suivent les horaires de repos ;
// la Nuit commence à 23 h le vendredi.
func TestJoursDeReposJoursFeriesAPILua(t *testing.T) {
	h := nouvelleMaison(t, paris)
	for _, date := range []string{"2027-05-06", "2027-05-15", "2027-05-16"} {
		got := h.journee(date)
		for _, v := range []string{"petit_matin 08:00", "reveil 10:00", "journee 10:20", "nuit 23:59"} {
			if !slices.Contains(got, v) {
				t.Errorf("%s : %v, %s attendu", date, got, v)
			}
		}
	}
	if got := h.journee("2027-05-14"); !slices.Contains(got, "nuit 23:00") || !slices.Contains(got, "petit_matin 07:00") {
		t.Errorf("vendredi : %v", got)
	}
}

// E03-REQ-05 : le décalage suit la durée du jour : 0, 22 puis 45 minutes.
func TestDecalageSoiree(t *testing.T) {
	h := nouvelleMaison(t, paris)
	for date, attendu := range map[string]time.Duration{"2026-12-21": 0, "2027-03-20": 22 * time.Minute, "2027-06-21": 45 * time.Minute} {
		h.a(date + " 12:00")
		s := h.statut(ClePhase)
		if s.Prochaine.Valeur != modele.PhaseSoiree {
			t.Fatal(date, s.Prochaine.Valeur)
		}
		a, m, j := h.heure.Date()
		decalage := s.Prochaine.PrevueLe.Sub(coucher(paris, a, m, j))
		if (decalage - attendu).Abs() > 2*time.Minute {
			t.Errorf("%s : décalage %v, attendu %v", date, decalage, attendu)
		}
	}
}

// E03-REQ-05 : à la pointe de la Bretagne fin juin, la Soirée est avancée à
// 15 minutes avant la Nuit et n'est pas sautée.
func TestSoireeAvantLaNuit(t *testing.T) {
	h := nouvelleMaison(t, Position{48.4, -4.8})
	got := h.journee("2027-06-21")
	if !slices.Contains(got, "soiree 22:45") || !slices.Contains(got, "nuit 23:00") {
		t.Fatal(got)
	}
}

// E03-REQ-06, 07 : activer l'Été à 9 h ne rejoue pas le Réveil (Scene_2b).
func TestEtePasDeRetourEnArriereScene2bLua(t *testing.T) {
	for _, reglage := range [][2]string{{CleEte, Actif}, {CleMode, Vacances}} {
		h := nouvelleMaison(t, paris)
		h.a("2027-03-16 09:00").attendre("journee", "2027-03-16 08:05")
		h.choisir(reglage[0], reglage[1])
		h.attendre("journee", "2027-03-16 08:05")
		if p := h.statut(ClePhase).Prochaine; p.Valeur != modele.PhaseSoiree {
			t.Fatal(p)
		}
		h.a("2027-03-16 10:00").attendre("journee", "2027-03-16 08:05")
	}
}

// E03-REQ-06 : désactiver l'Été à 9 h commence la Journée aussitôt ; écart voulu
// avec Scene_2a, qui la sautait (E03 AD-2).
func TestJourneeAussitotScene2aLua(t *testing.T) {
	for _, reglage := range [][3]string{{CleEte, Actif, Inactif}, {CleMode, Vacances, Normal}} {
		h := nouvelleMaison(t, paris)
		h.a("2027-03-16 07:00")
		h.choisir(reglage[0], reglage[1])
		h.a("2027-03-16 09:00").attendre("reveil", "2027-03-16 07:45")
		if p := h.statut(ClePhase).Prochaine; p.Valeur != modele.PhaseJournee || h.local(p.PrevueLe) != "2027-03-16 10:00" {
			t.Fatal(p)
		}
		h.choisir(reglage[0], reglage[2])
		h.attendre("journee", "2027-03-16 09:00")
	}
}

// Changer le mode ne change jamais l'Été, et inversement (AD-6) ; redemander la
// valeur en cours ne change pas « depuis » (Device_Mode_Domicile.lua).
func TestModeEtEteDeviceModeDomicileLua(t *testing.T) {
	h := nouvelleMaison(t, paris)
	h.a("2027-03-16 09:00")
	if m, e := h.statut(CleMode), h.statut(CleEte); m.Valeur != Normal || e.Valeur != Inactif || m.Depuis != nil || e.Depuis != nil {
		t.Fatalf("premier démarrage : %+v %+v", m, e)
	}
	h.choisir(CleMode, Vacances)
	h.choisir(CleEte, Actif)
	h.a("2027-03-16 11:00").choisir(CleMode, Vacances)
	if m, e := h.statut(CleMode), h.statut(CleEte); m.Valeur != Vacances || e.Valeur != Actif || h.local(*m.Depuis) != "2027-03-16 09:00" {
		t.Fatalf("%+v %+v", m, e)
	}
	for _, c := range [][2]string{{CleMode, "ete"}, {CleEte, "oui"}, {CleEte, ""}, {ClePhase, "nuit"}} {
		if _, err := h.Choisir(c[0], c[1]); err != ErrValeur {
			t.Errorf("%v : %v", c, err)
		}
	}
}

// E03-REQ-09, 18 : au redémarrage, phase, mode et Été sont retrouvés.
func TestRedemarrage(t *testing.T) {
	h := nouvelleMaison(t, paris)
	h.a("2027-03-16 09:00").attendre("journee", "")
	h.choisir(CleEte, Actif)
	h.choisir(CleMode, Vacances)
	h.demarrer(paris)
	h.a("2027-03-16 09:30").attendre("journee", "2027-03-16 08:05")
	if h.statut(CleMode).Valeur != Vacances || h.statut(CleEte).Valeur != Actif {
		t.Fatal(h.Statuts())
	}
	// La phase conservée ne vaut que pour son cycle.
	h.demarrer(paris)
	h.a("2027-03-17 09:00").attendre("reveil", "2027-03-17 07:45")
	// Ni si elle date d'un cycle à venir (horloge recalée en arrière).
	h.a("2027-03-10 07:30").attendre("petit_matin", "2027-03-10 07:00")
}

// E03-REQ-10 : « inconnue » tant que l'horloge n'a jamais été synchronisée.
func TestHorlogeNonSynchronisee(t *testing.T) {
	h := nouvelleMaison(t, paris)
	h.synchro = false
	s := h.a("2027-03-16 09:00").statut(ClePhase)
	if s.Valeur != Inconnue || s.Prochaine != nil || s.Depuis != nil {
		t.Fatalf("%+v", s)
	}
	h.choisir(CleEte, Actif) // un réglage reste possible
	h.synchro = true
	h.attendre("reveil", "2027-03-16 07:45")
	h.synchro = false // une désynchronisation plus tardive ne l'efface pas
	h.a("2027-03-16 10:00").attendre("journee", "2027-03-16 10:00")
}

// E03-REQ-11 : les deux jours de changement d'heure (dimanches), chaque horaire
// local s'applique, une seule fois.
func TestChangementDHeure(t *testing.T) {
	h := nouvelleMaison(t, paris)
	for _, date := range []string{"2027-03-28", "2027-10-31"} {
		h.a(date + " 00:00")
		h.demarrer(paris)
		got := h.journee(date)
		if len(got) != 5 {
			t.Fatal(date, got)
		}
		got[3] = got[3][:len("soiree")]
		attendu := []string{"petit_matin 08:00", "reveil 10:00", "journee 10:20", "soiree", "nuit 23:59"}
		if !slices.Equal(got, attendu) {
			t.Errorf("%s : %v", date, got)
		}
	}
}

// Une année entière, toutes les cinq minutes : chaque cycle passe par les cinq
// phases, dans l'ordre, sans retour, et la phase annoncée est la suivante.
func TestAnneeEntiere(t *testing.T) {
	h := nouvelleMaison(t, paris)
	h.a("2027-01-01 12:00")
	precedent := h.statut(ClePhase)
	changements := 0
	for fin := h.heure.AddDate(1, 0, 0); h.heure.Before(fin); {
		h.heure = h.heure.Add(5 * time.Minute)
		s := h.statut(ClePhase)
		if s.Valeur != precedent.Valeur {
			i := slices.Index(modele.Phases, precedent.Valeur)
			if s.Valeur != modele.Phases[(i+1)%5] || s.Valeur != precedent.Prochaine.Valeur || !s.Depuis.Equal(precedent.Prochaine.PrevueLe) {
				t.Fatalf("à %s : %s après %s (annoncée : %+v)", h.local(h.heure), s.Valeur, precedent.Valeur, precedent.Prochaine)
			}
			changements++
		}
		precedent = s
	}
	if changements != 365*5 {
		t.Fatalf("%d changements", changements)
	}
}
