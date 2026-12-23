package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const phasesOK = `fuseau: Europe/Paris
phases:
  - { cle: petit_matin, ouvre: "07:00", repos: "08:00" }
  - { cle: reveil, ouvre: "07:45", repos: "10:00" }
  - { cle: journee, ouvre: "08:05", repos: "10:20", vacances: "10:00", ete: "10:00" }
  - { cle: soiree, coucher: { hiver: 0, ete: 45 } }
  - { cle: nuit, ouvre: "23:00", repos: "23:59" }
`

func ecrirePhases(t *testing.T, dir, phases string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FichierPhases), []byte(phases), 0o644); err != nil {
		t.Fatal(err)
	}
}

const equipementsOK = `equipements:
  - { id: ` + idLampe + `, nom: Lampe, pieceId: ` + idSalon + `, type: lumiere, protocole: zigbee2mqtt, adresse: { nom: lampe } }
`

// Horaires de la documentation Domoticz (planificateur des scripts Scene_*.lua)
// et décisions du 22/12/2026.
func TestPhasesDuDepot(t *testing.T) {
	for _, dossier := range []string{"../../../../config", "../../../../tests/config"} {
		cfg, err := Charger(dossier)
		if err != nil {
			t.Fatal(err)
		}
		c := cfg.Calendrier
		h := func(h, m int) modele.Heure { return modele.Heure(h*60 + m) }
		attendu := modele.Calendrier{
			Fuseau:     c.Fuseau,
			PetitMatin: modele.Horaire{Ouvre: h(7, 0), Repos: h(8, 0)},
			Reveil:     modele.Horaire{Ouvre: h(7, 45), Repos: h(10, 0)},
			Journee:    modele.Horaire{Ouvre: h(8, 5), Repos: h(10, 20)},
			Nuit:       modele.Horaire{Ouvre: h(23, 0), Repos: h(23, 59)},

			JourneeVacances: h(10, 0), JourneeEte: h(10, 0),
			CoucherHiver: 0, CoucherEte: 45 * time.Minute,
		}
		if c != attendu || c.Fuseau.String() != "Europe/Paris" {
			t.Errorf("%s : %+v", dossier, c)
		}
		if publie := cfg.Fichiers[len(cfg.Fichiers)-3]; publie.Nom != FichierPhases {
			t.Errorf("%s : %s attendu avant la supervision et les scénarios, %s", dossier, FichierPhases, publie.Nom)
		}
	}
}

// E03-REQ-12 : horaires invalides refusés, fichier et ligne nommés.
func TestPhasesInvalides(t *testing.T) {
	remplacer := func(ancien, nouveau string) string { return strings.Replace(phasesOK, ancien, nouveau, 1) }
	lignes := strings.SplitAfter(phasesOK, "\n")
	for _, c := range []struct {
		nom, contenu, message string
		ligne                 int
	}{
		{"fuseau absent", remplacer("fuseau: Europe/Paris\n", ""), "fuseau absent", 0},
		{"fuseau inconnu", remplacer("Europe/Paris", "Mars/Olympe"), "inconnu", 1},
		{"fuseau local", remplacer("Europe/Paris", "Local"), "fuseau absent", 1},
		{"horaire illisible", remplacer(`"07:45"`, `"7h45"`), "illisible", 4},
		{"heure impossible", remplacer(`"07:45"`, `"24:00"`), "illisible", 4},
		{"changement d'heure", remplacer(`"07:00"`, `"02:30"`), "interdit", 3},
		{"horaire absent", remplacer(`, repos: "10:00"`, ""), `"repos" absent`, 4},
		{"ordre des horaires ouvrés", remplacer(`"07:45"`, `"06:45"`), "non croissant", 4},
		{"ordre des horaires de repos", remplacer(`"10:20"`, `"10:00"`), "non croissant", 5},
		{"ordre des phases", lignes[0] + lignes[1] + lignes[3] + lignes[2] + strings.Join(lignes[4:], ""), "hors de sa place", 3},
		{"phase en double", lignes[0] + lignes[1] + lignes[2] + lignes[2] + strings.Join(lignes[3:], ""), "en double", 4},
		{"phase absente", strings.Join(lignes[:6], ""), `"nuit" absente`, 2},
		{"phase inconnue", remplacer("reveil", "sieste"), "inconnue", 4},
		{"nuit trop tôt", remplacer(`"23:00"`, `"21:59"`), "entre 22:00", 7},
		{"coucher hors bornes", remplacer("ete: 45", "ete: 121"), "hors bornes", 6},
		{"coucher incomplet", remplacer(", ete: 45", ""), "attendu", 6},
		{"heure sur la soirée", remplacer("coucher:", `ouvre: "19:00", coucher:`), "soleil", 6},
		{"coucher ailleurs", remplacer(`repos: "08:00"`, `repos: "08:00", coucher: { hiver: 0, ete: 0 }`), "réservé", 3},
		{"vacances ailleurs", remplacer(`repos: "08:00"`, `repos: "08:00", vacances: "09:00"`), "réservés", 3},
		{"vacances absentes", remplacer(`, vacances: "10:00"`, ""), `"vacances" absent`, 5},
		{"vacances après la Nuit", remplacer(`vacances: "10:00"`, `vacances: "23:30"`), "précèdent 22:00", 5},
		{"champ inconnu", remplacer("repos:", "reposs:"), "reposs", 0},
	} {
		t.Run(c.nom, func(t *testing.T) {
			dir := ecrire(t, piecesOK, equipementsOK)
			ecrirePhases(t, dir, c.contenu)
			_, err := Charger(dir)
			var e *Erreur
			if !errors.As(err, &e) || filepath.Base(e.Fichier) != FichierPhases || e.Ligne != c.ligne || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("erreur %v (attendu : %q, ligne %d)", err, c.message, c.ligne)
			}
		})
	}
	dir := ecrire(t, piecesOK, equipementsOK)
	if err := os.Rename(filepath.Join(dir, FichierPhases), filepath.Join(dir, "autre.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(dir); err == nil || !strings.Contains(err.Error(), FichierPhases) {
		t.Fatalf("fichier absent accepté : %v", err)
	}
}
