package scenarios_test

// Story 4.1 : le bouton de la veilleuse, aujourd'hui géré par deCONZ
// (E04-REQ-06 à 08, AD-6), avec les équipements réels de config/.

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
	"github.com/vzwingma/NestorIA/composants/hub/internal/scenarios"
)

const (
	boutonBebe    = "01a29b0c-3c00-7b95-8c52-2f2ffe579791"
	veilleuse     = "01a29939-22a8-78e8-8f4b-94ecc5b99574"
	lumieresBebe  = "01a29a95-cd9b-736c-855c-e0f5ab36bfa5"
	appuiSimpleID = "01a2a300-0004-7000-8000-000000000004"
	appuiDoubleID = "01a2a300-0005-7000-8000-000000000005"
)

func bancBouton(t *testing.T) (b *banc, lampe string, appuyer func(string, string)) {
	t.Helper()
	b = nouveauBanc(t, le(12, 22, 15, 0), "presents")
	for _, g := range b.cfg.Groupes {
		for _, id := range g.EquipementIDs {
			if g.ID == lumieresBebe && id != veilleuse {
				lampe = id
			}
		}
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	horloge := func() time.Time { return b.heure }
	depot := etats.Ouvrir("", log)
	b.moteur = scenarios.Nouveau(scenarios.Options{
		Scenarios: []modele.Scenario{
			{ID: appuiSimpleID, Nom: "Simple", Quand: []modele.Declencheur{{Bouton: boutonBebe, Appui: modele.AppuiSimple}},
				Actions: []modele.Action{{EquipementID: veilleuse, Inverser: true}}},
			{ID: appuiDoubleID, Nom: "Double", Quand: []modele.Declencheur{{Bouton: boutonBebe, Appui: modele.AppuiDouble}},
				Actions: []modele.Action{{GroupeID: lumieresBebe, Inverser: true}}},
		},
		Equipements: b.cfg.Equipements, Groupes: b.cfg.Groupes,
		Commandes: &commandes.Service{Pilote: b.maison, Journal: b.journal, Log: log},
		Calendrier: phases.Nouveau(phases.Options{Calendrier: b.cfg.Calendrier, Position: phases.PositionDefaut, Depot: depot, Log: log,
			Maintenant: horloge, Synchronisee: func() (bool, error) { return true, nil }}),
		Presence: func() string { return "presents" }, Depot: depot, Log: log, Maintenant: horloge, Periode: time.Hour,
	})
	ctx, annuler := context.WithCancel(context.Background())
	fini := make(chan struct{})
	go func() { defer close(fini); b.moteur.Surveiller(ctx) }()
	t.Cleanup(func() { annuler(); <-fini })
	return b, lampe, func(id, appui string) {
		t.Helper()
		avant := len(b.lignes(id))
		b.moteur.Appui(boutonBebe, appui)
		for fin := time.Now().Add(5 * time.Second); len(b.lignes(id)) == avant; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(fin) {
				t.Fatalf("appui %s sans effet", appui)
			}
		}
	}
}

// E04-REQ-06 : un appui inverse la veilleuse, tout de suite, et se journalise.
func TestAppuiSimple(t *testing.T) {
	b, lampe, appuyer := bancBouton(t)
	for _, attendu := range []bool{true, false} {
		appuyer(appuiSimpleID, modele.AppuiSimple)
		if b.marche(veilleuse) != attendu || b.marche(lampe) {
			t.Fatalf("veilleuse %v, lampe %v ; attendu %v, false", b.marche(veilleuse), b.marche(lampe), attendu)
		}
	}
	l := b.lignes(appuiSimpleID)
	if len(l) != 2 || l[0].Declencheur != "bouton:simple" || l[0].Resultat != journal.ResultatSucces {
		t.Fatalf("journal : %+v", l)
	}
	if v := b.moteur.Lister()[0]; v.Prochaine != nil || v.Derniere == nil {
		t.Fatalf("vue : %+v", v)
	}
}

// E04-REQ-07 : une lumière allumée sur deux, tout s'éteint ; sinon tout
// s'allume. Une lumière injoignable ne compte pas.
func TestAppuiDouble(t *testing.T) {
	b, lampe, appuyer := bancBouton(t)
	b.maison.poser(lampe, true)
	appuyer(appuiDoubleID, modele.AppuiDouble)
	if b.marche(veilleuse) || b.marche(lampe) {
		t.Fatal("une lumière allumée : tout doit s'éteindre")
	}
	appuyer(appuiDoubleID, modele.AppuiDouble)
	if !b.marche(veilleuse) || !b.marche(lampe) {
		t.Fatal("tout éteint : tout doit s'allumer")
	}
	b.maison.mu.Lock()
	b.maison.etats[lampe] = modele.Instantane{Etat: modele.Etat{modele.Marche: true}, Disponibilite: modele.Injoignable}
	b.maison.mu.Unlock()
	b.maison.poser(veilleuse, false)
	appuyer(appuiDoubleID, modele.AppuiDouble)
	if !b.marche(veilleuse) {
		t.Fatal("la lampe injoignable a compté comme allumée")
	}
}

// Un scénario désactivé ne répond plus à l'appui.
func TestAppuiScenarioInactif(t *testing.T) {
	b, _, appuyer := bancBouton(t)
	if _, err := b.moteur.Choisir(appuiSimpleID, modele.ScenarioInactif); err != nil {
		t.Fatal(err)
	}
	b.moteur.Appui(boutonBebe, modele.AppuiSimple)
	appuyer(appuiDoubleID, modele.AppuiDouble) // traité après le premier appui
	if n := len(b.lignes(appuiSimpleID)); n != 0 {
		t.Fatalf("%d exécution(s) d'un scénario inactif", n)
	}
}
