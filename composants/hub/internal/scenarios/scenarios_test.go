package scenarios_test

// Story 3.2 : les scénarios de config/ rejoués avec le vrai calcul des phases,
// une horloge injectée et de fausses passerelles. Parité avec les scripts
// Devices_Lampes.lua, Scene_3_Soiree.lua et Scene_4_Nuit.lua (E03-REQ-30).

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
)

const (
	tvG         = "01a29939-1fb5-70e7-9123-6dc433b1ca2f"
	tvD         = "01a29939-2004-7478-96f6-7f44d47eda0f"
	salon       = "01a29939-1f6a-75dd-a64a-0e4ad3174b00"
	cuisine     = "01a29939-2132-7bd4-9152-0b5e7a0411bf"
	soir        = "01a2a039-1c7b-7ba9-b385-e6f803a7f6f4"
	matin       = "01a2a039-1ce0-7ad1-88c0-e4802691daa5"
	uneHeure    = "01a2a039-1d2f-73fa-812e-1070de6531c2"
	troisHeures = "01a2a039-1d79-719f-90e9-a09497b4723f"
)

var paris, _ = time.LoadLocation("Europe/Paris")

var charger = sync.OnceValues(func() (*config.Config, error) {
	config.EnregistrerProtocole(config.Protocole{Nom: "deconz", CleAdresse: "uniqueid"})
	config.EnregistrerProtocole(config.Protocole{Nom: "tydom", CleAdresse: "endpoint", Types: []modele.Type{modele.Volet, modele.Thermostat}})
	return config.Charger("../../../../config")
})

// maison : fausses passerelles.
type maison struct {
	mu         sync.Mutex
	etats      map[string]modele.Instantane
	muets      map[string]bool // sans accusé
	commandees []string
	envois     []envoi
}

// envoi : une commande reçue par la fausse passerelle.
type envoi struct {
	id     string
	valeur any
}

func (f *maison) Etat(id string) modele.Instantane {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.etats[id]
}

func (f *maison) Commander(_ context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commandees = append(f.commandees, id)
	f.envois = append(f.envois, envoi{id, v})
	if f.etats[id].Disponibilite == modele.Injoignable {
		return nil, modele.ErrInjoignable
	}
	if f.muets[id] {
		return nil, modele.ErrSansAccuse
	}
	e := modele.Etat{}
	for k, x := range f.etats[id].Etat {
		e[k] = x
	}
	if c == modele.Niveau {
		e[modele.Niveau], e[modele.Marche] = v, v != 0
	} else {
		e[c] = v
	}
	f.etats[id] = modele.Instantane{Etat: e, Disponibilite: modele.Disponible}
	return e, nil
}

func (f *maison) poser(id string, marche bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.etats[id] = modele.Instantane{Etat: modele.Etat{modele.Marche: marche}, Disponibilite: modele.Disponible}
}

type banc struct {
	t        *testing.T
	cfg      *config.Config
	maison   *maison
	journal  *journal.Journal
	moteur   *scenarios.Moteur
	heure    time.Time
	presence string
	sure     bool
	cal      *phases.Moteur
	donnees  string
}

func nouveauBanc(t *testing.T, debut time.Time, presence string) *banc {
	t.Helper()
	cfg, err := charger()
	if err != nil {
		t.Fatal(err)
	}
	b := &banc{t: t, cfg: cfg, maison: &maison{etats: map[string]modele.Instantane{}, muets: map[string]bool{}},
		heure: debut, presence: presence, sure: true, donnees: filepath.Join(t.TempDir(), "etats.json")}
	for _, e := range cfg.Equipements {
		b.maison.poser(e.ID, false)
	}
	b.journal, _ = journal.Ouvrir("", 1000)
	b.demarrer()
	return b
}

