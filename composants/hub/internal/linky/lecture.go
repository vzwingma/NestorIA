package linky

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	lectureMax    = 6 * time.Second
	premiereAnnee = 2000

	parJour    = "jour"
	parSemaine = "semaine"
	parMois    = "mois"
	parAnnee   = "annee"
)

func refus(motif, detail string) error { return &modele.RefusHistorique{Motif: motif, Detail: detail} }

// Lire additionne une période (E08-REQ-05, 06). L'erreur est toujours un
// *modele.RefusHistorique.
func (s *Service) Lire(ctx context.Context, periode, date string) (*modele.Energie, error) {
	maintenant := s.o.Horloge().In(s.o.Fuseau)
	jour, err := time.ParseInLocation(time.DateOnly, date, s.o.Fuseau)
	switch {
	case err != nil || jour.Year() < premiereAnnee:
		return nil, refus(modele.HistoriqueInvalide, "« date » attend un jour, sous la forme AAAA-MM-JJ.")
	case jour.After(maintenant):
		return nil, refus(modele.HistoriqueInvalide, "« date » est dans le futur.")
	}
	l, connue := decouper(periode, jour, maintenant)
	if !connue {
		return nil, refus(modele.HistoriqueInvalide, "« periode » attend jour, semaine, mois ou annee.")
	}
	if s.o.Base == nil {
		return nil, refus(modele.HistoriqueInjoignable, "L'historique n'est pas réglé sur ce hub.")
	}
	ctx, annuler := context.WithTimeout(ctx, lectureMax)
	defer annuler()
	indisponible := refus(modele.HistoriqueInjoignable, "L'historique ne répond pas pour le moment.")
	select {
	case s.lecture <- struct{}{}:
		defer func() { <-s.lecture }()
	case <-ctx.Done():
		return nil, indisponible
	}
	jours, err := s.o.Base.Lire(ctx, l.de.Format(time.DateOnly), l.a.Format(time.DateOnly), periode == parJour)
	var b Bornes
	if err == nil {
		b, err = s.o.Base.Bornes(ctx)
	}
	if err != nil {
		if !errors.Is(ctx.Err(), context.Canceled) {
			s.o.Log.Warn("consommation : lecture impossible", "erreur", err)
		}
		return nil, indisponible
	}
	e := l.additionner(jours, s.o.Tarifs)
	e.Premiere, e.Derniere, e.DetailDepuis = ouNil(b.Premiere), ouNil(b.Derniere), ouNil(b.DetailDepuis)
	return e, nil
}

func ouNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// decoupe : une période et ses intervalles, à l'heure de la maison.
type decoupe struct {
	periode, pas string
	de, a        time.Time
	debuts       []time.Time // jusqu'à maintenant
	finis        []time.Time // jours finis : aujourd'hui n'est jamais connu
}

func decouper(periode string, jour, maintenant time.Time) (*decoupe, bool) {
	d := &decoupe{periode: periode, pas: "P1D"}
	suivant := func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	switch periode {
	case parJour:
		d.pas, d.de, d.a = "PT1H", jour, jour.AddDate(0, 0, 1)
		suivant = func(t time.Time) time.Time { return t.Add(time.Hour) }
	case parSemaine:
		d.de = jour.AddDate(0, 0, -(int(jour.Weekday())+6)%7)
		d.a = d.de.AddDate(0, 0, 7)
	case parMois:
		d.de = jour.AddDate(0, 0, 1-jour.Day())
		d.a = d.de.AddDate(0, 1, 0)
	case parAnnee:
		d.pas, d.de = "P1M", jour.AddDate(0, 0, 1-jour.YearDay())
		d.a = d.de.AddDate(1, 0, 0)
		suivant = func(t time.Time) time.Time { return t.AddDate(0, 1, 0) }
	default:
		return nil, false
	}
	for t := d.de; t.Before(d.a) && !t.After(maintenant); t = suivant(t) {
		d.debuts = append(d.debuts, t)
	}
	for t := d.de; t.Before(d.a); t = t.AddDate(0, 0, 1) {
		if t.AddDate(0, 0, 1).After(maintenant) {
			break
		}
		d.finis = append(d.finis, t)
	}
	return d, true
}

