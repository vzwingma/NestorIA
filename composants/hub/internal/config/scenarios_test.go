package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const scenarioOK = `scenarios:
  - id: 01a2a039-1c7b-7ba9-b385-e6f803a7f6f4
    nom: Essai
    quand:
      - { heure: "01:00" }
    actions:
      - { equipementId: ` + idLampe + `, marche: false }
`

// E03-REQ-19, 55 : les six scénarios de la maison ; un scénario invalide est
// refusé avec le fichier et la ligne.
func TestScenarios(t *testing.T) {
	cfg, err := Charger("../../../../config")
	if err != nil || len(cfg.Scenarios) != 6 {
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
