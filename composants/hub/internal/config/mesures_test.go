package config

import (
	"strings"
	"testing"
)

// AD-30 : mesures.yaml refuse une clé inconnue, un doublon ou un nom vide.
func TestMesures(t *testing.T) {
	dir := ecrire(t, piecesOK, "equipements:\n  - {id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602, nom: Lampe, pieceId: "+idSalon+", type: lumiere, protocole: zigbee2mqtt, adresse: {nom: lampe}}\n")
	ecrireMesures(t, dir, "mesures:\n  - { cle: player, nom: Player, nomFreebox: POP }\n  - { cle: nas, nom: NAS, nomFreebox: NAS-CS-VZ }\n")
	cfg, err := Charger(dir)
	if err != nil || len(cfg.Mesures) != 2 {
		t.Fatal(cfg, err)
	}
	for contenu, message := range map[string]string{
		"mesures:\n  - { cle: tv, nom: TV, nomFreebox: TV }\n":                                                 "inconnue",
		"mesures:\n  - { cle: player, nom: Player }\n":                                                         "nomFreebox absent",
		"mesures:\n  - { cle: player, nomFreebox: POP }\n":                                                     "nom obligatoire",
		"mesures:\n  - { cle: player, nom: A, nomFreebox: POP }\n  - { cle: player, nom: B, nomFreebox: X }\n": "déjà déclarée",
		"autre: []\n": "autre",
	} {
		ecrireMesures(t, dir, contenu)
		if _, err := Charger(dir); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%q : %v", contenu, err)
		}
	}
}
