package api

import (
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
)

// E06-REQ-52 : adresses et sujets disparaissent, le reste est intact.
func TestMasquerFichiers(t *testing.T) {
	lu := []config.Fichier{{Nom: "essai.yaml", Contenu: `# sujet : commentaire gardé
    adresse: { uniqueid: "00:17:88:01:09:ae:9a:8c-0b" }
    capteur: "00:15:8d:00:07:05:03:ec-01-0402"
    sujet: 3f2a9c1e-1111-2222-3333-444455556666
  - { sujet: "abc-def", couleur: jaune }
  mac: AA:BB:CC:DD:EE:FF
    adresse: { nom: "0x00158d0007d3f5a1" }
  heureUtc: "01:00"
`}}
	rendu := masquerFichiers(lu)[0].Contenu
	for _, interdit := range []string{"00:17", "00:15", "3f2a9c1e", "abc-def", "AA:BB", "0x00158d"} {
		if strings.Contains(rendu, interdit) {
			t.Errorf("« %s » reste :\n%s", interdit, rendu)
		}
	}
	for _, garde := range []string{"# sujet : commentaire gardé", `uniqueid: "masqué"`, "sujet: masqué", "couleur: jaune", `heureUtc: "01:00"`} {
		if !strings.Contains(rendu, garde) {
			t.Errorf("« %s » absent :\n%s", garde, rendu)
		}
	}
	if !strings.Contains(lu[0].Contenu, "abc-def") {
		t.Error("l'original a été modifié")
	}
}
