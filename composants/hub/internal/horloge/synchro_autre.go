//go:build !linux

package horloge

// Synchronisee : hors Linux (poste de développement), l'horloge est tenue pour
// synchronisée.
func Synchronisee() (bool, error) { return true, nil }
