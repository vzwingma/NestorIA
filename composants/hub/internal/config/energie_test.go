package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ecrireEnergie(t *testing.T, dir, contenu string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FichierEnergie), []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

// E08 AD-6 : tarifs datés, du plus ancien au plus récent.
func TestEnergie(t *testing.T) {
	dir := ecrire(t, piecesOK, "equipements:\n  - {id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602, nom: Lampe, pieceId: "+idSalon+", type: lumiere, protocole: zigbee2mqtt, adresse: {nom: lampe}}\n")
	ecrireEnergie(t, dir, "tarifs:\n  - { depuis: \"2026-08-01\", kwhEur: 0.22 }\n  - { depuis: 2026-10-01, kwhEur: 0.23, abonnementAnEur: 187.12 }\n")
	cfg, err := Charger(dir)
	if err != nil || len(cfg.Tarifs) != 2 || cfg.Tarifs[0].AbonnementAnEur != nil || cfg.Tarifs[1].Depuis != "2026-10-01" || *cfg.Tarifs[1].AbonnementAnEur != 187.12 {
		t.Fatal(cfg, err)
	}
	for contenu, message := range map[string]string{
		"autre: []\n": "autre",
		"{}\n":        "liste « tarifs » absente",
		"tarifs:\n  - { depuis: octobre, kwhEur: 0.2 }\n":                                               "illisible",
		"tarifs:\n  - { depuis: \"2026-10-01\" }\n":                                                     "kwhEur",
		"tarifs:\n  - { depuis: \"2026-10-01\", kwhEur: 22.8 }\n":                                       "kwhEur",
		"tarifs:\n  - { depuis: \"2026-10-01\", kwhEur: .nan }\n":                                       "kwhEur",
		"tarifs:\n  - { depuis: \"2026-10-01\", kwhEur: 0.2, abonnementAnEur: -1 }\n":                   "abonnementAnEur",
		"tarifs:\n  - { depuis: \"2026-10-01\", kwhEur: 0.2 }\n  - { depuis: 2026-10-01, kwhEur: 0.3 }": "ligne 3 : tarif n°2",
	} {
		ecrireEnergie(t, dir, contenu)
		if _, err := Charger(dir); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%q : %v", contenu, err)
		}
	}
	if err := os.Remove(filepath.Join(dir, FichierEnergie)); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(dir); err == nil {
		t.Error("fichier absent admis")
	}
}
