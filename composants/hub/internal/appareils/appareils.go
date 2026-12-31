// Package appareils tient le registre des téléphones appairés (E05 AD-50 à
// AD-52) : un code à usage unique s'échange contre un jeton que le hub connaît,
// se renouvelle seul, et n'est accepté que tant que l'appareil est inscrit.
package appareils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const (
	// Fichier du registre. Il n'est pas sauvegardé : une vieille liste rendrait
	// l'accès à un téléphone retiré.
	Fichier = "appareils.json"
	// FichierHeure garde la dernière heure sûre (AD-51).
	FichierHeure = "heure.json"

	// ValiditeCode du QR code.
	ValiditeCode = 5 * time.Minute
	// Validite du jeton d'un téléphone.
	Validite = 90 * jour
	// Renouvellement : en dessous de ce reste, un nouveau jeton est remis.
	Renouvellement = 30 * jour
	// ToleranceAncien : requêtes parties avec l'ancien jeton, après le premier
	// usage du nouveau (AD-52).
	ToleranceAncien = time.Minute
	// Max d'appareils attendus ou reliés.
	Max = 20
	// NomMax : longueur du modèle donné par le téléphone, en caractères.
	NomMax = 40

	// ParLePi : auteur d'un code affiché par « appareil inviter » sur le Pi.
	ParLePi = "pi"

	jour = 24 * time.Hour
	// conservations d'un code jamais utilisé et d'un appareil expiré.
	conservationCode   = jour
	conservationExpire = 30 * jour
)

// Etat d'un appareil, déduit de ses dates.
type Etat string

const (
	Attendu Etat = "attendu" // code pas encore utilisé
	Relie   Etat = "relie"
	Expire  Etat = "expire"
)

// Refus des opérations.
var (
	ErrTrop       = fmt.Errorf("%d appareils au plus", Max)
	ErrHorloge    = errors.New("horloge non synchronisée")
	ErrCode       = errors.New("code faux, déjà utilisé ou périmé")
	ErrInconnu    = errors.New("appareil inconnu ou retiré")
	ErrGeneration = errors.New("ancien jeton, déjà remplacé")
)

// Appareil du registre.
type Appareil struct {
	ID        string    `json:"id"`
	Sujet     string    `json:"sujet"`
	Nom       string    `json:"nom,omitempty"`
	CreePar   string    `json:"creePar"`
	CreeLe    time.Time `json:"creeLe"`
	CodeFinLe time.Time `json:"codeFinLe,omitzero"`
	RelieLe   time.Time `json:"relieLe,omitzero"`
	VuLe      time.Time `json:"vuLe,omitzero"`
	// FinLe : fin du jeton en cours ; FinEmise : celle du jeton remis, pas
	// encore utilisé.
	FinLe    time.Time `json:"finLe,omitzero"`
	FinEmise time.Time `json:"finEmise,omitzero"`
	// Generation : dernière utilisée ; GenerationEmise : dernière remise.
	Generation       int       `json:"generation,omitempty"`
	GenerationEmise  int       `json:"generationEmise,omitempty"`
	PrecedenteJusqua time.Time `json:"precedenteJusqua,omitzero"`
	// Empreinte à clé de l'adresse MAC, lue dans la Freebox le ReleveLe, pour
	// la présence (AD-81) ; l'adresse elle-même n'est jamais gardée.
	Empreinte string    `json:"empreinte,omitempty"`
	ReleveLe  time.Time `json:"releveLe,omitzero"`
	// Réservés à la révocation (story 5).
	RevoqueLe  time.Time `json:"revoqueLe,omitzero"`
	RevoquePar string    `json:"revoquePar,omitempty"`
}

// EtatA la date donnée.
func (a Appareil) EtatA(t time.Time) Etat {
	switch {
	case a.RelieLe.IsZero() && t.Before(a.CodeFinLe):
		return Attendu
	case !a.RelieLe.IsZero() && t.Before(a.FinLe):
		return Relie
	}
	return Expire
}

func (a Appareil) perime(t time.Time) bool {
	if a.RelieLe.IsZero() {
		return t.Sub(a.CodeFinLe) >= conservationCode
	}
	return t.Sub(a.FinLe) >= conservationExpire
}

// Options du registre.
type Options struct {
	// Chemin du registre et CheminHeure de la dernière heure sûre.
	Chemin, CheminHeure string
	// CheminComptes des comptes Google associés ; vide : aucun.
	CheminComptes string
	Jetons        *jeton.Emetteur
	Synchronisee  func() (bool, error)
	Maintenant    func() time.Time // time.Now par défaut
	Log           *slog.Logger
	// Adresses donne l'adresse MAC qui porte une adresse IP (la Freebox) ;
	// nil : aucun téléphone n'est reconnu pour la présence.
	Adresses func(context.Context, netip.Addr) (net.HardwareAddr, error)
	// CleEmpreinte des adresses MAC (voir CleEmpreinte).
	CleEmpreinte []byte
}

