package pilotage

import (
	"context"
	"errors"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type fausse struct {
	nom      string
	commande []string
	inconnus []modele.Inconnu
}

func (f *fausse) Etat(id string) modele.Instantane {
	return modele.Instantane{Etat: modele.Etat{modele.Marche: true}, Disponibilite: modele.Disponible}
}

func (f *fausse) Commander(_ context.Context, id string, _ modele.Capacite, _ any) (modele.Etat, error) {
	f.commande = append(f.commande, id)
	return modele.Etat{modele.Marche: true}, nil
}

func (f *fausse) HorsInventaire() []modele.Inconnu { return f.inconnus }

// AD-1 : chaque commande part vers l'adaptateur du protocole de l'équipement.
func TestAiguillageParProtocole(t *testing.T) {
	a := &fausse{nom: "a", inconnus: []modele.Inconnu{{Protocole: "a", UniqueID: "2"}, {Protocole: "a", UniqueID: "1"}}}
	b := &fausse{nom: "b", inconnus: []modele.Inconnu{{Protocole: "b", UniqueID: "0"}}}
	m, err := Nouveau([]modele.Equipement{{ID: "x", Protocole: "a"}, {ID: "y", Protocole: "b"}}, map[string]Passerelle{"a": a, "b": b})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Commander(context.Background(), "y", modele.Marche, true); err != nil {
		t.Fatal(err)
	}
	if len(a.commande) != 0 || len(b.commande) != 1 {
		t.Fatalf("commande mal aiguillée : a=%v b=%v", a.commande, b.commande)
	}
	if m.Etat("x").Disponibilite != modele.Disponible || m.Etat("z").Disponibilite != modele.Inconnue {
		t.Fatal("état mal aiguillé")
	}
	if _, err := m.Commander(context.Background(), "z", modele.Marche, true); err == nil {
		t.Fatal("équipement inconnu accepté")
	}
	h := m.HorsInventaire()
	if len(h) != 3 || h[0].UniqueID != "1" || h[1].UniqueID != "2" || h[2].Protocole != "b" {
		t.Fatalf("hors inventaire %v", h)
	}
}

func TestProtocoleSansAdaptateur(t *testing.T) {
	_, err := Nouveau([]modele.Equipement{{ID: "x", Protocole: "zwave"}}, nil)
	if err == nil || errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("erreur attendue : %v", err)
	}
	m, err := Nouveau(nil, nil)
	if err != nil || m.HorsInventaire() == nil {
		t.Fatal("liste vide (non nulle) attendue sans passerelle")
	}
}
