package api

// Lecture du journal (E06 AD-73) : l'auteur porte l'alias de son profil ; par
// AWS ne sortent ni adresse, ni appareil, ni identifiant de compte.

import (
	"regexp"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// viseDuChemin : le téléphone ou l'invité visé, dans l'action d'une requête refusée.
var viseDuChemin = regexp.MustCompile(`(/notifications/appareils/|/invites/)[0-9a-zA-Z-]*[0-9-][^/\s]*`)

type vueAuteur struct {
	Sujet string `json:"sujet,omitempty"`
	Alias string `json:"alias,omitempty"`
	Role  string `json:"role"`
}

// vueEntree : « auteur » remplace celui de l'entrée.
type vueEntree struct {
	journal.Entree
	Auteur *vueAuteur `json:"auteur,omitempty"`
}

func vuesJournal(entrees []journal.Entree, profils modele.Profils, distante bool) []vueEntree {
	vues := make([]vueEntree, len(entrees))
	for i, e := range entrees {
		v := vueEntree{Entree: e}
		if e.Auteur != nil {
			v.Auteur = &vueAuteur{Sujet: e.Auteur.Sujet, Alias: profils.De(e.Auteur.Sujet).Alias, Role: e.Auteur.Role}
		}
		if distante {
			v.Origine = journal.Origine{Canal: e.Origine.Canal}
			v.Action = viseDuChemin.ReplaceAllString(e.Action, "${1}"+masque)
			if v.Auteur != nil {
				v.Auteur.Sujet = ""
			}
			// La valeur est l'identifiant du pass, donc le sujet de l'invité.
			if strings.HasPrefix(e.Action, "invite_") {
				v.Valeur = nil
			}
		}
		vues[i] = v
	}
	return vues
}
