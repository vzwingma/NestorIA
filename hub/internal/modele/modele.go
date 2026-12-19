// Package modele porte le modèle d'équipement unifié du hub (E01-REQ-03, E01-REQ-04) :
// chaque équipement expose les mêmes capacités, quel que soit son protocole.
package modele

import "fmt"

// Capacite est le nom commun d'une capacité, identique pour tous les protocoles.
type Capacite string

// Capacités communes (E01-REQ-04).
const (
	Marche      Capacite = "marche"      // booléen : allumé / éteint
	Niveau      Capacite = "niveau"      // entier 0-100 (%)
	Position    Capacite = "position"    // entier 0-100 (%), 100 = ouvert
	Consigne    Capacite = "consigne"    // nombre, °C
	Temperature Capacite = "temperature" // nombre, °C (lecture seule)
	Humidite    Capacite = "humidite"    // nombre, % (lecture seule)
	Ouverture   Capacite = "ouverture"   // booléen : ouvert / fermé (lecture seule)
)

// Toutes liste les capacités communes dans un ordre stable.
var Toutes = []Capacite{Marche, Niveau, Position, Consigne, Temperature, Humidite, Ouverture}

// Commandable indique si une capacité accepte une commande.
func (c Capacite) Commandable() bool {
	switch c {
	case Marche, Niveau, Position, Consigne:
		return true
	}
	return false
}

// Connue indique si le nom désigne une capacité commune.
func (c Capacite) Connue() bool {
	for _, k := range Toutes {
		if k == c {
			return true
		}
	}
	return false
}

// Type d'équipement.
type Type string

// Types d'équipement pris en charge en story 1.1.
const (
	Lumiere          Type = "lumiere"
	Prise            Type = "prise"
	CapteurClimat    Type = "capteur_climat"
	CapteurOuverture Type = "capteur_ouverture"
)

// capacitesParType donne les capacités de chaque type.
var capacitesParType = map[Type][]Capacite{
	Lumiere:          {Marche, Niveau},
	Prise:            {Marche},
	CapteurClimat:    {Temperature, Humidite},
	CapteurOuverture: {Ouverture},
}

// CapacitesDe renvoie les capacités d'un type, ou une erreur si le type est inconnu.
func CapacitesDe(t Type) ([]Capacite, error) {
	c, ok := capacitesParType[t]
	if !ok {
		return nil, fmt.Errorf("type d'équipement inconnu %q (attendu : lumiere, prise, capteur_climat, capteur_ouverture)", t)
	}
	return append([]Capacite(nil), c...), nil
}

// Disponibilite d'un équipement.
type Disponibilite string

// Valeurs de disponibilité.
const (
	Disponible  Disponibilite = "disponible"
	Injoignable Disponibilite = "injoignable"
	Inconnue    Disponibilite = "inconnue"
)

// Piece de la maison.
type Piece struct {
	ID  string `json:"id"`
	Nom string `json:"nom"`
}

// Equipement décrit un équipement déclaré (E01-REQ-03).
type Equipement struct {
	ID        string     `json:"id"`
	Nom       string     `json:"nom"`
	Piece     string     `json:"piece"`
	Type      Type       `json:"type"`
	Protocole string     `json:"protocole"`
	Adresse   string     `json:"-"`
	Capacites []Capacite `json:"capacites"`
}

// A indique si l'équipement possède la capacité.
func (e Equipement) A(c Capacite) bool {
	for _, k := range e.Capacites {
		if k == c {
			return true
		}
	}
	return false
}

// Etat est l'état courant d'un équipement : valeur par capacité.
type Etat map[Capacite]any
