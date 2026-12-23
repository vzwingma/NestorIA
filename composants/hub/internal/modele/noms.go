package modele

import "strconv"

// Noms associe les identifiants et les clés aux noms déclarés, pour les logs
// (AD-48).
type Noms map[string]string

// De rend le nom déclaré, ou l'identifiant s'il est inconnu.
func (n Noms) De(id string) string {
	if nom, ok := n[id]; ok {
		return nom
	}
	return id
}

// Compter accorde un nom en « s » au nombre.
func Compter(n int, nom string) string {
	if n > 1 {
		nom += "s"
	}
	return strconv.Itoa(n) + " " + nom
}
