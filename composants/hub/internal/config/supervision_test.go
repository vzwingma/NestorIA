package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const supervisionOK = `zigbee:
  pileFaiblePct: 20
  lienFaibleLqi: 100
  silenceClimatHeures: 24
  silenceOuvertureHeures: 168
  lumiereHorsReseauHeures: 24
raspberryPi:
  memoirePct: 90
  processeurPct: 90
  temperatureC: 75
  disquePct: 85
sauvegarde:
  heureUtc: "03:30"
ouvertures: []
`

func ecrireSupervision(t *testing.T, dir, contenu string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FichierSupervision), []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

const equipementSalon = "equipements:\n  - { id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602, nom: Lampe, pieceId: " + idSalon +
	", type: lumiere_switch, protocole: zigbee2mqtt, adresse: { nom: lampe } }\n"

// E01-REQ-78, AD-41.
func TestSupervision(t *testing.T) {
	cfg, err := Charger(ecrire(t, piecesOK, equipementSalon))
	if err != nil {
		t.Fatal(err)
	}
	if s := cfg.Supervision; s.Zigbee.PileFaiblePct != 20 || s.Zigbee.SilenceOuverture != 168*time.Hour ||
		s.RaspberryPi.TemperatureC != 75 || s.HeureSauvegarde != 3*time.Hour+30*time.Minute {
		t.Fatalf("%+v", s)
	}
	for nom, cas := range map[string]struct{ avant, apres, attendu string }{
		"champ absent":    {"  lienFaibleLqi: 100\n", "", "absent"},
		"champ inconnu":   {"  lienFaibleLqi: 100\n", "  lienFaibleLqi: 100\n  autre: 1\n", "ligne 4"},
		"pourcentage":     {"memoirePct: 90", "memoirePct: 100", "de 1 à 99"},
		"lqi":             {"lienFaibleLqi: 100", "lienFaibleLqi: 256", "de 1 à 255"},
		"durée nulle":     {"silenceClimatHeures: 24", "silenceClimatHeures: 0", "ligne 4"},
		"température":     {"temperatureC: 75", "temperatureC: 86", "de 40 à 85"},
		"heure illisible": {`"03:30"`, `"25:00"`, "heure attendue"},
		"section absente": {"sauvegarde:\n  heureUtc: \"03:30\"\n", "", "absent"},
		"vide":            {supervisionOK, "", "vide"},
	} {
		dir := ecrire(t, piecesOK, equipementSalon)
		ecrireSupervision(t, dir, strings.Replace(supervisionOK, cas.avant, cas.apres, 1))
		_, err := Charger(dir)
		var e *Erreur
		if !errors.As(err, &e) || !strings.HasSuffix(e.Fichier, FichierSupervision) || !strings.Contains(err.Error(), cas.attendu) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

const capteursOuverture = "equipements:\n" +
	"  - { id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602, nom: Porte, pieceId: " + idSalon + ", type: capteur_ouverture, protocole: zigbee2mqtt, adresse: { nom: porte } }\n" +
	"  - { id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5603, nom: Lampe, pieceId: " + idSalon + ", type: lumiere_switch, protocole: zigbee2mqtt, adresse: { nom: lampe } }\n"

// E03-REQ-70 et 77.
func TestOuvertures(t *testing.T) {
	const porte = "  - equipementId: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602\n    alerteSecondes: 30\n    rappelsSecondes: [300, 1800]\n    attenteRetourSecondes: 300\n"
	avec := func(liste string) string {
		return strings.Replace(supervisionOK, "ouvertures: []\n", "ouvertures:\n"+liste, 1)
	}
	dir := ecrire(t, piecesOK, capteursOuverture)
	ecrireSupervision(t, dir, avec(porte))
	cfg, err := Charger(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := cfg.Supervision.Ouvertures
	if len(o) != 1 || o[0].Alerte != 30*time.Second || len(o[0].Rappels) != 2 || o[0].Rappels[1] != 30*time.Minute || o[0].AttenteRetour != 5*time.Minute {
		t.Fatalf("%+v", o)
	}
	for nom, cas := range map[string]struct{ liste, attendu string }{
		"équipement inconnu":   {strings.Replace(porte, "5602", "5699", 1), "inconnu"},
		"autre type":           {strings.Replace(porte, "5602", "5603", 1), "capteur_ouverture"},
		"en double":            {porte + porte, "deux fois"},
		"rappel avant alerte":  {strings.Replace(porte, "[300, 1800]", "[20]", 1), "croissants"},
		"rappels décroissants": {strings.Replace(porte, "[300, 1800]", "[300, 200]", 1), "croissants"},
		"six rappels":          {strings.Replace(porte, "[300, 1800]", "[31, 32, 33, 34, 35, 36]", 1), "de 0 à 5"},
		"délai nul":            {strings.Replace(porte, "alerteSecondes: 30", "alerteSecondes: 0", 1), "de 1 à 86400"},
		"attente négative":     {strings.Replace(porte, "attenteRetourSecondes: 300", "attenteRetourSecondes: -1", 1), "de 0 à 600"},
		"attente trop longue":  {strings.Replace(porte, "attenteRetourSecondes: 300", "attenteRetourSecondes: 601", 1), "de 0 à 600"},
		"champ absent":         {strings.Replace(porte, "    alerteSecondes: 30\n", "", 1), "absent"},
		"champ inconnu":        {porte + "    autre: 1\n", "inconnu"},
		"pas une liste":        {"  porte: 1\n", "liste attendue"},
	} {
		dir := ecrire(t, piecesOK, capteursOuverture)
		ecrireSupervision(t, dir, avec(cas.liste))
		_, err := Charger(dir)
		var e *Erreur
		if !errors.As(err, &e) || e.Ligne == 0 || !strings.HasSuffix(e.Fichier, FichierSupervision) || !strings.Contains(err.Error(), cas.attendu) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

// E06 AD-25 : places facultatives sur la carte Zigbee.
func TestPlacesSurLaCarte(t *testing.T) {
	avec := func(coordinateur string) string {
		return strings.Replace(supervisionOK, "  lienFaibleLqi: 100\n", "  lienFaibleLqi: 100\n  coordinateur: "+coordinateur+"\n", 1)
	}
	dir := ecrire(t, piecesOK, equipementSalon)
	ecrireSupervision(t, dir, avec("{ pieceId: "+idSalon+", plan: { x: 15, y: 50 } }"))
	cfg, err := Charger(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Supervision.Coordinateur; c == nil || c.PieceID != idSalon || c.Plan.X != 15 || c.Plan.Y != 50 {
		t.Fatalf("coordinateur : %+v", c)
	}
	for nom, valeur := range map[string]string{
		"pièce inconnue": "{ pieceId: 01a28e1d-0000-7000-8000-000000000000, plan: { x: 1, y: 1 } }",
		"sans plan":      "{ pieceId: " + idSalon + " }",
		"hors limites":   "{ pieceId: " + idSalon + ", plan: { x: 101, y: 1 } }",
	} {
		ecrireSupervision(t, dir, avec(valeur))
		if _, err := Charger(dir); err == nil {
			t.Errorf("%s : acceptée", nom)
		}
	}
	for _, cas := range []struct{ x, y int }{{-1, 0}, {0, 101}} {
		if _, err := lirePoint(&pointYAML{X: &cas.x, Y: &cas.y}); err == nil {
			t.Errorf("plan %+v accepté", cas)
		}
	}
}
