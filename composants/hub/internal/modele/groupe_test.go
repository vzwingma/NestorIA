package modele

import "testing"

// E01-REQ-14, AD-19 : allumé si au moins un disponible l'est ; les autres ne
// comptent pas, même s'ils se disent allumés (Devices_Lampes_Groupe.lua).
func TestCalculerEtatGroupe(t *testing.T) {
	g := Groupe{EquipementIDs: []string{"a", "b", "c"}, Capacites: []Capacite{Marche, Niveau}}
	etats := map[string]Instantane{
		"a": {Etat: Etat{Marche: false, Niveau: 20}, Disponibilite: Disponible},
		"b": {Etat: Etat{Marche: true, Niveau: 80}, Disponibilite: Disponible},
		"c": {Etat: Etat{Marche: true, Niveau: 100}, Disponibilite: Injoignable},
	}
	e, indispo := CalculerEtatGroupe(g, func(id string) Instantane { return etats[id] })
	if !e.Marche.Valeur || !e.Marche.Mixte || !e.Niveau.Mixte || *e.Niveau.Min != 20 || *e.Niveau.Max != 80 || len(indispo) != 1 || indispo[0] != "c" {
		t.Fatalf("%+v %+v %v", e.Marche, e.Niveau, indispo)
	}
	etats["a"] = etats["b"]
	e, _ = CalculerEtatGroupe(g, func(id string) Instantane { return etats[id] })
	if e.Marche.Mixte || e.Niveau.Mixte || *e.Niveau.Valeur != 80 {
		t.Fatalf("%+v %+v", e.Marche, e.Niveau)
	}
	e, indispo = CalculerEtatGroupe(g, func(string) Instantane { return Instantane{Disponibilite: Inconnue} })
	if e.Marche != nil || e.Niveau != nil || len(indispo) != 3 {
		t.Fatalf("%+v %v", e, indispo)
	}
}
