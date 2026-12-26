package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const scenarioOK = `scenarios:
  - id: 01a2a039-1c7b-7ba9-b385-e6f803a7f6f4
    nom: Essai
    quand:
      - { heure: "01:00" }
    actions:
      - { equipementId: ` + idLampe + `, marche: false }
`

// E03-REQ-19, 55 : les onze scénarios de la maison ; un scénario invalide est
// refusé avec le fichier et la ligne.
func TestScenarios(t *testing.T) {
	cfg, err := Charger("../../../../config")
	if err != nil || len(cfg.Scenarios) != 11 {
		t.Fatalf("scénarios du dépôt : %v", err)
	}
	for _, c := range []struct{ avant, apres, attendu string }{
		{idLampe, idSalon, "inconnue"},
		{`heure: "01:00"`, `heure: "02:30"`, "02:00 à 02:59"},
		{`heure: "01:00"`, `heure: "01:00", phase: nuit`, "un seul champ"},
		{`heure: "01:00"`, `phase: matin`, "inconnue"},
		{`heure: "01:00"`, `presence: invite`, "inconnue"},
		{`heure: "01:00"`, `lever: { hiver: 130, ete: 0 }`, "minutes"},
		{`heure: "01:00"`, `lever: { hiver: 30 }`, "attendus"},
		{`marche: false`, `marche: false, niveau: 3`, "un seul champ"},
		{`marche: false`, `niveau: 130`, "entier"},
		{`marche: false`, `marche: true, seulementAllumees: true`, "seulementAllumees"},
		{"    actions:\n", "    si: { avant: \"25:00\" }\n    actions:\n", "illisible"},
		{"    actions:\n", "    si: { phases: [] }\n    actions:\n", "vide"},
		{`marche: false`, `marche: false, inverser: true`, "un seul champ"},
		{`marche: false`, `inverser: false`, "inverser"},
		{`heure: "01:00"`, `bouton: ` + idLampe + `, appui: simple`, "type bouton"},
		{`heure: "01:00"`, `bouton: ` + idLampe, "vont ensemble"},
		{`heure: "01:00"`, `appui: simple, heure: "01:00"`, "vont ensemble"},
		{`    nom: Essai`, "    nom: Essai\n    couleur: bleue", "couleur"},
	} {
		dir := ecrire(t, "pieces:\n  - { id: "+idSalon+", nom: Salon }\n", equipementsOK)
		ecrireMesures(t, dir, "mesures: []\n")
		ecrireGroupes(t, dir, "groupes: []\n")
		if err := os.WriteFile(filepath.Join(dir, FichierScenarios), []byte(strings.Replace(scenarioOK, c.avant, c.apres, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Charger(dir)
		var e *Erreur
		if !errors.As(err, &e) || !strings.HasSuffix(e.Fichier, FichierScenarios) || !strings.Contains(err.Error(), c.attendu) {
			t.Errorf("%q : %v", c.apres, err)
		}
	}
}

// E03 AD-19 à AD-21 : volets, chauffage, variantes, bornes et rejeu, sur la
// maison simulée des tests.
func TestScenariosVoletsEtChauffage(t *testing.T) {
	const (
		volet       = "01a29b0c-9000-7000-8000-000000000001"
		chauf       = "01a29b0c-9000-7000-8000-000000000003"
		lampe       = "01a2a300-0010-7000-8000-000000000010"
		actionVolet = "      - equipementId: " + volet + "\n        position: 0\n        sansRouvrir: true\n" +
			"        variantes:\n          - { si: { ete: actif }, position: 10 }\n"
		base = "scenarios:\n  - id: 01a2a039-1c7b-7ba9-b385-e6f803a7f6f4\n    nom: Essai\n    quand:\n" +
			"      - { phase: soiree }\n    rejeu: [soiree]\n    actions:\n" + actionVolet +
			"      - equipementId: " + chauf + "\n        consigne: 19\n        variantes:\n" +
			"          - { si: { mode: vacances, presence: absents }, consigne: 10 }\n"
		variante = "          - { si: { ete: actif }, position: 10 }\n"
	)
	charger := func(scenarios string) (*Config, error) {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("../../../../tests/config")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, FichierScenarios), []byte(scenarios), 0o644); err != nil {
			t.Fatal(err)
		}
		return Charger(dir)
	}
	EnregistrerProtocole(Protocole{Nom: "deconz", CleAdresse: "uniqueid"})
	EnregistrerProtocole(Protocole{Nom: "tydom", CleAdresse: "endpoint", Types: []modele.Type{modele.Volet, modele.Thermostat}})
	cfg, err := charger(base)
	if err != nil {
		t.Fatal(err)
	}
	a := cfg.Scenarios[0].Actions
	if a[0].Position == nil || !a[0].SansRouvrir || len(a[0].Variantes) != 1 || *a[1].Consigne != 19 {
		t.Fatalf("actions : %+v", a)
	}
	for _, c := range []struct{ avant, apres, attendu string }{
		{"position: 0\n", "position: 101\n", "entier"},
		{"consigne: 19\n", "consigne: 9\n", "10 à 30"},
		{"position: 0\n", "position: 0\n        niveau: 1\n", "un seul champ"},
		{"position: 0\n", "ouvert: true\n", "ouvert"},
		{"position: 10 }", "consigne: 10 }", "comme l'action"},
		{"{ si: { ete: actif }, position: 10 }", "{ si: {}, position: 10 }", "presence, mode ou ete"},
		{"{ ete: actif }", "{ ete: oui }", "inconnu"},
		{"{ ete: actif }", "{ mode: hiver }", "inconnu"},
		{variante, variante + "          - { si: { ete: actif }, position: 20 }\n", "mêmes conditions"},
		{"sansRouvrir: true\n", "sansRouvrir: true\n        sansRefermer: true\n", "s'excluent"},
		{"consigne: 19\n", "consigne: 19\n        sansRouvrir: true\n", "position seulement"},
		{"rejeu: [soiree]", "rejeu: []", "vide"},
		{"rejeu: [soiree]", "rejeu: [nuit]", "déclencheur"},
		{"rejeu: [soiree]", "rejeu: [matin]", "inconnue"},
		{actionVolet, "      - { equipementId: " + lampe + ", marche: false }\n", "lumière"},
	} {
		if !strings.Contains(base, c.avant) {
			t.Fatalf("modèle sans %q", c.avant)
		}
		_, err := charger(strings.Replace(base, c.avant, c.apres, 1))
		var e *Erreur
		if !errors.As(err, &e) || !strings.HasSuffix(e.Fichier, FichierScenarios) || !strings.Contains(err.Error(), c.attendu) {
			t.Errorf("%q → %q : %v", c.avant, c.apres, err)
		}
	}
}