// Registre des appareils.
type Registre struct {
	o        Options
	mu       sync.Mutex
	l        []Appareil
	derniere time.Time // dernière heure sûre
	comptes  []Compte
	tickets  map[string]ticket // ticket en cours, par personne
	// essais : dernière lecture tentée de la Freebox, par appareil.
	essais  map[string]time.Time
	releves sync.WaitGroup
	ferme   bool
}

type fichierHeure struct {
	Derniere time.Time `json:"derniere"`
}

// Ouvrir relit le registre ; illisible, il est mis de côté et chaque téléphone
// est à appairer de nouveau.
func Ouvrir(o Options) *Registre {
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	r := &Registre{o: o}
	if err := lire(o.Chemin, &r.l); err != nil {
		o.Log.Error("appareils illisibles : fichier mis de côté, les téléphones sont à appairer de nouveau", "erreur", err)
		if err := os.Rename(o.Chemin, o.Chemin+".illisible"); err != nil {
			o.Log.Error("mise de côté impossible", "erreur", err)
		}
		r.l = nil
	}
	var h fichierHeure
	if err := lire(o.CheminHeure, &h); err != nil {
		o.Log.Warn("dernière heure sûre illisible : l'horloge seule fait foi", "erreur", err)
	}
	r.derniere = h.Derniere
	r.ouvrirComptes()
	return r
}

// lire un fichier JSON ; absent, d reste inchangé.
func lire(chemin string, d any) error {
	data, err := os.ReadFile(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, d)
}

// Surveiller garde l'heure sûre, une fois par jour, jusqu'à l'annulation de ctx.
func (r *Registre) Surveiller(ctx context.Context, periode time.Duration) {
	tic := time.NewTicker(periode)
	defer tic.Stop()
	for {
		r.mu.Lock()
		if r.maintenant().Sub(r.derniere) >= jour {
			r.noterHeure()
		}
		r.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-tic.C:
		}
	}
}

// Maintenant : la plus tardive de l'horloge et de la dernière heure sûre
// (AD-51), pour qu'un redémarrage sans internet ne rajeunisse aucun jeton.
func (r *Registre) Maintenant() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.maintenant()
}

func (r *Registre) maintenant() time.Time {
	t := r.o.Maintenant()
	if r.derniere.After(t) {
		t = r.derniere
	}
	return t.UTC().Truncate(time.Second)
}

// noterHeure garde l'heure, seulement si l'horloge est synchronisée : une heure
// fausse et future bloquerait tous les téléphones.
func (r *Registre) noterHeure() {
	if r.horlogeSure() != nil {
		return
	}
	t := r.maintenant()
	data, err := json.Marshal(fichierHeure{t})
	if err == nil {
		err = secrets.EcrireAtomique(r.o.CheminHeure, data)
	}
	if err != nil {
		r.o.Log.Error("heure sûre non enregistrée", "erreur", err)
		return
	}
	r.derniere = t
}

// emetteur des jetons, à l'heure du registre.
func (r *Registre) emetteur() *jeton.Emetteur {
	e := *r.o.Jetons
	t := r.maintenant()
	e.Maintenant = func() time.Time { return t }
	return &e
}

// Lister du plus récent au plus ancien.
func (r *Registre) Lister() []Appareil {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.maintenant()
	l := slices.DeleteFunc(slices.Clone(r.l), func(a Appareil) bool { return a.perime(t) })
	slices.Reverse(l)
	return l
}

// Creer un code d'appairage pour la personne sujet.
func (r *Registre) Creer(sujet, creePar string) (Appareil, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return Appareil{}, "", err
	}
	if r.plein() {
		return Appareil{}, "", ErrTrop
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Appareil{}, "", err
	}
	t := r.maintenant()
	a := Appareil{ID: id.String(), Sujet: sujet, CreePar: creePar, CreeLe: t, CodeFinLe: t.Add(ValiditeCode)}
	code, err := r.emetteur().EmettreAppairage(sujet, a.ID, a.CodeFinLe)
	if err != nil {
		return Appareil{}, "", err
	}
	if err := r.ecrire(append(slices.Clone(r.l), a)); err != nil {
		return Appareil{}, "", err
	}
	r.noterHeure()
	return a, code, nil
}