// demarrer (ou redémarrer) le moteur sur les mêmes données.
func (b *banc) demarrer() {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	depot := etats.Ouvrir(b.donnees, log)
	horloge := func() time.Time { return b.heure }
	calendrier := phases.Nouveau(phases.Options{
		Calendrier: b.cfg.Calendrier, Position: phases.Position{Latitude: 48.9, Longitude: 2.4}, Depot: depot, Log: log, Maintenant: horloge,
		Synchronisee: func() (bool, error) { return b.sure, nil },
	})
	b.cal = calendrier
	b.moteur = scenarios.Nouveau(scenarios.Options{
		Scenarios: b.cfg.Scenarios, Equipements: b.cfg.Equipements, Groupes: b.cfg.Groupes,
		Commandes:  &commandes.Service{Pilote: b.maison, Journal: b.journal, Log: log},
		Calendrier: calendrier, Presence: func() string { return b.presence }, Reglages: calendrier.Reglages, Depot: depot, Log: log, Maintenant: horloge,
	})
	b.moteur.Examiner(context.Background())
}

// jusqua avance l'horloge minute par minute.
func (b *banc) jusqua(t time.Time) {
	for b.heure.Before(t) {
		b.heure = b.heure.Add(time.Minute)
		if b.heure.After(t) {
			b.heure = t
		}
		b.moteur.Examiner(context.Background())
	}
}

func (b *banc) devient(presence string) {
	b.presence = presence
	b.moteur.Examiner(context.Background())
}

func (b *banc) marche(id string) bool { return b.maison.Etat(id).Etat[modele.Marche] == true }

// commandees : les lumières commandées depuis le dernier appel.
func (b *banc) commandees() (out []string) {
	b.maison.mu.Lock()
	defer b.maison.mu.Unlock()
	for _, id := range b.maison.commandees {
		if slices.ContainsFunc(b.cfg.Equipements, func(e modele.Equipement) bool {
			return e.ID == id && modele.FamilleLumieres.Admet(e.Type)
		}) {
			out = append(out, id)
		}
	}
	b.maison.commandees = nil
	return out
}

// lignes « scenario » d'un scénario, la plus récente en premier.
func (b *banc) lignes(id string) (out []journal.Entree) {
	for _, e := range b.journal.DernieresDeType("scenario", 1000) {
		if e.ScenarioID == id {
			out = append(out, e)
		}
	}
	return out
}

// le : une heure de Paris ; le 22/12/2026 est un mardi.
func le(mois time.Month, jour, h, m int) time.Time {
	return time.Date(2026, mois, jour, h, m, 0, 0, paris)
}

func (b *banc) allumerTout() {
	for _, e := range b.cfg.Equipements {
		b.maison.poser(e.ID, true)
	}
}

func (b *banc) toutEteint() bool {
	for _, g := range b.cfg.Groupes {
		if g.Alias == "toutes-lumieres" {
			return !slices.ContainsFunc(g.EquipementIDs, b.marche)
		}
	}
	b.t.Fatal("groupe « toutes-lumieres » absent")
	return false
}

// Scene_3_Soiree.lua : lampes du salon à la Soirée, si quelqu'un est là.
func TestSceneSoireeLuaLampesDuSoir(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 12, 0), "presents")
	b.jusqua(le(12, 22, 18, 0))
	if !b.marche(tvD) || b.maison.Etat(tvG).Etat[modele.Niveau] != 20 || b.marche(cuisine) || b.marche(salon) {
		t.Fatalf("TV G %v, TV D %v", b.maison.Etat(tvG).Etat, b.maison.Etat(tvD).Etat)
	}
	if l := b.lignes(soir); len(l) != 1 || l[0].Resultat != "succes" || l[0].Valeur != 1 && l[0].Valeur != 2 || l[0].PrevueLe == nil {
		t.Fatalf("journal : %+v", l)
	}

	absent := nouveauBanc(t, le(12, 22, 12, 0), "absents")
	absent.jusqua(le(12, 22, 18, 0))
	if c := absent.commandees(); len(c) != 0 {
		t.Fatalf("commandes sans personne : %v", c)
	}
	if l := absent.lignes(soir); len(l) != 1 || l[0].Resultat != "refus" || l[0].Motif != "conditions_non_remplies" {
		t.Fatalf("journal : %+v", l)
	}
}

