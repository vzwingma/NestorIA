package phases

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// Position approximative de la maison, en degrés. Elle est privée : elle ne
// sort ni dans l'API ni dans les logs (E03 AD-4).
type Position struct {
	Latitude, Longitude float64
}

// PositionDefaut : centre de la France, quand aucune position n'est déclarée.
var PositionDefaut = Position{Latitude: 46.6, Longitude: 2.4}

// LirePosition lit « latitude,longitude » en métropole, arrondie au dixième de
// degré. L'erreur ne cite pas la valeur.
func LirePosition(s string) (Position, error) {
	refus := errors.New("position illisible ou hors de la métropole (attendu : « latitude,longitude », latitude de 41 à 51.5, longitude de -5.5 à 9.8, ex. 48.9,2.3)")
	lat, lon, ok := strings.Cut(s, ",")
	if !ok {
		return Position{}, refus
	}
	a, errA := strconv.ParseFloat(strings.TrimSpace(lat), 64)
	o, errO := strconv.ParseFloat(strings.TrimSpace(lon), 64)
	// Comparaisons en positif : « NaN » est refusé.
	if errA != nil || errO != nil || !(a >= 41 && a <= 51.5 && o >= -5.5 && o <= 9.8) {
		return Position{}, refus
	}
	return Position{Latitude: math.Round(a*10) / 10, Longitude: math.Round(o*10) / 10}, nil
}
