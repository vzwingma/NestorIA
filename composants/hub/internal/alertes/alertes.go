// Package alertes tient les alertes du hub : une seule par condition (type et
// cible), ouverte puis résolue (E01-REQ-24, AD-28). La story 4 en ajoutera.
package alertes

import (
	"context"
	"log/slog"
	"sort"
	"strings"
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
	// E06 (AD-50) : lue dans l'application, puisqu'elle ne peut pas être notifiée.
	NotificationsEnEchec = "notifications_en_echec"
	// E05 (AD-78) : des mesures attendent la base de l'historique.
	HistoriqueEnRetard = "historique_en_retard"
	// E08 (AD-7) : relevé de la consommation d'électricité.
	LinkyRefuse   = "linky_refuse"
	LinkyEnRetard = "linky_en_retard"
	// E03 (AD-42) : une ouverture surveillée laissée ouverte.
	OuvertureOubliee = "ouverture_oubliee"
	// E03 (AD-47) : une ouverture surveillée a bougé, maison vide.
	OuvertureMaisonVide = "ouverture_maison_vide"
	GenreEquipement     = "equipement"
	GenreMesure         = "mesure"
	Ouverte             = "ouverte"
	Resolue             = "resolue"
	resoluesGardees     = 200
)

// Gravités d'une alerte (E06 AD-12).
const (
	Erreur = "erreur" // quelque chose ne marche plus
	Alarme = "alerte" // tout marche encore, à surveiller
)

// Gravite déduit la gravité du type ; un type inconnu est une erreur.
func Gravite(typ string) string {
	switch typ {
	case PileFaible, LienFaible, HorlogeNonSynchronisee, PiMemoire, PiProcesseur, PiTemperature, PiDisque, OuvertureOubliee, OuvertureMaisonVide, HistoriqueEnRetard, LinkyRefuse, LinkyEnRetard:
		return Alarme
	}
	return Erreur
}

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
	// Depuis, l'heure de l'ouverture (OuverteLe est celle de l'alerte) :
	// ouverture_oubliee et ouverture_maison_vide. Rappels : la première seulement
	// (E03 AD-42) ; RefermeeLe, l'heure de la fermeture : la seconde seulement.
	Depuis     *time.Time `json:"depuis,omitempty"`
	Rappels    *Rappels   `json:"rappels,omitempty"`
	RefermeeLe *time.Time `json:"refermeeLe,omitempty"`
}

// Registre des alertes. changement est appelé après chaque ouverture ou
// résolution, hors verrou.
type Registre struct {
	mu         sync.Mutex
	alertes    []Alerte // de la plus ancienne à la plus récente
	changement func()
	maintenant func() time.Time
	log        *slog.Logger // nil : registre muet
	nommer     func(id string) string
	abonnes    []func(fait string, a Alerte)
}

// Nouveau reprend les alertes conservées (AD-27).
func Nouveau(conservees []Alerte) *Registre {
	return &Registre{alertes: append([]Alerte(nil), conservees...), maintenant: time.Now}
}

// AChaqueChangement fixe la fonction appelée après un changement.
func (r *Registre) AChaqueChangement(f func()) { r.changement = f }

// Journaliser fait écrire les ouvertures et les résolutions dans les logs
// (AD-46) ; à appeler avant toute ouverture.
func (r *Registre) Journaliser(log *slog.Logger, nommer func(id string) string) {
	r.log, r.nommer = log, nommer
}

// RappelerOuvertes redit au démarrage les alertes restées ouvertes.
func (r *Registre) RappelerOuvertes() {
	for _, a := range r.Conserver() {
		if a.Etat == Ouverte {
			r.annoncer(slog.LevelWarn, "toujours ouverte", a)
		}
	}
}

// annoncer écrit le message de l'alerte, et le nom de sa cible s'il n'y est pas.
func (r *Registre) annoncer(niveau slog.Level, quoi string, a Alerte) {
	if r.log == nil {
		return
	}
	phrase := quoi + " : " + a.Message
	if a.Cible != nil {
		if nom := r.nommer(a.Cible.ID); !strings.Contains(strings.ToLower(a.Message), strings.ToLower(nom)) {
			phrase += " (" + nom + ")"
		}
	}
	r.log.Log(context.Background(), niveau, phrase)
}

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
	r.ajouter(Alerte{Type: typ, Cible: c, Message: message})
}

// ajouter ouvre l'alerte, si sa condition n'en a pas déjà une ouverte.
func (r *Registre) ajouter(a Alerte) {
	r.mu.Lock()
	for _, autre := range r.alertes {
		if autre.Etat == Ouverte && meme(autre, a.Type, a.Cible) {
			r.mu.Unlock()
			return
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	a.ID, a.Etat, a.OuverteLe = id.String(), Ouverte, r.maintenant().UTC()
	if a.RefermeeLe != nil { // passage déjà terminé
		le := a.OuverteLe
		a.Etat, a.ResolueLe = Resolue, &le
	}
	r.alertes = append(r.alertes, a)
	r.elaguer()
	r.mu.Unlock()
	r.publier(FaitOuverte, a)
}

// publier écrit l'ouverture dans les logs, la signale et la fait conserver.
func (r *Registre) publier(fait string, a Alerte) {
	r.annoncer(slog.LevelWarn, "ouverte", a)
	r.prevenir(fait, a)
	r.notifier()
}

// Resoudre passe à résolue l'alerte ouverte de la condition, s'il y en a une.
func (r *Registre) Resoudre(typ string, c *Cible) {
	r.mu.Lock()
	trouvee := false
	var resolues []Alerte
	for i := range r.alertes {
		if r.alertes[i].Etat == Ouverte && meme(r.alertes[i], typ, c) {
			t := r.maintenant().UTC()
			r.alertes[i].Etat, r.alertes[i].ResolueLe, trouvee = Resolue, &t, true
			// Une alerte résolue n'a plus de prochain rappel.
			if n := r.alertes[i].Rappels; n != nil && n.ProchainLe != nil {
				c := *n
				c.ProchainLe = nil
				r.alertes[i].Rappels = &c
			}
			resolues = append(resolues, r.alertes[i])
		}
	}
	if trouvee {
		r.elaguer()
	}
	r.mu.Unlock()
	for _, a := range resolues {
		r.annoncer(slog.LevelInfo, "résolue", a)
		r.prevenir(FaitResolue, a)
	}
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