// Devices_Lampes.lua : extinction 30 min après le lever du soleil.
func TestDevicesLampesLuaExtinctionDuMatin(t *testing.T) {
	for _, c := range []struct{ debut, attendu time.Time }{
		{le(12, 21, 6, 0), le(12, 21, 9, 11)},
		{le(6, 21, 4, 0), le(6, 21, 6, 16)},
	} {
		b := nouveauBanc(t, c.debut, "presents")
		b.allumerTout()
		b.jusqua(c.attendu.Add(10 * time.Minute))
		l := b.lignes(matin)
		if len(l) != 1 || l[0].PrevueLe.Sub(c.attendu).Abs() > 2*time.Minute || !b.toutEteint() {
			t.Fatalf("%v : %+v", c.attendu, l)
		}
	}
}

// Scene_4_Nuit.lua : tout s'éteint au début de la Nuit, présents ou absents.
func TestSceneNuitLuaExtinctionDuSoir(t *testing.T) {
	for _, presence := range []string{"presents", "absents"} {
		for _, c := range []struct{ avant, nuit time.Time }{
			{le(12, 22, 22, 30), le(12, 22, 23, 0)},  // mardi
			{le(12, 26, 23, 30), le(12, 26, 23, 59)}, // samedi
		} {
			b := nouveauBanc(t, c.avant, presence)
			b.allumerTout()
			b.jusqua(c.nuit.Add(-time.Minute))
			if len(b.commandees()) != 0 {
				t.Fatalf("%s %v : commande avant la Nuit", presence, c.nuit)
			}
			b.jusqua(c.nuit)
			if !b.toutEteint() {
				t.Fatalf("%s %v : lumières allumées", presence, c.nuit)
			}
		}
	}
}

// Devices_Lampes.lua et Domoticz : extinction à 1 h, vérification à 3 h.
func TestDevicesLampesLuaUneHeureEtTroisHeures(t *testing.T) {
	b := nouveauBanc(t, le(12, 23, 0, 30), "presents")
	b.allumerTout()
	b.jusqua(le(12, 23, 1, 0))
	if !b.toutEteint() {
		t.Fatal("lumières allumées après 1 h")
	}
	b.jusqua(le(12, 23, 1, 30))
	b.maison.poser(cuisine, true)
	b.commandees()
	b.jusqua(le(12, 23, 3, 0))
	if c := b.commandees(); !slices.Equal(c, []string{cuisine}) || b.marche(cuisine) {
		t.Fatalf("à 3 h : %v", c)
	}

	// Tout éteint : aucune commande, valeur 0.
	eteint := nouveauBanc(t, le(12, 23, 2, 30), "presents")
	eteint.jusqua(le(12, 23, 3, 1))
	if l := eteint.lignes(troisHeures); len(l) != 1 || l[0].Valeur != 0 || l[0].Resultat != "succes" || len(eteint.commandees()) != 0 {
		t.Fatalf("journal : %+v", l)
	}

	// Lumière coupée au mur : pas un échec (E01 AD-21).
	mur := nouveauBanc(t, le(12, 23, 2, 30), "presents")
	for _, e := range mur.cfg.Equipements {
		if e.Murale {
			mur.maison.etats[e.ID] = modele.Instantane{Disponibilite: modele.Injoignable}
		}
	}
	mur.jusqua(le(12, 23, 3, 1))
	if l := mur.lignes(troisHeures); len(l) != 1 || l[0].Resultat != "succes" {
		t.Fatalf("coupée au mur : %+v", l)
	}
	if !slices.ContainsFunc(mur.journal.Dernieres(50), func(e journal.Entree) bool { return e.Motif == "coupee_au_mur" }) {
		t.Fatal("« coupée au mur » absent du journal")
	}
}

// Devices_Lampes.lua : départ et retours.
func TestDevicesLampesLuaDepartEtRetour(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 14, 0), "presents")
	b.allumerTout()
	b.devient("absents")
	if !b.toutEteint() {
		t.Fatal("départ sans extinction")
	}
	for _, c := range []struct {
		heure  time.Time
		allume bool
	}{
		{le(12, 22, 15, 0), false},
		{le(12, 22, 21, 0), true},
		{le(12, 23, 0, 45), true},
		{le(12, 23, 1, 30), false},
	} {
		b.jusqua(c.heure)
		b.devient("absents")
		b.devient("presents")
		if b.marche(tvG) != c.allume || b.marche(tvD) != c.allume {
			t.Fatalf("retour à %v : TV G %v, TV D %v", c.heure, b.marche(tvG), b.marche(tvD))
		}
		if c.heure.Equal(le(12, 23, 0, 45)) {
			b.jusqua(le(12, 23, 1, 0))
			if !b.toutEteint() {
				t.Fatal("1 h après un retour : lampes allumées")
			}
		}
	}
}

