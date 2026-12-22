//go:build !linux

package machine

import "errors"

// disque : le hub ne tourne que sous Linux ; ailleurs, la mesure est absente.
func disque(string) (int, error) {
	return 0, errors.New("mesure du disque disponible sous Linux seulement")
}
