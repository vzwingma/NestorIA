package ouvertures

// Passages maison vide (E03 AD-47 et AD-48) : un capteur qui change d'état
// pendant une absence est signalé, après l'attente de retour déclarée.

import (
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// passage en attente : première ouverture et dernière fermeture.
type passage struct {
	debut           time.Duration // Ecoule au premier changement
	ouvert, referme *time.Time
}

func cibleDe(d modele.Ouverture) *alertes.Cible {
	return &alertes.Cible{Genre: alertes.GenreEquipement, ID: d.EquipementID}
}

func (s *Surveillance) vide() bool { return s.o.Vide != nil && s.o.Vide() }

// noterPassage compare l'état lu au précédent ; la première lecture ne sert que
// de référence.
func (s *Surveillance) noterPassage(d modele.Ouverture, ouvert bool) {
	precedent, connu := s.connus[d.EquipementID]
	s.connus[d.EquipementID] = ouvert
	maintenant := s.o.Horloge()
	if !ouvert {
		if _, signalee := s.o.Alertes.OuverteDe(alertes.OuvertureMaisonVide, cibleDe(d)); signalee {
			// Même si quelqu'un est rentré, ou après un redémarrage.
			s.o.Alertes.Refermer(cibleDe(d), maintenant)
			return
		}
	}
	if !connu || precedent == ouvert || !s.vide() {
		return
	}
	p := s.attentes[d.EquipementID]
	if p == nil {
		p = &passage{debut: s.o.Ecoule()}
		s.attentes[d.EquipementID] = p
	}
	if !ouvert {
		p.referme = &maintenant
		return
	}
	p.referme = nil
	if p.ouvert == nil {
		p.ouvert = &maintenant
	}
}

// signaler ouvre l'alerte d'un passage à la fin de son attente ; un retour
// l'oublie.
func (s *Surveillance) signaler(d modele.Ouverture) {
	p := s.attentes[d.EquipementID]
	if p == nil {
		return
	}
	if !s.vide() {
		delete(s.attentes, d.EquipementID)
		return
	}
	if s.o.Ecoule()-p.debut < d.AttenteRetour {
		return
	}
	delete(s.attentes, d.EquipementID)
	quoi := "ouverture"
	if p.ouvert == nil {
		quoi = "fermeture"
	}
	s.o.Alertes.SignalerPassage(cibleDe(d), s.o.Noms.De(d.EquipementID)+" : "+quoi+", maison vide.", p.ouvert, p.referme)
}
