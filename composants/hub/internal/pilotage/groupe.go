package pilotage

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Commandeur envoie une commande à un équipement et attend son accusé.
type Commandeur interface {
	Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error)
}

// Ordre est la commande réellement envoyée à un équipement d'un groupe.
type Ordre struct {
	Equipement modele.Equipement
	Capacite   modele.Capacite
	Valeur     any
}

// Resultat d'un ordre : erreur de la passerelle et instant de l'accusé.
type Resultat struct {
	Ordre
	Err error
	Fin time.Time
}

// Ordres traduit la commande d'un groupe pour chaque équipement (AD-20) : un
// équipement sans variation reçoit allumé si le niveau demandé dépasse 0
// (Groupes_Lampes.lua), les autres reçoivent la commande telle quelle.
// La valeur doit être normalisée (modele.NormaliserValeur).
func Ordres(equipements []modele.Equipement, c modele.Capacite, v any) []Ordre {
	ordres := make([]Ordre, 0, len(equipements))
	for _, e := range equipements {
		o := Ordre{Equipement: e, Capacite: c, Valeur: v}
		if n, ok := v.(int); ok && c == modele.Niveau && !e.A(modele.Niveau) {
			o.Capacite, o.Valeur = modele.Marche, n > 0
		}
		ordres = append(ordres, o)
	}
	return ordres
}

// Diffuser envoie tous les ordres en même temps et attend chaque réponse : un
// membre muet ne retarde pas les autres (E01-REQ-15). L'abandon de la requête
// par le client n'arrête pas la commande (AD-20) ; le délai d'accusé de la
// passerelle la borne.
func Diffuser(ctx context.Context, p Commandeur, ordres []Ordre) []Resultat {
	ctx = context.WithoutCancel(ctx)
	out := make([]Resultat, len(ordres))
	var attente sync.WaitGroup
	for i, o := range ordres {
		attente.Add(1)
		go func() {
			defer attente.Done()
			// Une panique ici arrêterait tout le hub, sans personne pour le
			// relancer (E05 AD-24) : le membre est en échec.
			defer func() {
				if p := recover(); p != nil {
					out[i] = Resultat{Ordre: o, Err: fmt.Errorf("erreur interne : %v", p), Fin: time.Now()}
				}
			}()
			_, err := p.Commander(ctx, o.Equipement.ID, o.Capacite, o.Valeur)
			out[i] = Resultat{Ordre: o, Err: err, Fin: time.Now()}
		}()
	}
	attente.Wait()
	return out
}
