package linky

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"math/big"
	"os"
	"slices"
	"time"
)

// Fichier du carnet : les requêtes du jour et l'avancement de la reprise.
const Fichier = "linky.json"

// Les trois requêtes d'une journée, une de chaque au plus (AD-2).
const (
	releve  = "releve"  // les 7 derniers jours
	reprise = "reprise" // le même relevé, 3 heures après un échec
	lot     = "lot"     // le passé ou un trou, après un relevé réussi
)

// Heure du relevé, en minutes depuis minuit : tirée entre 8 h 30 et 10 h, hors
// des heures rondes (AD-1).
const (
	heureMin   = 8*60 + 31
	heureMax   = 9*60 + 59
	heureRonde = 9 * 60
)

// carnet survit aux redémarrages : c'est lui qui tient la limite de Conso API.
type carnet struct {
	Heure    int      `json:"heure"`
	Jour     string   `json:"jour"`
	Envoyees []string `json:"envoyees"`
	// RepriseLe : reprise prévue ; écrite avant l'envoi du relevé, effacée s'il
	// réussit.
	RepriseLe *time.Time `json:"repriseLe,omitempty"`
	Reussi    bool       `json:"reussi"` // le relevé du jour est rangé
	Refuse    bool       `json:"refuse"` // jeton refusé à la dernière réponse qui le dit
	// Dernier jour complet, jour où il est arrivé, et heure du dernier rangement.
	Dernier  string     `json:"dernier,omitempty"`
	ArriveLe string     `json:"arriveLe"`
	RangeLe  *time.Time `json:"rangeLe,omitempty"`
	// Suite : tous les jours d'avant sont complets, ou notés dans Trous.
	Suite string `json:"suite,omitempty"`
	// Trous à relire, bornes de fin exclues, puis le passé (AD-3).
	Trous []trou `json:"trous,omitempty"`
	Passe passe  `json:"passe"`
}

type trou struct {
	De string `json:"de"`
	A  string `json:"a"`
	// Total : le détail n'est pas venu en entier, reste à lire les totaux.
	Total bool `json:"total,omitempty"`
}

// passe : tout est repris à partir de Avant ; Taille en jours du prochain lot.
type passe struct {
	Avant  string `json:"avant,omitempty"`
	Taille int    `json:"taille,omitempty"`
	Fini   bool   `json:"fini"`
}

// lireCarnet rend nil si le fichier manque ou ne se lit pas.
func lireCarnet(chemin string) (*carnet, error) {
	data, err := os.ReadFile(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	c := &carnet{}
	if err != nil || json.Unmarshal(data, c) != nil || !c.valide() {
		return nil, errors.New("carnet illisible")
	}
	return c, nil
}

func (c *carnet) valide() bool {
	dates := []string{c.Jour, c.ArriveLe}
	for _, t := range c.Trous {
		dates = append(dates, t.De, t.A)
	}
	for _, d := range []string{c.Dernier, c.Suite, c.Passe.Avant} {
		if d != "" {
			dates = append(dates, d)
		}
	}
	return c.Heure >= heureMin && c.Heure <= heureMax && !slices.ContainsFunc(dates, func(d string) bool {
		_, err := time.Parse(time.DateOnly, d)
		return err != nil
	})
}

// nouveauCarnet compte la journée comme épuisée : rien ne dit ce qui est déjà
// parti, de Domoticz ou d'un carnet perdu. Le premier relevé est pour demain.
func nouveauCarnet(aujourdhui string) (*carnet, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(heureMax-heureMin))
	if err != nil {
		return nil, err
	}
	heure := heureMin + int(n.Int64())
	if heure >= heureRonde {
		heure++
	}
	return &carnet{Heure: heure, Jour: aujourdhui, ArriveLe: aujourdhui, Envoyees: []string{releve, reprise, lot}}, nil
}

func (c *carnet) copie() *carnet {
	n := *c
	n.Envoyees, n.Trous = slices.Clone(c.Envoyees), slices.Clone(c.Trous)
	return &n
}

func (c *carnet) envoyee(requete string) bool { return slices.Contains(c.Envoyees, requete) }

// prevu : heure du relevé d'un jour donné par son minuit.
func (c *carnet) prevu(minuit time.Time) time.Time {
	return time.Date(minuit.Year(), minuit.Month(), minuit.Day(), c.Heure/60, c.Heure%60, 0, 0, minuit.Location())
}

// prochaine requête à envoyer ; vide s'il n'y en a pas.
func (c *carnet) prochaine(maintenant, minuit time.Time) string {
	switch {
	case !c.envoyee(releve):
		if !maintenant.Before(c.prevu(minuit)) {
			return releve
		}
	case c.RepriseLe != nil:
		if !c.envoyee(reprise) && !maintenant.Before(*c.RepriseLe) {
			return reprise
		}
	case c.Reussi && !c.envoyee(lot) && (len(c.Trous) > 0 || !c.Passe.Fini):
		return lot
	}
	return ""
}