// Echanger un code contre le jeton du téléphone. connu dit si la personne du
// code a un profil. L'échange est écrit avant que le jeton ne parte.
func (r *Registre) Echanger(code, nom string, connu func(sujet string) bool) (Appareil, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return Appareil{}, "", err
	}
	rev, err := r.emetteur().VerifierType(code, jeton.TypeAppairage)
	if err != nil || rev.ID == "" || !connu(rev.Subject) {
		return Appareil{}, "", ErrCode
	}
	t := r.maintenant()
	l := slices.Clone(r.l)
	n := indice(l, rev.ID)
	switch {
	case n < 0: // code du Pi, que le registre n'attendait pas (AD-50)
		if r.plein() {
			return Appareil{}, "", ErrTrop
		}
		l = append(l, Appareil{ID: rev.ID, Sujet: rev.Subject, CreePar: ParLePi, CreeLe: t})
		n = len(l) - 1
	case !l[n].RelieLe.IsZero() || l[n].Sujet != rev.Subject || !l[n].RevoqueLe.IsZero():
		return Appareil{}, "", ErrCode
	}
	a := &l[n]
	a.Nom, a.RelieLe, a.VuLe, a.FinLe, a.CodeFinLe = nom, t, t, t.Add(Validite), time.Time{}
	a.Generation, a.GenerationEmise = 1, 1
	j, err := r.emetteur().EmettreTelephone(a.Sujet, a.ID, 1, a.FinLe)
	if err != nil {
		return Appareil{}, "", err
	}
	relie := *a
	if err := r.ecrire(l); err != nil {
		return Appareil{}, "", err
	}
	r.noterHeure()
	return relie, j, nil
}

// Verifier le jeton d'un téléphone : signature, date, appareil inscrit et
// génération (AD-51, AD-52). Un jeton bien signé mais refusé rend aussi ses
// revendications, pour que le journal dise qui et quel appareil (AD-57).
func (r *Registre) Verifier(brut string) (*jeton.Revendications, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rev, err := r.emetteur().VerifierType(brut, jeton.TypeTelephone)
	if err != nil {
		return nil, err
	}
	n := indice(r.l, rev.Appareil)
	if n < 0 || r.l[n].RelieLe.IsZero() || !r.l[n].RevoqueLe.IsZero() || r.l[n].Sujet != rev.Subject {
		return rev, ErrInconnu
	}
	l := slices.Clone(r.l)
	a := &l[n]
	t := r.maintenant()
	change := false
	switch g := rev.Generation; {
	case g == a.Generation:
	case g == a.GenerationEmise: // premier usage du nouveau jeton
		a.Generation, a.PrecedenteJusqua, change = g, t.Add(ToleranceAncien), true
		a.FinLe, a.FinEmise = a.FinEmise, time.Time{}
	case g == a.Generation-1 && t.Before(a.PrecedenteJusqua):
	default:
		return rev, ErrGeneration
	}
	if t.Sub(a.VuLe) >= jour {
		a.VuLe, change = t, true
	}
	if change {
		if err := r.ecrire(l); err != nil {
			// L'accès reste ouvert : la carte SD ne doit pas couper la maison.
			r.o.Log.Error("appareils non enregistrés", "erreur", err)
			r.l = l
		}
	}
	return rev, nil
}

// Renouveler le jeton vérifié rev ; un jeton vide dit qu'il reste assez de
// temps (AD-52). Le hub décide seul, selon son horloge.
func (r *Registre) Renouveler(rev *jeton.Revendications) (string, time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return "", time.Time{}, err
	}
	t := r.maintenant()
	n := indice(r.l, rev.Appareil)
	if n < 0 {
		return "", time.Time{}, ErrInconnu
	}
	if rev.Generation != r.l[n].Generation || rev.ExpiresAt.Sub(t) >= Renouvellement {
		return "", time.Time{}, nil
	}
	l := slices.Clone(r.l)
	a := &l[n]
	a.GenerationEmise, a.FinEmise = a.Generation+1, t.Add(Validite)
	j, err := r.emetteur().EmettreTelephone(a.Sujet, a.ID, a.GenerationEmise, a.FinEmise)
	if err != nil {
		return "", time.Time{}, err
	}
	fin := a.FinEmise
	if err := r.ecrire(l); err != nil {
		return "", time.Time{}, err
	}
	r.noterHeure()
	return j, fin, nil
}

func (r *Registre) plein() bool {
	t := r.maintenant()
	n := 0
	for _, a := range r.l {
		if a.EtatA(t) != Expire {
			n++
		}
	}
	return n >= Max
}

func (r *Registre) horlogeSure() error {
	if ok, err := r.o.Synchronisee(); err != nil || !ok {
		return ErrHorloge
	}
	return nil
}

func indice(l []Appareil, id string) int {
	return slices.IndexFunc(l, func(a Appareil) bool { return a.ID == id })
}

// ecrire enregistre la nouvelle liste, sans les entrées périmées ; en échec,
// l'ancienne reste.
func (r *Registre) ecrire(l []Appareil) error {
	t := r.maintenant()
	l = slices.DeleteFunc(l, func(a Appareil) bool { return a.perime(t) })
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
