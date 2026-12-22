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

// E02-REQ-10, E02 AD-9 : ouvert si au moins un volet l'est (Groupes_Volets.lua).
func TestCalculerEtatGroupeVolets(t *testing.T) {
	g := Groupe{Famille: FamilleVolets, EquipementIDs: []string{"a", "b"}, Capacites: []Capacite{Ouvert, Position}}
	etats := map[string]Instantane{
		"a": {Etat: Etat{Ouvert: false, Position: 0}, Disponibilite: Disponible},
		"b": {Etat: Etat{Ouvert: true, Position: 60}, Disponibilite: Disponible},
	}
	lire := func(id string) Instantane { return etats[id] }
	e, _ := CalculerEtatGroupe(g, lire)
	if e.Marche != nil || !e.Ouvert.Valeur || !e.Ouvert.Mixte || !e.Position.Mixte || *e.Position.Min != 0 || *e.Position.Max != 60 {
		t.Fatalf("%+v", e)
	}
	etats["b"] = etats["a"]
	e, _ = CalculerEtatGroupe(g, lire)
	if e.Ouvert.Valeur || e.Ouvert.Mixte || e.Position.Mixte || *e.Position.Valeur != 0 {
		t.Fatalf("%+v", e)
	}
}
