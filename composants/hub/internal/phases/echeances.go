package phases

// Instants des déclencheurs de scénarios (E03 AD-10) : ce paquet est le seul à
// calculer des heures locales et solaires.

import (
	"slices"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Phase en cours ; sure est faux tant que l'horloge n'a pas été synchronisée
// (AD-16).
func (m *Moteur) Phase() (phase string, sure bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actualiser(m.o.Maintenant())
	if !m.sure {
		return Inconnue, false
	}
	return m.phase.Valeur, true
}

// Cycle : les cinq phases du cycle en cours et leur heure prévue, avec le mode
// et l'Été du moment ; vide tant que la phase est inconnue (E03-REQ-57).
func (m *Moteur) Cycle() []modele.PhaseDuCycle {
	m.mu.Lock()
	defer m.mu.Unlock()
	maintenant := m.o.Maintenant()
	m.actualiser(maintenant)
	if !m.sure {
		return []modele.PhaseDuCycle{}
	}
	cy := m.cal.cycleDe(maintenant, m.reglages())
	out := make([]modele.PhaseDuCycle, len(cy.debuts))
	for i, d := range cy.debuts {
		out[i] = modele.PhaseDuCycle{Valeur: modele.Phases[i], Debut: d.UTC()}
	}
	return out
}

// Echeances renvoie, dans l'ordre, les instants du déclencheur dans ]de, a].
// Aucun sans heure sûre ; un déclencheur de présence n'en a pas.
func (m *Moteur) Echeances(d modele.Declencheur, de, a time.Time) []time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actualiser(m.o.Maintenant())
	if !m.sure || d.Presence != "" || d.Bouton != "" {
		return nil
	}
	var out []time.Time
	an, mois, j := de.In(m.cal.Fuseau).Date()
	// La veille comprise : une échéance après minuit appartient à sa date, une
	// phase ou un lever peuvent déborder.
	for jour := time.Date(an, mois, j-1, 12, 0, 0, 0, m.cal.Fuseau); !jour.After(a.Add(24 * time.Hour)); jour = jour.AddDate(0, 0, 1) {
		t := m.echeanceDuJour(d, jour)
		if t.After(de) && !t.After(a) {
			out = append(out, t.UTC())
		}
	}
	slices.SortFunc(out, time.Time.Compare)
	return out
}

// echeanceDuJour : instant du déclencheur pour la date de « jour » (midi).
func (m *Moteur) echeanceDuJour(d modele.Declencheur, jour time.Time) time.Time {
	switch {
	case d.Heure != "":
		return m.cal.a(jour, d.Minute)
	case d.Lever != nil:
		return m.cal.lever(jour, *d.Lever)
	}
	rang := slices.Index(modele.Phases, d.Phase)
	cy := m.cal.cycleDe(jour, m.reglages())
	// La phase en cours a commencé à son heure publiée, qu'un choix de mode
	// peut avoir avancée.
	if depuis := m.phase.Depuis; m.phase.Valeur == d.Phase && !depuis.Before(cy.debuts[0]) && depuis.Before(cy.fin) {
		return depuis
	}
	return cy.debuts[rang]
}

// Avant indique si l'heure h n'est pas encore passée dans le cycle qui contient
// t, d'un Petit matin au suivant.
func (m *Moteur) Avant(h modele.Heure, t time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	cy := m.cal.cycleDe(t, m.reglages())
	limite := m.cal.a(cy.debuts[0], h)
	if limite.Before(cy.debuts[0]) {
		limite = m.cal.a(cy.debuts[0].AddDate(0, 0, 1), h)
	}
	return t.Before(limite)
}

// lever du soleil d'une date, décalé comme le coucher (AD-4).
func (c calendrier) lever(jour time.Time, l modele.Lever) time.Time {
	a, m, j := jour.Date()
	hiver, ete := float64(l.Hiver), float64(l.Ete)
	decalage := time.Duration((hiver + (ete-hiver)*partDeLEte(c.position, a, m, j)) * float64(time.Minute))
	return leverSoleil(c.position, a, m, j).Add(decalage).Round(time.Minute).In(c.Fuseau)
}