// E03-REQ-26 : une commande manuelle tient jusqu'au prochain scénario.
func TestCommandeManuelleConservee(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 16, 0), "presents")
	b.jusqua(le(12, 22, 21, 0))
	b.maison.poser(tvG, true)
	b.commandees()
	b.jusqua(le(12, 22, 22, 59))
	if c := b.commandees(); len(c) != 0 {
		t.Fatalf("commandes entre deux scénarios : %v", c)
	}
}

// E03-REQ-27 : sans heure sûre, seule la présence compte.
func TestHeureInconnue(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 22, 0), "presents")
	b.sure = false
	b.demarrer()
	b.allumerTout()
	b.jusqua(le(12, 23, 4, 0))
	if c := b.commandees(); len(c) != 0 {
		t.Fatalf("scénario horaire sans heure sûre : %v", c)
	}
	b.devient("absents")
	if !b.toutEteint() {
		t.Fatal("départ sans extinction")
	}
}

// E03-REQ-28 : un équipement muet n'arrête pas les autres.
func TestEquipementEnEchec(t *testing.T) {
	b := nouveauBanc(t, le(12, 23, 0, 59), "presents")
	b.allumerTout()
	b.maison.muets[cuisine] = true
	b.jusqua(le(12, 23, 1, 0))
	l := b.lignes(uneHeure)
	if len(l) != 1 || l[0].Resultat != "echec" || l[0].Motif != "membres_en_echec" || b.marche(tvG) || b.marche(salon) || !b.marche(cuisine) {
		t.Fatalf("journal : %+v", l)
	}
	if !slices.ContainsFunc(b.journal.Dernieres(50), func(e journal.Entree) bool {
		return e.EquipementID == cuisine && e.Motif == "sans_accuse" && e.ScenarioID == uneHeure
	}) {
		t.Fatal("membre en échec non nommé au journal")
	}
}

// E03-REQ-54 : une heure passée pendant l'arrêt n'est jamais rattrapée.
func TestDeclenchementManque(t *testing.T) {
	b := nouveauBanc(t, le(12, 23, 0, 30), "presents")
	b.jusqua(le(12, 23, 0, 55))
	b.allumerTout()
	b.heure = le(12, 23, 1, 5)
	b.demarrer()
	if c := b.commandees(); len(c) != 0 {
		t.Fatalf("rattrapage : %v", c)
	}
	if l := b.lignes(uneHeure); len(l) != 1 || l[0].Motif != "manque" || l[0].Resultat != "echec" {
		t.Fatalf("journal : %+v", l)
	}
	// Un second redémarrage ne la note pas deux fois.
	b.demarrer()
	if l := b.lignes(uneHeure); len(l) != 1 {
		t.Fatalf("notée deux fois : %+v", l)
	}
	b.jusqua(le(12, 23, 3, 0))
	if !b.toutEteint() {
		t.Fatal("la vérification de 3 h n'a pas éteint")
	}

	// En marche, plus de 5 min de retard (saut d'horloge) : manqué aussi.
	saut := nouveauBanc(t, le(12, 23, 0, 50), "presents")
	saut.allumerTout()
	saut.heure = le(12, 23, 1, 10)
	saut.moteur.Examiner(context.Background())
	if l := saut.lignes(uneHeure); len(l) != 1 || l[0].Motif != "manque" || len(saut.commandees()) != 0 {
		t.Fatalf("journal : %+v", l)
	}
}

// AD-14 : réactivé sans heure sûre, rien de l'inactivité n'est compté manqué.
func TestReactivationSansHeureSure(t *testing.T) {
	b := nouveauBanc(t, le(12, 23, 0, 30), "presents")
	if _, err := b.moteur.Choisir(uneHeure, "inactif"); err != nil {
		t.Fatal(err)
	}
	b.heure, b.sure = le(12, 23, 1, 30), false
	b.demarrer()
	if _, err := b.moteur.Choisir(uneHeure, "actif"); err != nil {
		t.Fatal(err)
	}
	b.sure = true
	b.demarrer()
	if l := b.lignes(uneHeure); len(l) != 0 {
		t.Fatalf("manqué pendant l'inactivité : %+v", l)
	}
}

