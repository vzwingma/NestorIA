// Package phases tient la phase de la journée, le mode du domicile et le
// réglage Été (E03 AD-7). Il calcule et publie ; il ne commande aucun
// équipement et n'importe aucun paquet de pilotage.
package phases

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Periode de recalcul de la phase (AD-1).
const Periode = 10 * time.Second

// Clés des statuts et leurs valeurs.
const (
	CleMode  = "mode"
	CleEte   = "ete"
	ClePhase = "phase"

	Normal   = "normal"
	Vacances = "vacances"
	Actif    = "actif"
	Inactif  = "inactif"
	Inconnue = "inconnue"
)

// valeurs admises d'un réglage ; la première vaut au premier démarrage.
var valeurs = map[string][]string{CleMode: {Normal, Vacances}, CleEte: {Inactif, Actif}}

// ErrValeur : réglage ou valeur inconnus.
var ErrValeur = errors.New("valeur inconnue")

// Options du moteur.
type Options struct {
	Calendrier modele.Calendrier
	Position   Position
	Depot      *etats.Depot
	Log        *slog.Logger
	// Maintenant et Synchronisee sont injectées : les tests rejouent une année
	// entière.
	Maintenant   func() time.Time
	Synchronisee func() (bool, error)
	Periode      time.Duration // 10 s par défaut
}

// Moteur calcule la phase et conserve le mode et l'Été.
type Moteur struct {
	o   Options
	cal calendrier

	mu        sync.Mutex
	phase     etats.Valeur
	mode, ete etats.Valeur
	sure      bool      // horloge synchronisée au moins une fois (AD-5)
	calculee  time.Time // dernier calcul de la phase
}

// Nouveau reprend la phase, le mode et l'Été conservés (E03-REQ-09, 18).
func Nouveau(o Options) *Moteur {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	m := &Moteur{o: o, cal: calendrier{o.Calendrier, o.Position}}
	o.Depot.Lire(func(c *etats.Contenu) { m.phase, m.mode, m.ete = c.Phase, c.Mode, c.Ete })
	for cle, v := range map[string]*etats.Valeur{CleMode: &m.mode, CleEte: &m.ete} {
		if !slices.Contains(valeurs[cle], v.Valeur) {
			*v = etats.Valeur{Valeur: valeurs[cle][0]}
		}
	}
	return m
}

