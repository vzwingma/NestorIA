package modele

import "time"

// Phases de la journée, dans l'ordre d'un cycle (E03-REQ-01).
const (
	PhasePetitMatin = "petit_matin"
	PhaseReveil     = "reveil"
	PhaseJournee    = "journee"
	PhaseSoiree     = "soiree"
	PhaseNuit       = "nuit"
)

// Phases liste les phases dans l'ordre d'un cycle.
var Phases = []string{PhasePetitMatin, PhaseReveil, PhaseJournee, PhaseSoiree, PhaseNuit}

// Heure locale d'un jour, en minutes depuis minuit.
type Heure int

// Horaire d'une phase les jours ouvrés et les jours de repos (samedi,
// dimanche, férié).
type Horaire struct {
	Ouvre, Repos Heure
}

// Calendrier des phases déclaré dans phases.yaml.
type Calendrier struct {
	Fuseau     *time.Location
	PetitMatin Horaire
	Reveil     Horaire
	Journee    Horaire
	// La Journée commence au plus tôt à ces heures en mode Vacances, ou avec
	// l'Été actif.
	JourneeVacances Heure
	JourneeEte      Heure
	// Décalage de la Soirée après le coucher du soleil, au jour le plus court
	// et au jour le plus long.
	CoucherHiver time.Duration
	CoucherEte   time.Duration
	Nuit         Horaire
}
