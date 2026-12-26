// Package invites tient la liste des invités de la maison (E07) : un code à
// usage unique, affiché en QR code, s'échange contre un pass signé par le hub.
// Lui seul décide qu'un pass est encore valable (ADR-0022).
package invites

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// Fichier est le nom de la liste dans le dossier des données. Après une
// restauration, un nouveau code relie chaque téléphone : la clé, elle, n'est
// pas sauvegardée.
const Fichier = "invites.json"

const (
	// ValiditeCode du QR code (E07-REQ-04).
	ValiditeCode = 5 * time.Minute
	// Max d'invités en cours (AD-4).
	Max = 20
	// conservation d'un invité terminé ou retiré.
	conservation = 30 * jour
	jour         = 24 * time.Hour
)

// Durees possibles d'un accès, en jours (AD-5).
var Durees = []int{1, 3, 7, 30}

// État d'un invité, déduit de ses dates.
type Etat string

const (
	Attendu Etat = "attendu" // code pas encore utilisé
	Actif   Etat = "actif"
	Termine Etat = "termine"
	Retire  Etat = "retire"
)

// Refus des opérations.
var (
	ErrInconnu = errors.New("invité inconnu, terminé ou retiré")
	ErrTrop    = fmt.Errorf("%d invités en cours au plus", Max)
	ErrHorloge = errors.New("horloge non synchronisée")
	ErrCode    = errors.New("code faux, déjà utilisé ou périmé")
)

// Invite de la liste. L'identifiant est aussi le sujet du pass et l'auteur au
// journal.
type Invite struct {
	ID        string    `json:"id"`
	Repere    string    `json:"repere,omitempty"`
	CreePar   string    `json:"creePar"`
	CreeLe    time.Time `json:"creeLe"`
	FinLe     time.Time `json:"finLe"`
	Present   bool      `json:"present"`
	RelieLe   time.Time `json:"relieLe,omitzero"`
	RetireLe  time.Time `json:"retireLe,omitzero"`
	Code      string    `json:"code,omitempty"` // identifiant du code en attente
	CodeFinLe time.Time `json:"codeFinLe,omitzero"`
}

// EtatA la date donnée.
func (i Invite) EtatA(t time.Time) Etat {
	switch {
	case !i.RetireLe.IsZero():
		return Retire
	case !t.Before(i.FinLe):
		return Termine
	case i.RelieLe.IsZero():
		return Attendu
	}
	return Actif
}

func (i Invite) enCours(t time.Time) bool {
	e := i.EtatA(t)
	return e == Attendu || e == Actif
}

// perime : assez ancien pour quitter la liste.
func (i Invite) perime(t time.Time) bool {
	fin := i.FinLe
	if !i.RetireLe.IsZero() {
		fin = i.RetireLe
	}
	return t.Sub(fin) >= conservation
}

// Options du registre.
type Options struct {
	Chemin       string
	Jetons       *jeton.Emetteur
	Synchronisee func() (bool, error)
	Maintenant   func() time.Time // time.Now par défaut
	Log          *slog.Logger
}

// Registre des invités, écrit seulement quand il change (AD-4).
type Registre struct {
	o  Options
	mu sync.Mutex
	l  []Invite
}

// Ouvrir relit la liste ; illisible, elle est mise de côté et tout pass est
// refusé.
func Ouvrir(o Options) *Registre {
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	r := &Registre{o: o}
	data, err := os.ReadFile(o.Chemin)
	if err == nil {
		err = json.Unmarshal(data, &r.l)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		o.Log.Error("invités illisibles : fichier mis de côté, il faudra les recréer", "erreur", err)
		if err := os.Rename(o.Chemin, o.Chemin+".illisible"); err != nil {
			o.Log.Error("mise de côté impossible", "erreur", err)
		}
		r.l = nil
	}
	return r
}

// Maintenant selon l'horloge du registre.
func (r *Registre) Maintenant() time.Time { return r.o.Maintenant().UTC().Truncate(time.Second) }

// Lister du plus récent au plus ancien.
func (r *Registre) Lister() []Invite {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.Maintenant()
	l := slices.DeleteFunc(slices.Clone(r.l), func(i Invite) bool { return i.perime(t) })
	slices.SortStableFunc(l, func(a, b Invite) int { return cmp.Compare(b.CreeLe.Unix(), a.CreeLe.Unix()) })
	return l
}

// UnPresent dit si un invité relié compte comme présent (INV-10, AD-6).
func (r *Registre) UnPresent() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.Maintenant()
	return slices.ContainsFunc(r.l, func(i Invite) bool { return i.Present && i.EtatA(t) == Actif })
}