// Surveiller recalcule la phase à chaque période jusqu'à l'annulation de ctx.
func (m *Moteur) Surveiller(ctx context.Context) {
	t := time.NewTicker(m.o.Periode)
	defer t.Stop()
	for {
		m.Actualiser()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Actualiser recalcule la phase.
func (m *Moteur) Actualiser() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actualiser(m.o.Maintenant())
}

func (m *Moteur) reglages() reglages {
	return reglages{vacances: m.mode.Valeur == Vacances, ete: m.ete.Valeur == Actif}
}

// horlogeSure : une désynchronisation après la première synchronisation
// n'efface pas la phase (AD-5).
func (m *Moteur) horlogeSure() bool {
	if !m.sure {
		ok, err := m.o.Synchronisee()
		if err != nil {
			m.o.Log.Warn("état de l'horloge illisible : phase inconnue", "erreur", err)
		}
		m.sure = ok && err == nil
	}
	return m.sure
}

// conservee renvoie le rang de la phase déjà atteinte, si elle vaut pour le
// cycle : son « depuis » tombe entre son Petit matin et le suivant.
func (m *Moteur) conservee(cy cycle) (int, bool) {
	rang := slices.Index(modele.Phases, m.phase.Valeur)
	d := m.phase.Depuis
	return rang, rang >= 0 && !d.Before(cy.debuts[0]) && d.Before(cy.fin)
}

// actualiser applique AD-2 : dans un cycle, la phase avance et ne recule pas.
// Appelé sous m.mu ; n'écrit que sur changement.
func (m *Moteur) actualiser(maintenant time.Time) (change bool) {
	if !m.horlogeSure() {
		return false
	}
	m.calculee = maintenant
	cy := m.cal.cycleDe(maintenant, m.reglages())
	rang := cy.atteinte(maintenant)
	if deja, ok := m.conservee(cy); ok && deja >= rang {
		return false
	}
	m.phase = etats.Valeur{Valeur: modele.Phases[rang], Depuis: cy.debuts[rang].UTC(), MisAJour: maintenant.UTC()}
	m.o.Depot.Modifier(func(c *etats.Contenu) { c.Phase = m.phase })
	m.o.Log.Info(m.phrasePhase(maintenant))
	return true
}

var libelles = map[string]string{
	modele.PhasePetitMatin: "Petit matin", modele.PhaseReveil: "Réveil", modele.PhaseJournee: "Journée",
	modele.PhaseSoiree: "Soirée", modele.PhaseNuit: "Nuit",
}

// phrasePhase donne la phase, et son heure prévue si la ligne arrive en retard.
func (m *Moteur) phrasePhase(maintenant time.Time) string {
	phrase := libelles[m.phase.Valeur]
	if maintenant.Sub(m.phase.Depuis) > time.Minute {
		phrase += " (prévue à " + m.phase.Depuis.In(m.cal.Fuseau).Format("15:04") + ")"
	}
	return phrase
}

// Choisir applique un mode ou le réglage Été (E03-REQ-14, 49). Redemander la
// valeur en cours ne change rien.
func (m *Moteur) Choisir(cle, valeur string) (modele.Statut, error) {
	if !slices.Contains(valeurs[cle], valeur) {
		return modele.Statut{}, ErrValeur
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	maintenant := m.o.Maintenant()
	// D'abord la phase due avec les réglages en cours : son heure prévue est
	// gardée.
	m.actualiser(maintenant)
	v := &m.mode
	if cle == CleEte {
		v = &m.ete
	}
	if v.Valeur != valeur {
		*v = etats.Valeur{Valeur: valeur, Depuis: maintenant.UTC(), MisAJour: maintenant.UTC()}
		m.o.Depot.Modifier(func(c *etats.Contenu) { c.Mode, c.Ete = m.mode, m.ete })
		if m.actualiser(maintenant) {
			// C'est le choix qui fait avancer la phase : elle date de lui.
			m.phase.Depuis = maintenant.UTC()
			m.o.Depot.Modifier(func(c *etats.Contenu) { c.Phase = m.phase })
		}
	}
	return m.reglage(cle), nil
}

func instant(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

// reglage : statut « mode » ou « ete » ; « depuis » est absent tant que rien
// n'a été choisi. Appelé sous m.mu.
func (m *Moteur) reglage(cle string) modele.Statut {
	nom, v := "Mode", m.mode
	if cle == CleEte {
		nom, v = "Été", m.ete
	}
	return modele.Statut{Cle: cle, Nom: nom, Valeur: v.Valeur, Depuis: instant(v.Depuis)}
}

// Reglages en cours : le mode et l'Été (E03 AD-19).
func (m *Moteur) Reglages() (mode, ete string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.mode.Valeur, m.ete.Valeur
}

// Statuts publiés : mode, Été, puis phase et phase suivante (E03-REQ-01, 08).
func (m *Moteur) Statuts() []modele.Statut {
	m.mu.Lock()
	defer m.mu.Unlock()
	maintenant := m.o.Maintenant()
	m.actualiser(maintenant)
	phase := modele.Statut{Cle: ClePhase, Nom: "Phase", Valeur: Inconnue}
	if m.sure {
		rang, quand := m.cal.cycleDe(maintenant, m.reglages()).suivante(slices.Index(modele.Phases, m.phase.Valeur))
		phase.Valeur, phase.Depuis, phase.MisAJour = m.phase.Valeur, instant(m.phase.Depuis), instant(m.calculee)
		phase.Prochaine = &modele.Prochaine{Valeur: modele.Phases[rang], PrevueLe: quand.UTC()}
	}
	return []modele.Statut{m.reglage(CleMode), m.reglage(CleEte), phase}
}

// AnneeEnCours dans le fuseau du calendrier.
func (m *Moteur) AnneeEnCours() int { return m.o.Maintenant().In(m.cal.Fuseau).Year() }
