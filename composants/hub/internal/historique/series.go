package historique

import (
	"math"
	"slices"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Ce qui est gardé (AD-72, AD-73).
const (
	cadence    = 5 * time.Minute  // température, humidité, Raspberry Pi
	repetition = time.Hour        // valeur qui ne change pas
	validite   = 2 * time.Hour    // d'un point, à la lecture
	silence    = 3 * time.Hour    // capteur de climat muet
	repos      = 10 * time.Second // volet arrêté (E02 AD-7)
)

// Unités d'une série.
const (
	celsius    = "celsius"
	pourcent   = "pourcent"
	proportion = "proportion"
)

var unites = map[modele.Capacite]string{
	modele.Temperature: celsius, modele.Consigne: celsius,
	modele.Humidite: pourcent, modele.Niveau: pourcent, modele.Position: pourcent,
	modele.Marche: proportion, modele.Ouvert: proportion,
}

// Séries du Raspberry Pi, réservées à l'administrateur (AD-70).
const (
	piTemperature = modele.MesurePi + ".temperatureC"
	piProcesseur  = modele.MesurePi + ".processeurPct"
	piMemoire     = modele.MesurePi + ".memoirePct"
	piDisque      = modele.MesurePi + ".disquePct"
)

// serie suivie, et le dernier point gardé.
type serie struct {
	nom, unite string
	equipement string // vide : Raspberry Pi
	typ        modele.Type
	capacite   modele.Capacite
	// lente : un point toutes les 5 minutes au plus.
	lente bool

	dernier float64
	le      time.Time // zéro : aucun point depuis le démarrage

	// Volet seulement : valeur en cours et heure où elle est apparue.
	vue   float64
	vueLe time.Time
}

// seriesDe liste les séries de la maison : les capacités qui sont des nombres
// ou des booléens, puis le Raspberry Pi.
func seriesDe(equipements []modele.Equipement) []serie {
	var out []serie
	for _, e := range equipements {
		for _, c := range e.Capacites {
			unite, suivie := unites[c]
			if !suivie {
				continue
			}
			out = append(out, serie{
				nom: e.ID + "." + string(c), unite: unite, equipement: e.ID, typ: e.Type, capacite: c,
				lente: c == modele.Temperature || c == modele.Humidite,
			})
		}
	}
	return append(out,
		serie{nom: piTemperature, unite: celsius, lente: true},
		serie{nom: piProcesseur, unite: pourcent, lente: true},
		serie{nom: piMemoire, unite: pourcent, lente: true},
		serie{nom: piDisque, unite: pourcent, lente: true},
	)
}

func champsPi(p *modele.MesuresPi) map[string]float64 {
	out := map[string]float64{}
	if p == nil {
		return out
	}
	if p.TemperatureC != nil {
		out[piTemperature] = *p.TemperatureC
	}
	for nom, v := range map[string]*int{piProcesseur: p.ProcesseurPct, piMemoire: p.MemoirePct, piDisque: p.DisquePct} {
		if v != nil {
			out[nom] = float64(*v)
		}
	}
	return out
}

// valeur de la série dans cet état ; Inconnue pour un équipement injoignable ou
// un capteur de climat muet (AD-73). connue est faux quand il n'y a rien à
// relever : équipement pas encore lu, ou volet en route.
func (c *serie) valeur(i modele.Instantane, maintenant time.Time) (v float64, connue bool) {
	if i.Disponibilite == modele.Injoignable {
		return Inconnue, true
	}
	if i.Disponibilite != modele.Disponible || i.Mouvement != nil {
		return 0, false
	}
	if c.typ == modele.CapteurClimat && maintenant.Sub(i.MisAJour) >= silence {
		return Inconnue, true
	}
	return nombre(i.Etat[c.capacite])
}

func nombre(v any) (float64, bool) {
	switch n := v.(type) {
	case bool:
		if n {
			return 1, true
		}
		return 0, true
	case int:
		return float64(n), true
	case float64:
		return n, !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	return 0, false
}

// arrete dit si la valeur d'un volet a fini de bouger : commandé au mur ou à la
// télécommande, il passe par des positions que personne n'a choisies (AD-72).
func (c *serie) arrete(v float64, maintenant time.Time) bool {
	if c.typ != modele.Volet || math.IsNaN(v) {
		return true
	}
	if c.vueLe.IsZero() || v != c.vue || maintenant.Before(c.vueLe) {
		c.vue, c.vueLe = v, maintenant
	}
	return maintenant.Sub(c.vueLe) >= repos
}

// garder dit si cette valeur fait un point, et la retient.
func (c *serie) garder(v float64, maintenant time.Time) bool {
	inconnue, avant := math.IsNaN(v), math.IsNaN(c.dernier)
	ecoule := maintenant.Sub(c.le)
	switch {
	case c.le.IsZero(): // le point d'avant le démarrage ne doit pas se prolonger
	case inconnue || avant:
		if inconnue && avant {
			return false
		}
	case ecoule >= repetition || ecoule < 0:
	case v == c.dernier || (c.lente && ecoule < cadence):
		return false
	}
	c.dernier, c.le = v, maintenant
	return true
}

// passages : la série compte des ouvertures ou des allumages.
func (c *serie) passages() bool {
	return slices.Contains([]modele.Capacite{modele.Marche, modele.Ouvert}, c.capacite)
}
