package distant_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
)

// Mêmes exemples que composants/cloud, qui ne peut pas importer ces types.
func TestExemplesDeMessages(t *testing.T) {
	for fichier, cible := range map[string]any{
		"commande.json": &distant.Commande{}, "reponse-succes.json": &distant.Reponse{},
		"reponse-refus.json":   &distant.Reponse{},
		"requete-lecture.json": &distant.Requete{}, "requete-invite.json": &distant.Requete{}, "requete-commande.json": &distant.Requete{},
		"reponse-relayee.json": &distant.ReponseRequete{},
	} {
		brut, err := os.ReadFile("../../../cloud/testdata/messages/" + fichier)
		if err != nil {
			t.Fatal(err)
		}
		d := json.NewDecoder(bytes.NewReader(brut))
		d.DisallowUnknownFields()
		if err := d.Decode(cible); err != nil {
			t.Fatalf("%s : %v", fichier, err)
		}
		recrit, _ := json.Marshal(cible)
		var avant, apres any
		_ = json.Unmarshal(brut, &avant)
		_ = json.Unmarshal(recrit, &apres)
		if !reflect.DeepEqual(avant, apres) {
			t.Errorf("%s réécrit : %s", fichier, recrit)
		}
	}
}
