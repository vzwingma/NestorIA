package phases

// Calcul de la phase (E03 AD-1, AD-2) : il remplace la pose de la phase par
// chaque scène (Scene_*.lua, Device_Label_Scene_Phase.lua).

import (
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// avantNuit : la Soirée commence au plus tard ce délai avant la Nuit.
const avantNuit = 15 * time.Minute

// reglages qui déplacent des horaires.
type reglages struct{ vacances, ete bool }

// cycle va d'un Petit matin au suivant.
type cycle struct {
	debuts [5]time.Time // heure prévue de chaque phase, dans l'ordre
	fin    time.Time    // Petit matin suivant
}

type calendrier struct {
	modele.Calendrier
	position Position
}

// a place une heure locale sur la date d'un jour.
func (c calendrier) a(jour time.Time, h modele.Heure) time.Time {
	a, m, j := jour.Date()
	return time.Date(a, m, j, int(h)/60, int(h)%60, 0, 0, c.Fuseau)
}

func (c calendrier) duJour(jour time.Time, h modele.Horaire) time.Time {
	if deRepos(jour) {
		return c.a(jour, h.Repos)
	}
	return c.a(jour, h.Ouvre)
}

func (c calendrier) journee(jour time.Time, r reglages) time.Time {
	t := c.duJour(jour, c.Journee)
	for _, plusTard := range []struct {
		actif bool
		h     modele.Heure
	}{{r.vacances, c.JourneeVacances}, {r.ete, c.JourneeEte}} {
		if v := c.a(jour, plusTard.h); plusTard.actif && v.After(t) {
			t = v
		}
	}
	return t
}

// soiree : coucher du soleil plus un décalage qui suit la durée du jour.
func (c calendrier) soiree(jour time.Time) time.Time {
	a, m, j := jour.Date()
	decalage := c.CoucherHiver + time.Duration(float64(c.CoucherEte-c.CoucherHiver)*partDeLEte(c.position, a, m, j))
	t := coucher(c.position, a, m, j).Add(decalage).Round(time.Minute).In(c.Fuseau)
	if limite := c.duJour(jour, c.Nuit).Add(-avantNuit); t.After(limite) {
		return limite
	}
	return t
}

// cycleDe renvoie le cycle qui contient l'instant t.
func (c calendrier) cycleDe(t time.Time, r reglages) cycle {
	local := t.In(c.Fuseau)
	a, m, j := local.Date()
	jour := time.Date(a, m, j, 12, 0, 0, 0, c.Fuseau)
	if t.Before(c.duJour(jour, c.PetitMatin)) {
		jour = jour.AddDate(0, 0, -1)
	}
	return cycle{
		debuts: [5]time.Time{
			c.duJour(jour, c.PetitMatin), c.duJour(jour, c.Reveil), c.journee(jour, r),
			c.soiree(jour), c.duJour(jour, c.Nuit),
		},
		fin: c.duJour(jour.AddDate(0, 0, 1), c.PetitMatin),
	}
}

// atteinte renvoie le rang de la phase la plus avancée dont l'heure est passée.
func (cy cycle) atteinte(t time.Time) int {
	rang := 0
	for i, d := range cy.debuts {
		if !d.After(t) {
			rang = i
		}
	}
	return rang
}

// suivante renvoie la phase qui suivra celle de rang donné, et son heure : la
// plus proche des phases plus avancées, sinon le Petit matin suivant.
func (cy cycle) suivante(rang int) (int, time.Time) {
	suivant, quand := 0, cy.fin
	for i := rang + 1; i < len(cy.debuts); i++ {
		if !cy.debuts[i].After(quand) {
			suivant, quand = i, cy.debuts[i]
		}
	}
	return suivant, quand
}