// E03-REQ-09 : un redémarrage en Soirée ne commande rien.
func TestRedemarrageSansCommande(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 16, 0), "presents")
	b.jusqua(le(12, 22, 21, 0))
	b.commandees()
	b.demarrer()
	b.jusqua(le(12, 22, 21, 30))
	if c := b.commandees(); len(c) != 0 {
		t.Fatalf("commandes au redémarrage : %v", c)
	}
}

// E03-REQ-51, 52 : inactif, le choix survit au redémarrage ; réactiver ne
// rejoue rien.
func TestScenarioInactif(t *testing.T) {
	b := nouveauBanc(t, le(12, 23, 0, 30), "presents")
	if _, err := b.moteur.Choisir(uneHeure, "inactif"); err != nil {
		t.Fatal(err)
	}
	b.demarrer()
	b.allumerTout()
	b.jusqua(le(12, 23, 1, 30))
	if c := b.commandees(); len(c) != 0 || len(b.lignes(uneHeure)) != 0 {
		t.Fatalf("scénario inactif exécuté : %v", c)
	}
	v, err := b.moteur.Choisir(uneHeure, "actif")
	if err != nil || v.Etat != "actif" || v.Prochaine == nil || !v.Prochaine.PrevueLe.Equal(le(12, 24, 1, 0)) {
		t.Fatalf("réactivation : %v %+v", err, v.Prochaine)
	}
	b.demarrer()
	b.jusqua(le(12, 23, 2, 0))
	if len(b.commandees()) != 0 || len(b.lignes(uneHeure)) != 0 {
		t.Fatal("rejeu à la réactivation")
	}
	if _, err := b.moteur.Choisir("inconnu", "actif"); err != scenarios.ErrInconnu {
		t.Fatal(err)
	}
	if _, err := b.moteur.Choisir(uneHeure, "non"); err != scenarios.ErrValeur {
		t.Fatal(err)
	}
}

// vueDe : un scénario tel qu'il est publié.
func (b *banc) vueDe(id string) scenarios.Vue {
	for _, v := range b.moteur.Lister() {
		if v.ID == id {
			return v
		}
	}
	b.t.Fatalf("scénario %s absent", id)
	return scenarios.Vue{}
}

// E03 AD-51 : les ordres envoyés sont gardés avec l'issue ; AD-52 : ceux du
// prochain déclenchement suivent la présence du moment.
func TestOrdresEnvoyesEtPrevus(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 12, 0), "presents")
	p := b.vueDe(soir).Prochaine
	if p == nil || p.Actions == nil || len(*p.Actions) == 0 || p.Motif != "" {
		t.Fatalf("présents, ordres attendus : %+v", p)
	}
	b.presence = "absents"
	b.moteur.Examiner(context.Background())
	if p = b.vueDe(soir).Prochaine; p.Actions == nil || len(*p.Actions) != 0 || p.Motif != scenarios.ConditionsNonTenues {
		t.Fatalf("absents, aucun ordre attendu : %+v", p)
	}
	b.jusqua(le(12, 22, 20, 0))
	if d := b.vueDe(soir).Derniere; d == nil || d.Actions == nil || len(*d.Actions) != 0 {
		t.Fatalf("non lancé : liste vide attendue : %+v", d)
	}
	b.devient("presents")
	d := b.vueDe(soir).Derniere
	if d.Actions == nil || len(*d.Actions) == 0 || len((*d.Actions)[0].Echecs) != 0 {
		t.Fatalf("lancé au retour : %+v", d)
	}
}

// E03-REQ-87 : l'équipement qui n'a pas suivi est nommé.
func TestOrdreEnEchecNommeLEquipement(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 12, 0), "presents")
	b.maison.muets[tvG] = true
	b.jusqua(le(12, 22, 20, 0))
	d := b.vueDe(soir).Derniere
	if d == nil || d.Actions == nil || !slices.ContainsFunc(*d.Actions, func(o modele.Ordre) bool { return slices.Contains(o.Echecs, tvG) }) {
		t.Fatalf("échec de la TV gauche attendu : %+v", d)
	}
}
