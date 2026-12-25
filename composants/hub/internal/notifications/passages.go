package notifications

// Passages maison vide (E03 AD-49) : l'ouverture, puis la fermeture dans la même
// notification. Le texte ne dit ni la présence ni que la maison est vide : il
// passe par Google.

import (
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
)

// passageMax : au-delà, un passage terminé et jamais envoyé n'a plus d'intérêt.
const passageMax = 24 * time.Hour

// passages prépare un envoi par passage nouveau ou refermé depuis le dernier
// envoi. Un passage terminé avant son envoi part quand même, une fois.
func (s *Service) passages(t *telephone, liste []alertes.Alerte, maintenant time.Time) []lot {
	var lots []lot
	for _, a := range liste {
		if a.Type != alertes.OuvertureMaisonVide || a.OuverteLe.Before(t.InscritLe) {
			continue
		}
		e, envoyee := t.Envois[a.ID]
		terminee := a.Etat == alertes.Resolue
		if envoyee && (e.Termine || !terminee) {
			continue
		}
		if !envoyee && terminee && a.ResolueLe != nil && maintenant.Sub(*a.ResolueLe) >= passageMax {
			continue
		}
		m := message{AlerteID: a.ID, Etiquette: a.ID, Canal: CanalOuvertures}
		m.Titre, m.Corps = s.textePassage(a, maintenant)
		if envoyee && (a.RefermeeLe == nil || s.o.Vide == nil || !s.o.Vide()) { // refermée par quelqu'un qui est rentré
			m.Canal, m.Silencieux = CanalASurveiller, true
		}
		lots = append(lots, lot{m: m, alertes: []alertes.Alerte{a}, termine: terminee})
	}
	return lots
}

func (s *Service) textePassage(a alertes.Alerte, maintenant time.Time) (titre, corps string) {
	nom := "un équipement"
	if a.Cible != nil {
		nom = s.o.Noms.De(a.Cible.ID)
	}
	heure := func(t time.Time) string {
		ici := t.In(s.o.Fuseau)
		if ici.Format(time.DateOnly) != maintenant.In(s.o.Fuseau).Format(time.DateOnly) {
			return ici.Format("15:04 le 02/01")
		}
		return ici.Format("15:04")
	}
	switch {
	case a.RefermeeLe == nil && a.Etat != alertes.Resolue && a.Depuis != nil:
		return "Ouverture : " + nom, "À " + heure(*a.Depuis) + "."
	case a.RefermeeLe == nil: // résolue sans fermeture vue : plus déclarée
		return "Ouverture : " + nom, "Plus surveillée."
	case a.Depuis == nil:
		return "Fermeture : " + nom, "À " + heure(*a.RefermeeLe) + "."
	}
	return "Fermeture : " + nom, "Ouverture à " + heure(*a.Depuis) + ", fermeture à " + heure(*a.RefermeeLe) + "."
}
