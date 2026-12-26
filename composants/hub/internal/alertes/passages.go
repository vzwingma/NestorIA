package alertes

// Passages maison vide (E03 AD-47 à AD-49) : une alerte par ouverture, résolue
// à la fermeture.

import "time"

// SignalerPassage ouvre l'alerte d'une ouverture survenue maison vide. depuis
// est nil pour une fermeture seule ; refermee, connue, donne une alerte déjà
// résolue.
func (r *Registre) SignalerPassage(c *Cible, message string, depuis, refermee *time.Time) {
	r.ajouter(Alerte{Type: OuvertureMaisonVide, Cible: c, Message: message, Depuis: enUTC(depuis), RefermeeLe: enUTC(refermee)})
}

// Refermer résout l'alerte de passage de la cible, s'il y en a une d'ouverte.
func (r *Registre) Refermer(c *Cible, le time.Time) {
	r.mu.Lock()
	for i := range r.alertes {
		if r.alertes[i].Etat == Ouverte && meme(r.alertes[i], OuvertureMaisonVide, c) {
			r.alertes[i].RefermeeLe = enUTC(&le)
		}
	}
	r.mu.Unlock()
	r.Resoudre(OuvertureMaisonVide, c)
}
