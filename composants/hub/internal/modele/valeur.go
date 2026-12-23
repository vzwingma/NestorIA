package modele

import (
	"fmt"
	"math"
)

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
		if !ok || f < 10 || f > 30 || f*2 != math.Trunc(f*2) {
			return nil, fmt.Errorf("« consigne » attend un nombre de 10 à 30 °C, par pas de 0,5")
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
