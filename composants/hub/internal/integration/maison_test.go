package integration

import (
	"net/http"
	"reflect"
	"testing"
)

// E05-REQ-23, 24 : « /maison » réunit les routes séparées, sans changer leur forme.
func TestMaison(t *testing.T) {
	r := appeler(t, http.MethodGet, "/api/v1/maison", nil, jetonOK)
	if r.statut != http.StatusOK {
		t.Fatalf("maison : %d %s", r.statut, r.corps)
	}
	maison := r.json(t)
	for cle, chemin := range map[string]string{
		"version": "hub", "pieces": "pieces", "groupes": "groupes", "alertes": "alertes?etat=ouverte",
	} {
		seule := appeler(t, http.MethodGet, "/api/v1/"+chemin, nil, jetonOK).json(t)[cle]
		if cle == "version" && maison[cle] != seule {
			t.Errorf("version : %v, %v", maison[cle], seule)
		}
		// Les valeurs changent d'une lecture à l'autre : mêmes objets, même ordre.
		if a, b := identifiants(maison[cle]), identifiants(seule); !reflect.DeepEqual(a, b) {
			t.Errorf("%s : %v, attendu %v", cle, a, b)
		}
	}
	if n := len(maison["equipements"].([]any)); n == 0 {
		t.Error("aucun équipement")
	}
	if _, ok := maison["coupeesAuMur"].([]any); !ok {
		t.Errorf("coupeesAuMur : %v", maison["coupeesAuMur"])
	}
}

func identifiants(v any) []any {
	liste, _ := v.([]any)
	var ids []any
	for _, x := range liste {
		ids = append(ids, x.(map[string]any)["id"])
	}
	return ids
}
