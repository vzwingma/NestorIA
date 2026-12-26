package historique

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Limites d'une demande (AD-75) : la réponse reste sous les 100 ko de la
// liaison distante.
const (
	seriesMax     = 8
	seriesMaxFin  = 4 // avec un pas de 10 minutes sur une semaine
	pasFin        = "PT10M"
	periodeFine   = "semaine"
	jourDuPas     = "P1D"
	premiereAnnee = 2000
)

type periode struct {
	pas   string
	duree time.Duration
	debut func(j time.Time) time.Time
	fin   func(debut time.Time) time.Time
}

var periodes = map[string]periode{
	"jour": {pasFin, 10 * time.Minute, func(j time.Time) time.Time { return j },
		func(d time.Time) time.Time { return d.AddDate(0, 0, 1) }},
	"semaine": {"PT1H", time.Hour, func(j time.Time) time.Time { return j.AddDate(0, 0, -(int(j.Weekday())+6)%7) },
		func(d time.Time) time.Time { return d.AddDate(0, 0, 7) }},
	"mois": {"PT3H", 3 * time.Hour, func(j time.Time) time.Time { return j.AddDate(0, 0, 1-j.Day()) },
		func(d time.Time) time.Time { return d.AddDate(0, 1, 0) }},
	"annee": {jourDuPas, 0, func(j time.Time) time.Time { return j.AddDate(0, 0, 1-j.YearDay()) },
		func(d time.Time) time.Time { return d.AddDate(1, 0, 0) }},
}

func refus(motif, detail string) error { return &modele.RefusHistorique{Motif: motif, Detail: detail} }

// Lire résume une période (E05-REQ-37, 71). L'erreur est toujours un
// *modele.RefusHistorique.
func (s *Service) Lire(ctx context.Context, d modele.DemandeHistorique) (*modele.Historique, error) {
	maintenant := s.o.Horloge()
	h, bornes, fin, err := s.cadrer(d, maintenant)
	if err != nil {
		return nil, err
	}
	series, err := s.choisir(d)
	if err != nil {
		return nil, err
	}
	indisponible := refus(modele.HistoriqueInjoignable, "L'historique ne répond pas pour le moment.")
	if s.o.Base == nil {
		return nil, refus(modele.HistoriqueInjoignable, "L'historique n'est pas réglé sur ce hub.")
	}
	ctx, annuler := context.WithTimeout(ctx, lectureMax)
	defer annuler()
	select { // une seule lecture à la fois sur le Pi
	case s.lecture <- struct{}{}:
		defer func() { <-s.lecture }()
	case <-ctx.Done():
		return nil, indisponible
	}
	resumes := map[string]*resume{}
	noms := make([]string, len(series))
	for i, c := range series {
		noms[i] = c.nom
		resumes[c.nom] = nouveauResume(bornes, fin)
	}
	err = s.o.Base.Lire(ctx, noms, h.De.Add(-validite), fin, func(p Point) {
		if r := resumes[p.Serie]; r != nil {
			r.ajouter(p)
		}
	})
	for _, c := range series {
		if err != nil {
			break
		}
		var premiere time.Time
		if premiere, err = s.o.Base.Premiere(ctx, c.nom); err == nil {
			h.Series = append(h.Series, resumes[c.nom].rendre(c, premiere, d.Pas == ""))
		}
	}
	if err != nil {
		if !errors.Is(ctx.Err(), context.Canceled) {
			s.o.Log.Warn("historique : lecture impossible", "erreur", err)
		}
		return nil, indisponible
	}
	return h, nil
}

// cadrer contrôle la période et la découpe. bornes : les débuts d'intervalle,
// puis la fin du dernier ; fin : ce qui est connu s'arrête à maintenant.
func (s *Service) cadrer(d modele.DemandeHistorique, maintenant time.Time) (*modele.Historique, []time.Time, time.Time, error) {
	invalide := func(detail string) (*modele.Historique, []time.Time, time.Time, error) {
		return nil, nil, time.Time{}, refus(modele.HistoriqueInvalide, detail)
	}
	p, connue := periodes[d.Periode]
	if !connue {
		return invalide("« periode » attend jour, semaine, mois ou annee.")
	}
	jour, err := time.ParseInLocation(time.DateOnly, d.Date, s.o.Fuseau)
	if err != nil || jour.Year() < premiereAnnee {
		return invalide("« date » attend un jour, sous la forme AAAA-MM-JJ.")
	}
	if jour.After(maintenant) {
		return invalide("« date » est dans le futur.")
	}
	if d.Pas != "" {
		if d.Pas != pasFin || d.Periode != periodeFine {
			return invalide("« pas » n'admet que PT10M, avec la période semaine.")
		}
		p.pas, p.duree = pasFin, 10*time.Minute
	}
	de := p.debut(jour)
	a := p.fin(de)
	h := &modele.Historique{Periode: d.Periode, De: de.UTC(), A: a.UTC(), Pas: p.pas, Debuts: []time.Time{}, Series: []modele.SerieResume{}}
	var bornes []time.Time
	derniere := a
	// Les intervalles se comptent depuis minuit : un jour de changement
	// d'heure a 23 ou 25 heures.
	for j := de; j.Before(a) && derniere.Equal(a); j = j.AddDate(0, 0, 1) {
		demain := j.AddDate(0, 0, 1)
		pas := p.duree
		if pas == 0 {
			pas = demain.Sub(j)
		}
		for t := j; t.Before(demain); t = t.Add(pas) {
			if t.After(maintenant) {
				derniere = t
				break
			}
			bornes = append(bornes, t)
			h.Debuts = append(h.Debuts, t.UTC())
		}
	}
	fin := a
	if maintenant.Before(a) {
		fin = maintenant
	}
	return h, append(bornes, derniere), fin, nil
}