// somme d'énergie et de coût ; sansTarif : un jour connu n'a pas de prix, la
// somme en euros passerait pour le coût du tout.
type somme struct {
	connue, sansTarif bool
	wh, eur           float64
}

func (s *somme) ajouter(wh float64, t *modele.Tarif) {
	s.connue = true
	s.wh += wh
	if t == nil {
		s.sansTarif = true
		return
	}
	s.eur += wh / 1000 * t.KwhEur
}

func (s *somme) rendre(precision float64) (*int, *float64) {
	if !s.connue {
		return nil, nil
	}
	wh := int(math.Round(s.wh))
	if s.sansTarif {
		return &wh, nil
	}
	return &wh, arrondi(s.eur, precision)
}

func arrondi(v, precision float64) *float64 {
	v = math.Round(v*precision) / precision
	return &v
}

const (
	auCentime  = 100
	auDixieme  = 10000 // de millième : une heure coûte quelques centimes
	whParQuart = 0.25
)

func (d *decoupe) additionner(jours []Jour, tarifs []modele.Tarif) *modele.Energie {
	intervalles := make([]somme, len(d.debuts))
	var total somme
	e := &modele.Energie{Periode: d.periode, De: d.de.UTC(), A: d.a.UTC(), Pas: d.pas,
		Debuts: make([]time.Time, len(d.debuts)), Wh: make([]*int, len(d.debuts)), Eur: make([]*float64, len(d.debuts))}
	for _, j := range jours {
		tarif := tarifDu(tarifs, j.Date)
		if d.periode == parJour {
			for i, w := range j.W {
				if h := i / 4; w != nil && h < len(intervalles) {
					intervalles[h].ajouter(float64(*w)*whParQuart, tarif)
				}
			}
		}
		if j.Wh == nil {
			continue
		}
		e.Total.JoursConnus++
		total.ajouter(float64(*j.Wh), tarif)
		if i := d.rang(j.Date); d.periode != parJour && i >= 0 {
			intervalles[i].ajouter(float64(*j.Wh), tarif)
		}
	}
	for i := range intervalles {
		e.Debuts[i] = d.debuts[i].UTC()
		e.Wh[i], e.Eur[i] = intervalles[i].rendre(auDixieme)
	}
	e.Total.Wh, e.Total.Eur = total.rendre(auCentime)
	e.Total.Jours = len(d.finis)
	if d.periode == parMois || d.periode == parAnnee {
		e.Total.AbonnementEur = abonnement(d.finis, tarifs)
	}
	return e
}

// rang de l'intervalle d'un jour ; -1 s'il n'est pas commencé.
func (d *decoupe) rang(date string) int {
	rang := -1
	for i, t := range d.debuts {
		if t.Format(time.DateOnly) <= date {
			rang = i
		}
	}
	return rang
}

// tarifDu jour ; nil avant le premier.
func tarifDu(tarifs []modele.Tarif, date string) *modele.Tarif {
	var t *modele.Tarif
	for i := range tarifs {
		if tarifs[i].Depuis <= date {
			t = &tarifs[i]
		}
	}
	return t
}

// abonnement des jours finis, au prorata de l'année ; nil s'il manque pour l'un
// d'eux.
func abonnement(jours []time.Time, tarifs []modele.Tarif) *float64 {
	total := 0.0
	for _, j := range jours {
		t := tarifDu(tarifs, j.Format(time.DateOnly))
		if t == nil || t.AbonnementAnEur == nil {
			return nil
		}
		total += *t.AbonnementAnEur / float64(time.Date(j.Year(), time.December, 31, 0, 0, 0, 0, time.UTC).YearDay())
	}
	if len(jours) == 0 {
		return nil
	}
	return arrondi(total, auCentime)
}
