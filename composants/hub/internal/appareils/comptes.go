package appareils

// Comptes Google associés depuis un téléphone appairé (E05 AD-55) : un ticket à
// usage unique désigne la personne, le compte qui le présente devient elle.

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const (
	// FichierComptes des associations et des courriels des personnes.
	// Sauvegardé ; ni nom, et jamais de courriel au journal ni dans les logs.
	FichierComptes = "comptes.json"
	// ValiditeTicket d'association.
	ValiditeTicket = 10 * time.Minute
)

// ErrTicket : ticket faux, déjà utilisé, remplacé ou périmé.
var ErrTicket = errors.New("ticket faux, déjà utilisé ou périmé")

// Compte du fournisseur d'identité, associé à une personne ; ou, sans compte,
// le courriel déclaré par ses appareils (AD-83). Le fichier reste une liste,
// lisible par le hub d'avant les courriels.
type Compte struct {
	Compte    string    `json:"compte,omitempty"`
	Sujet     string    `json:"sujet"`
	AssocieLe time.Time `json:"associeLe,omitzero"`
	Courriel  string    `json:"courriel,omitempty"`
}

type ticket struct {
	id       string
	appareil string // le téléphone qui l'a demandé, pour le journal
	fin      time.Time
}

func (r *Registre) ouvrirComptes() {
	if r.o.CheminComptes == "" {
		return
	}
	if err := lire(r.o.CheminComptes, &r.comptes); err != nil {
		r.o.Log.Error("comptes illisibles : fichier mis de côté, les comptes associés sont à associer de nouveau", "erreur", err)
		if err := os.Rename(r.o.CheminComptes, r.o.CheminComptes+".illisible"); err != nil {
			r.o.Log.Error("mise de côté impossible", "erreur", err)
		}
		r.comptes = nil
	}
}

// Ticket d'association pour la personne sujet ; il remplace le précédent.
func (r *Registre) Ticket(sujet, appareil string) (string, time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return "", time.Time{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return "", time.Time{}, err
	}
	fin := r.maintenant().Add(ValiditeTicket)
	t, err := r.emetteur().EmettreAssociation(sujet, id.String(), fin)
	if err != nil {
		return "", time.Time{}, err
	}
	if r.tickets == nil {
		r.tickets = map[string]ticket{}
	}
	// En mémoire seulement : après un redémarrage, on en redemande un.
	r.tickets[sujet] = ticket{id.String(), appareil, fin}
	return t, fin, nil
}

// TicketAttendu : une association est en cours, le portier peut laisser créer
// le compte.
func (r *Registre) TicketAttendu() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.maintenant()
	for _, k := range r.tickets {
		if t.Before(k.fin) {
			return true
		}
	}
	return false
}

// Associer le compte à la personne du ticket, qui ne sert qu'une fois. La
// nouvelle association remplace celle de la même personne. connu dit si la
// personne a toujours un profil. Rend la personne et le téléphone du ticket.
func (r *Registre) Associer(brut, compte string, connu func(sujet string) bool) (string, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.horlogeSure(); err != nil {
		return "", "", err
	}
	rev, err := r.emetteur().VerifierType(brut, jeton.TypeAssociation)
	if err != nil || compte == "" || !connu(rev.Subject) {
		return "", "", ErrTicket
	}
	k, ok := r.tickets[rev.Subject]
	if !ok || k.id != rev.ID {
		return "", "", ErrTicket
	}
	l := slices.DeleteFunc(slices.Clone(r.comptes), func(c Compte) bool { return c.Compte != "" && (c.Sujet == rev.Subject || c.Compte == compte) })
	l = append(l, Compte{Compte: compte, Sujet: rev.Subject, AssocieLe: r.maintenant()})
	if err := r.ecrireComptes(l); err != nil {
		return "", "", err
	}
	delete(r.tickets, rev.Subject)
	r.noterHeure()
	return rev.Subject, k.appareil, nil
}

func (r *Registre) ecrireComptes(l []Compte) error {
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := secrets.EcrireAtomique(r.o.CheminComptes, data); err != nil {
		return err
	}
	r.comptes = l
	return nil
}

// NoterCourriel garde le courriel déclaré pour la personne sujet ; il remplace
// le précédent. change est faux s'il était déjà connu.
func (r *Registre) NoterCourriel(sujet, courriel string) (change bool, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.courriel(sujet) == courriel {
		return false, nil
	}
	l := slices.DeleteFunc(slices.Clone(r.comptes), func(c Compte) bool { return c.Compte == "" && c.Sujet == sujet })
	if err := r.ecrireComptes(append(l, Compte{Sujet: sujet, Courriel: courriel})); err != nil {
		return false, err
	}
	return true, nil
}

// Courriel de la personne sujet ; vide s'il est inconnu.
func (r *Registre) Courriel(sujet string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.courriel(sujet)
}

func (r *Registre) courriel(sujet string) string {
	n := slices.IndexFunc(r.comptes, func(c Compte) bool { return c.Compte == "" && c.Sujet == sujet })
	if n < 0 {
		return ""
	}
	return r.comptes[n].Courriel
}

// Personne associée au compte.
func (r *Registre) Personne(compte string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := slices.IndexFunc(r.comptes, func(c Compte) bool { return c.Compte != "" && c.Compte == compte })
	if n < 0 {
		return "", false
	}
	return r.comptes[n].Sujet, true
}