// choisir contrôle les séries demandées et le droit de les lire (E05-REQ-72).
func (s *Service) choisir(d modele.DemandeHistorique) ([]*serie, error) {
	noms := normaliserSeries(d.Series)
	limite := seriesMax
	if d.Pas != "" {
		limite = seriesMaxFin
	}
	if len(noms) == 0 || len(noms) > limite || slices.Contains(noms, "") {
		if d.Pas != "" {
			return nil, refus(modele.HistoriqueInvalide, "« series » attend 1 à 4 séries avec ce pas, séparées par des virgules.")
		}
		return nil, refus(modele.HistoriqueInvalide, "« series » attend 1 à 8 séries, séparées par des virgules.")
	}
	out := make([]*serie, 0, len(noms))
	for _, n := range noms {
		if strings.HasPrefix(n, modele.MesurePi+".") && !d.Role.Suffit(modele.Administrateur) {
			return nil, refus(modele.HistoriqueInterdit, "Votre profil ne permet pas de lire les mesures techniques.")
		}
		c := s.parNom[n]
		if c == nil {
			return nil, refus(modele.SerieInconnue, "Une des séries n'existe pas dans la configuration.")
		}
		out = append(out, c)
	}
	return out, nil
}

// resume d'une série : un point vaut jusqu'au suivant, 2 heures au plus
// (AD-73). Les points arrivent dans l'ordre.
type resume struct {
	bornes []time.Time
	fin    time.Time // rien n'est connu au-delà
	cases  []tranche
	i      int // première case qui peut encore changer
	avant  Point
	vu     bool
}

// tranche : ce qui est connu d'un intervalle.
type tranche struct {
	somme    float64 // valeur × secondes
	duree    float64 // secondes connues
	min, max float64
	passages int
}

func nouveauResume(bornes []time.Time, fin time.Time) *resume {
	r := &resume{bornes: bornes, fin: fin, cases: make([]tranche, len(bornes)-1)}
	for i := range r.cases {
		r.cases[i].min, r.cases[i].max = math.Inf(1), math.Inf(-1)
	}
	return r
}

func (r *resume) ajouter(p Point) {
	if r.vu {
		if !p.Heure.After(r.avant.Heure) {
			return
		}
		jusque := r.etendre(p.Heure)
		if r.avant.Valeur == 0 && p.Valeur == 1 && jusque.Equal(p.Heure) {
			r.passer(p.Heure)
		}
	}
	r.avant, r.vu = p, true
}

// etendre compte la dernière valeur jusqu'au point suivant, ou jusqu'à la fin
// de sa validité ; elle rend l'heure atteinte.
func (r *resume) etendre(suivant time.Time) time.Time {
	jusque := suivant
	if limite := r.avant.Heure.Add(validite); limite.Before(jusque) {
		jusque = limite
	}
	v := r.avant.Valeur
	if math.IsNaN(v) {
		return time.Time{}
	}
	for i := r.i; i < len(r.cases); i++ {
		debut, fin := r.bornes[i], r.bornes[i+1]
		if !fin.After(r.avant.Heure) {
			r.i = i + 1
			continue
		}
		if !debut.Before(jusque) {
			break
		}
		de, a := debut, fin
		if r.avant.Heure.After(de) {
			de = r.avant.Heure
		}
		if jusque.Before(a) {
			a = jusque
		}
		if r.fin.Before(a) {
			a = r.fin
		}
		if s := a.Sub(de).Seconds(); s > 0 {
			c := &r.cases[i]
			c.somme += v * s
			c.duree += s
			c.min, c.max = min(c.min, v), max(c.max, v)
		}
	}
	return jusque
}

func (r *resume) passer(t time.Time) {
	for i := r.i; i < len(r.cases); i++ {
		if !t.Before(r.bornes[i]) && t.Before(r.bornes[i+1]) {
			r.cases[i].passages++
			return
		}
	}
}

func (r *resume) rendre(c *serie, premiere time.Time, bornesUtiles bool) modele.SerieResume {
	if r.vu {
		r.etendre(r.fin)
	}
	out := modele.SerieResume{Serie: c.nom, Unite: c.unite, Moy: make([]*float64, len(r.cases))}
	if !premiere.IsZero() {
		t := premiere.UTC()
		out.Premiere = &t
	}
	if bornesUtiles {
		out.Min, out.Max = make([]*float64, len(r.cases)), make([]*float64, len(r.cases))
	}
	if c.passages() {
		out.Nombre = make([]*int, len(r.cases))
	}
	precision := 100.0
	if c.unite == proportion {
		precision = 10000 // une minute dans une journée se voit encore
	}
	arrondi := func(v float64) *float64 { v = math.Round(v*precision) / precision; return &v }
	for i, t := range r.cases {
		if t.duree == 0 {
			continue
		}
		out.Moy[i] = arrondi(t.somme / t.duree)
		if bornesUtiles {
			out.Min[i], out.Max[i] = arrondi(t.min), arrondi(t.max)
		}
		if out.Nombre != nil {
			n := t.passages
			out.Nombre[i] = &n
		}
	}
	return out
}
