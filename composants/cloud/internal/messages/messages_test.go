package messages_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// Chaque exemple se relit sans champ inconnu et se réécrit à l'identique.
func TestExemples(t *testing.T) {
	for fichier, cible := range map[string]any{
		"requete-lecture.json": &messages.Commande{}, "requete-invite.json": &messages.Commande{}, "requete-commande.json": &messages.Commande{},
		"reponse-relayee.json": &messages.Reponse{},
	} {
		brut, err := os.ReadFile("../../testdata/messages/" + fichier)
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
