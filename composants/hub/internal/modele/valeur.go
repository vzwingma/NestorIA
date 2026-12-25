package modele

import (
	"fmt"
	"math"
)

// Bornes, pas et hors gel d'une consigne (E02 AD-13, AD-15).
const (
	ConsigneMin     = 10
	ConsigneMax     = 30
	ConsignePas     = 0.5
	ConsigneHorsGel = 10
)

// Limites de réglage d'un équipement, publiées aux écrans (E06 AD-54).
type Limites struct {
	Consigne LimitesConsigne `json:"consigne"`
}

type LimitesConsigne struct {
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Pas     float64 `json:"pas"`
	HorsGel float64 `json:"horsGel"`
}

// LimitesDe donne les limites d'un type d'équipement ; nil s'il n'en a pas.
func LimitesDe(t Type) *Limites {
	if t != Thermostat {
		return nil
	}
	return &Limites{LimitesConsigne{ConsigneMin, ConsigneMax, ConsignePas, ConsigneHorsGel}}
}

// NormaliserValeur vérifie la valeur d'une commande et la ramène à son type Go
// (bool, int ou float64). Les valeurs JSON arrivent en bool ou float64.
func NormaliserValeur(c Capacite, v any) (any, error) {
	switch c {
	case Marche, Ouvert:
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("« %s » attend un booléen", c)
		}
		return b, nil
	case Niveau, Position:
		f, ok := v.(float64)
		if !ok || f != math.Trunc(f) || f < 0 || f > 100 {
			return nil, fmt.Errorf("« %s » attend un entier de 0 à 100", c)
		}
		return int(f), nil
	case Consigne:
		f, ok := v.(float64)
		if !ok || f < ConsigneMin || f > ConsigneMax || f/ConsignePas != math.Trunc(f/ConsignePas) {
			return nil, fmt.Errorf("« consigne » attend un nombre de %d à %d °C, par pas de 0,5", ConsigneMin, ConsigneMax)
		}
		return f, nil
	}
	return nil, fmt.Errorf("la capacité « %s » ne se commande pas", c)
}

// MemeValeur compare une valeur demandée et une valeur confirmée.
func MemeValeur(a, b any) bool {
	switch x := a.(type) {
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case int:
		switch y := b.(type) {
		case int:
			return x == y
		case float64:
			return float64(x) == y
		}
	case float64:
		switch y := b.(type) {
		case float64:
			return math.Abs(x-y) < 0.01
		case int:
			return math.Abs(x-float64(y)) < 0.01
		}
	}
	return false
}
