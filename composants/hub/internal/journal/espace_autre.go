//go:build !unix

package journal

import "math"

// espaceLibre n'est mesuré que sous Unix, système de l'image du hub ; sur un
// poste de développement Windows, seule l'ouverture du fichier est contrôlée.
func espaceLibre(string) (uint64, error) { return math.MaxUint64, nil }
