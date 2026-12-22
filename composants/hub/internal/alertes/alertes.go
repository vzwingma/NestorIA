// Package alertes tient les alertes du hub : une seule par condition (type et
// cible), ouverte puis résolue (E01-REQ-24, AD-28). La story 4 en ajoutera.
package alertes

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Types d'alerte de la story 3.
const (
	InternetCoupe          = "internet_coupe"
	FreeboxMuette          = "freebox_muette"
	FreeboxNonAutorisee    = "freebox_non_autorisee"
	HorlogeNonSynchronisee = "horloge_non_synchronisee"
	// Story 4 (AD-33).
	EquipementMuet        = "equipement_muet"
	EquipementInjoignable = "equipement_injoignable"
	PileFaible            = "pile_faible"
	LienFaible            = "lien_faible"
	PasserelleMuette      = "passerelle_muette"
	// Story 4, lot 2 (AD-35, AD-36).
	PiMemoire      = "pi_memoire"
	PiProcesseur   = "pi_processeur"
	PiTemperature  = "pi_temperature"
	PiDisque       = "pi_disque"
	NasInjoignable = "nas_injoignable"
	// E05 (AD-11).
	AccesDistantCoupe = "acces_distant_coupe"
	SauvegardeEnEchec = "sauvegarde_en_echec" // story 4, lot 3 (AD-37)
	// E02 (AD-10) : remplace passerelle_muette pour la box Tydom.
	TydomNonAutorisee = "tydom_non_autorisee"
	GenreEquipement   = "equipement"
	GenreMesure       = "mesure"
	Ouverte           = "ouverte"
	Resolue           = "resolue"
	resoluesGardees   = 200
)

// Cible d'une alerte ; absente si l'alerte concerne le hub.
type Cible struct {
	Genre string `json:"genre"`
	ID    string `json:"id"`
}

// Alerte signalée par le hub.
type Alerte struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Cible     *Cible     `json:"cible,omitempty"`
	Etat      string     `json:"etat"`
	Message   string     `json:"message"`
	OuverteLe time.Time  `json:"ouverteLe"`
	ResolueLe *time.Time `json:"resolueLe,omitempty"`
}

// Registre des alertes. changement est appelé après chaque ouverture ou
// résolution, hors verrou.
type Registre struct {
	mu         sync.Mutex
	alertes    []Alerte // de la plus ancienne à la plus récente
	changement func()
	maintenant func() time.Time
}

// Nouveau reprend les alertes conservées (AD-27).
func Nouveau(conservees []Alerte) *Registre {
	return &Registre{alertes: append([]Alerte(nil), conservees...), maintenant: time.Now}
}

// AChaqueChangement fixe la fonction appelée après un changement.
func (r *Registre) AChaqueChangement(f func()) { r.changement = f }

func meme(a Alerte, typ string, c *Cible) bool {
	if a.Type != typ || (a.Cible == nil) != (c == nil) {
		return false
	}
	return c == nil || *a.Cible == *c
}

// EstOuverte dit si la condition a une alerte ouverte.
func (r *Registre) EstOuverte(typ string, c *Cible) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.alertes {
		if a.Etat == Ouverte && meme(a, typ, c) {
			return true
		}
	}
	return false
}

// Ouvrir signale une condition ; sans effet si son alerte est déjà ouverte.
func (r *Registre) Ouvrir(typ string, c *Cible, message string) {
	r.mu.Lock()
	for _, a := range r.alertes {
		if a.Etat == Ouverte && meme(a, typ, c) {
			r.mu.Unlock()
			return
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	r.alertes = append(r.alertes, Alerte{ID: id.String(), Type: typ, Cible: c, Etat: Ouverte, Message: message, OuverteLe: r.maintenant().UTC()})
	r.mu.Unlock()
	r.notifier()
}

// Resoudre passe à résolue l'alerte ouverte de la condition, s'il y en a une.
func (r *Registre) Resoudre(typ string, c *Cible) {
	r.mu.Lock()
	trouvee := false
	for i := range r.alertes {
		if r.alertes[i].Etat == Ouverte && meme(r.alertes[i], typ, c) {
			t := r.maintenant().UTC()
			r.alertes[i].Etat, r.alertes[i].ResolueLe, trouvee = Resolue, &t, true
		}
	}
	if trouvee {
		r.elaguer()
	}
	r.mu.Unlock()
	if trouvee {
		r.notifier()
	}
}

// elaguer garde les alertes ouvertes et les 200 dernières résolues.
func (r *Registre) elaguer() {
	n := 0
	for _, a := range r.alertes {
		if a.Etat == Resolue {
			n++
		}
	}
	gardees := r.alertes[:0]
	for _, a := range r.alertes {
		if a.Etat == Resolue && n > resoluesGardees {
			n--
			continue
		}
		gardees = append(gardees, a)
	}
	r.alertes = gardees
}

func (r *Registre) notifier() {
	if r.changement != nil {
		r.changement()
	}
}

// Conserver renvoie une copie dans l'ordre d'ouverture, pour etats.json.
func (r *Registre) Conserver() []Alerte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Alerte{}, r.alertes...)
}

// Toutes renvoie une copie, la plus récente d'abord.
func (r *Registre) Toutes() []Alerte {
	r.mu.Lock()
	out := append([]Alerte{}, r.alertes...)
	r.mu.Unlock()
	sort.SliceStable(out, func(i, j int) bool { return out[i].OuverteLe.After(out[j].OuverteLe) })
	return out
}

// Lister filtre par état ("" : tous) et borne le nombre.
func (r *Registre) Lister(etat string, limite int) []Alerte {
	out := []Alerte{}
	for _, a := range r.Toutes() {
		if (etat == "" || a.Etat == etat) && len(out) < limite {
			out = append(out, a)
		}
	}
	return out
}
