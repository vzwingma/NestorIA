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