// Identifier rend l'invité actif que ce pass désigne, ou rien.
func (r *Registre) Identifier(pass string) string {
	if r == nil {
		return ""
	}
	rev, err := r.o.Jetons.VerifierType(pass, jeton.TypePass)
	if err != nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := r.indice(rev.Subject); n >= 0 && r.l[n].EtatA(r.Maintenant()) == Actif {
		return rev.Subject
	}
	return ""
}

// Creer un invité et son code.
func (r *Registre) Creer(repere, creePar string, jours int, present bool) (Invite, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return Invite{}, "", err
	}
	t := r.Maintenant()
	enCours := 0
	for _, i := range r.l {
		if i.enCours(t) {
			enCours++
		}
	}
	if enCours >= Max {
		return Invite{}, "", ErrTrop
	}
	i := Invite{ID: uuid.NewString(), Repere: repere, CreePar: creePar, CreeLe: t, FinLe: t.Add(time.Duration(jours) * jour), Present: present}
	code, err := r.coder(&i, t)
	if err != nil {
		return Invite{}, "", err
	}
	return i, code, r.ecrire(append(slices.Clone(r.l), i))
}

// Recoder donne un nouveau code à un invité en cours ; le précédent ne sert
// plus, les téléphones déjà reliés gardent leur accès (AD-2).
func (r *Registre) Recoder(id string) (Invite, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return Invite{}, "", err
	}
	t := r.Maintenant()
	n := r.indice(id)
	if n < 0 || !r.l[n].enCours(t) {
		return Invite{}, "", ErrInconnu
	}
	l := slices.Clone(r.l)
	code, err := r.coder(&l[n], t)
	if err != nil {
		return Invite{}, "", err
	}
	i := l[n]
	return i, code, r.ecrire(l)
}

// Retirer un invité : sa requête suivante est refusée (E07-REQ-07).
func (r *Registre) Retirer(id string) (Invite, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.Maintenant()
	n := r.indice(id)
	if n < 0 || !r.l[n].enCours(t) {
		return Invite{}, ErrInconnu
	}
	l := slices.Clone(r.l)
	l[n].RetireLe, l[n].Code, l[n].CodeFinLe = t, "", time.Time{}
	i := l[n]
	return i, r.ecrire(l)
}

// Echanger un code contre un pass. Le code est effacé avant que le pass ne
// parte : il ne sert qu'une fois (AD-2).
func (r *Registre) Echanger(code string) (Invite, string, error) {
	rev, err := r.o.Jetons.VerifierType(code, jeton.TypeInvitation)
	if err != nil {
		return Invite{}, "", ErrCode
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return Invite{}, "", err
	}
	t := r.Maintenant()
	n := r.indice(rev.Subject)
	if n < 0 || !r.l[n].enCours(t) || r.l[n].Code == "" || r.l[n].Code != rev.ID {
		return Invite{}, "", ErrCode
	}
	l := slices.Clone(r.l)
	l[n].Code, l[n].CodeFinLe = "", time.Time{}
	if l[n].RelieLe.IsZero() {
		l[n].RelieLe = t
	}
	pass, err := r.o.Jetons.EmettreInvite(jeton.TypePass, l[n].ID, "", l[n].FinLe)
	if err != nil {
		return Invite{}, "", err
	}
	i := l[n]
	return i, pass, r.ecrire(l)
}

func (r *Registre) coder(i *Invite, t time.Time) (string, error) {
	i.Code, i.CodeFinLe = uuid.NewString(), t.Add(ValiditeCode)
	return r.o.Jetons.EmettreInvite(jeton.TypeInvitation, i.ID, i.Code, i.CodeFinLe)
}

func (r *Registre) horlogeSure() error {
	if ok, err := r.o.Synchronisee(); err != nil || !ok {
		return ErrHorloge
	}
	return nil
}

func (r *Registre) indice(id string) int {
	return slices.IndexFunc(r.l, func(i Invite) bool { return i.ID == id })
}

// ecrire enregistre la nouvelle liste, sans les invités périmés : l est
// réarrangée sur place. En échec, l'ancienne reste.
func (r *Registre) ecrire(l []Invite) error {
	t := r.Maintenant()
	l = slices.DeleteFunc(l, func(i Invite) bool { return i.perime(t) })
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := secrets.EcrireAtomique(r.o.Chemin, data); err != nil {
		return err
	}
	r.l = l
	return nil
}
