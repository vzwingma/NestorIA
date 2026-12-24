package pilotage

import (
	"context"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E01-REQ-12, AD-20 : un niveau allume un équipement sans variation, 0
// l'éteint (Groupes_Lampes.lua).
func TestOrdres(t *testing.T) {
	variable := modele.Equipement{ID: "a", Capacites: []modele.Capacite{modele.Marche, modele.Niveau}}
	inter := modele.Equipement{ID: "b", Capacites: []modele.Capacite{modele.Marche}}
	eqs := []modele.Equipement{variable, inter}
	for _, n := range []int{40, 0} {
		o := Ordres(eqs, modele.Niveau, n)
		if o[0].Capacite != modele.Niveau || o[0].Valeur != n || o[1].Capacite != modele.Marche || o[1].Valeur != (n > 0) {
			t.Fatalf("%d : %+v", n, o)
		}
	}
	for _, o := range Ordres(eqs, modele.Marche, true) {
		if o.Capacite != modele.Marche || o.Valeur != true {
			t.Fatalf("%+v", o)
		}
	}
}

type passerelleEnPanique struct{}

func (passerelleEnPanique) Commander(_ context.Context, id string, _ modele.Capacite, _ any) (modele.Etat, error) {
	if id == "a" {
		panic("défaut simulé")
	}
	return nil, nil
}

// E05 AD-24 : la panique d'une passerelle n'arrête ni le hub, ni les autres membres.
func TestDiffuserSurvitAUnePanique(t *testing.T) {
	res := Diffuser(context.Background(), passerelleEnPanique{}, []Ordre{
		{Equipement: modele.Equipement{ID: "a"}}, {Equipement: modele.Equipement{ID: "b"}},
	})
	if res[0].Err == nil || res[1].Err != nil {
		t.Fatalf("%+v", res)
	}
}
