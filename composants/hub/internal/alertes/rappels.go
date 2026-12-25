package alertes

// Rappels d'une ouverture oubliée (E03 AD-42 et AD-45) : l'alerte reste unique,
// un rappel augmente son compte.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Faits annoncés aux abonnés, avec l'alerte.
const (
	FaitOuverte        = "ouverte"
	FaitRappel         = "rappel"
	FaitResolue        = "resolue"
	FaitRappelsArretes = "rappels_arretes"
)

// Refus d'Arreter.
var (
	ErrInconnue   = errors.New("alerte inconnue")
	ErrResolue    = errors.New("alerte résolue")
	ErrSansRappel = errors.New("alerte sans rappel")
)

// Rappels d'une alerte. La valeur n'est jamais modifiée en place : les copies
// d'une alerte la partagent.
type Rappels struct {
	Nombre     int        `json:"nombre"`
	DernierLe  *time.Time `json:"dernierLe,omitempty"`
	ProchainLe *time.Time `json:"prochainLe,omitempty"`
	ArretesLe  *time.Time `json:"arretesLe,omitempty"`
}

// Abonner ajoute une fonction appelée à chaque fait, hors verrou ; à appeler
// avant toute ouverture.
func (r *Registre) Abonner(f func(fait string, a Alerte)) { r.abonnes = append(r.abonnes, f) }

func (r *Registre) prevenir(fait string, a Alerte) {
	for _, f := range r.abonnes {
		f(fait, a)
	}
}

// OuvrirOubli ouvre l'alerte d'une ouverture oubliée ; sans effet si elle est
// déjà ouverte.
func (r *Registre) OuvrirOubli(c *Cible, message string, depuis time.Time, prochain *time.Time) {
	d := depuis.UTC()
	r.ajouter(Alerte{Type: OuvertureOubliee, Cible: c, Message: message, Depuis: &d, Rappels: &Rappels{ProchainLe: enUTC(prochain)}})
}

func enUTC(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// Lire renvoie l'alerte de cet identifiant.
func (r *Registre) Lire(id string) (Alerte, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if i := r.rang(id); i >= 0 {
		return r.alertes[i], true
	}
	return Alerte{}, false
}

// OuverteDe renvoie l'alerte ouverte de la condition.
func (r *Registre) OuverteDe(typ string, c *Cible) (Alerte, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.alertes {
		if a.Etat == Ouverte && meme(a, typ, c) {
			return a, true
		}
	}
	return Alerte{}, false
}

// rang de l'alerte, -1 si elle est inconnue ; verrou tenu.
func (r *Registre) rang(id string) int {
	for i := range r.alertes {
		if r.alertes[i].ID == id {
			return i
		}
	}
	return -1
}

// changerRappels applique f aux rappels d'une alerte ouverte, non arrêtés ; f
// renvoie false pour ne rien changer.
func (r *Registre) changerRappels(id string, f func(*Rappels) bool) (Alerte, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.rang(id)
	if i < 0 || r.alertes[i].Etat != Ouverte || r.alertes[i].Rappels == nil || r.alertes[i].Rappels.ArretesLe != nil {
		return Alerte{}, false
	}
	n := *r.alertes[i].Rappels
	if !f(&n) {
		return Alerte{}, false
	}
	r.alertes[i].Rappels = &n
	return r.alertes[i], true
}

// Rappeler émet le rappel de rang nombre : il porte le compte à ce rang, sans
// effet s'il y est déjà ou si les rappels sont arrêtés. detail complète la ligne
// de log.
func (r *Registre) Rappeler(id string, nombre int, prochain *time.Time, detail string) {
	a, ok := r.changerRappels(id, func(n *Rappels) bool {
		if nombre <= n.Nombre {
			return false
		}
		le := r.maintenant().UTC()
		n.Nombre, n.DernierLe, n.ProchainLe = nombre, &le, enUTC(prochain)
		return true
	})
	if !ok {
		return
	}
	if r.log != nil {
		r.log.Log(context.Background(), slog.LevelWarn, fmt.Sprintf("rappel %d : %s : %s", nombre, r.nommer(a.Cible.ID), detail))
	}
	r.prevenir(FaitRappel, a)
	r.notifier()
}

// Prevoir corrige l'heure du prochain rappel, quand la configuration a changé.
func (r *Registre) Prevoir(id string, prochain *time.Time) {
	if _, ok := r.changerRappels(id, func(n *Rappels) bool {
		p := enUTC(prochain)
		if (p == nil && n.ProchainLe == nil) || (p != nil && n.ProchainLe != nil && p.Equal(*n.ProchainLe)) {
			return false
		}
		n.ProchainLe = p
		return true
	}); ok {
		r.notifier()
	}
}

// Arreter arrête les rappels d'une alerte (« laisser ouvert ») ; une seconde
// demande ne change rien.
func (r *Registre) Arreter(id string) (Alerte, error) {
	if err := r.Arretable(id); err != nil {
		return Alerte{}, err
	}
	a, change := r.changerRappels(id, func(n *Rappels) bool {
		le := r.maintenant().UTC()
		n.ArretesLe, n.ProchainLe = &le, nil
		return true
	})
	if !change {
		// Déjà arrêtés, ou résolue entre-temps.
		if err := r.Arretable(id); err != nil {
			return Alerte{}, err
		}
		a, _ = r.Lire(id)
		return a, nil
	}
	r.annoncer(slog.LevelInfo, "rappels arrêtés", a)
	r.prevenir(FaitRappelsArretes, a)
	r.notifier()
	return a, nil
}

// Arretable dit pourquoi les rappels de l'alerte ne peuvent pas être arrêtés ;
// nil s'ils peuvent l'être, ou le sont déjà.
func (r *Registre) Arretable(id string) error {
	a, ok := r.Lire(id)
	switch {
	case !ok:
		return ErrInconnue
	case a.Type != OuvertureOubliee || a.Rappels == nil:
		return ErrSansRappel
	case a.Etat != Ouverte:
		return ErrResolue
	}
	return nil
}
