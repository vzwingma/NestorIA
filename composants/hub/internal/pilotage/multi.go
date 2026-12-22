// Package pilotage aiguille les commandes et les lectures d'état vers
// l'adaptateur de la passerelle de chaque équipement, choisi par son
// protocole (AD-1) : l'API ne dépend d'aucune passerelle.
package pilotage

import (
	"context"
	"fmt"
	"sort"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Passerelle est l'adaptateur d'un protocole (Zigbee2MQTT, deCONZ...).
type Passerelle interface {
	Etat(id string) modele.Instantane
	Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error)
	HorsInventaire() []modele.Inconnu
}

// Multi route chaque équipement vers la passerelle de son protocole.
type Multi struct {
	passerelles map[string]Passerelle // par protocole
	protocole   map[string]string     // id d'équipement -> protocole
}

// Nouveau associe chaque équipement à la passerelle de son protocole ; un
// protocole déclaré sans passerelle est une erreur de démarrage.
func Nouveau(equipements []modele.Equipement, passerelles map[string]Passerelle) (*Multi, error) {
	m := &Multi{passerelles: map[string]Passerelle{}, protocole: map[string]string{}}
	for nom, p := range passerelles {
		m.passerelles[nom] = p
	}
	for _, e := range equipements {
		if _, ok := m.passerelles[e.Protocole]; !ok {
			return nil, fmt.Errorf("aucun adaptateur pour le protocole %q (équipement %s)", e.Protocole, e.ID)
		}
		m.protocole[e.ID] = e.Protocole
	}
	return m, nil
}

// Passerelles renvoie les adaptateurs démarrés, par protocole.
func (m *Multi) Passerelles() map[string]Passerelle { return m.passerelles }

// Etat renvoie l'état d'un équipement ; disponibilité inconnue s'il n'est pas déclaré.
func (m *Multi) Etat(id string) modele.Instantane {
	p, ok := m.passerelles[m.protocole[id]]
	if !ok {
		return modele.Instantane{Etat: modele.Etat{}, Disponibilite: modele.Inconnue}
	}
	return p.Etat(id)
}

// Commander transmet la commande à la passerelle de l'équipement.
func (m *Multi) Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	p, ok := m.passerelles[m.protocole[id]]
	if !ok {
		return nil, fmt.Errorf("équipement %q inconnu", id)
	}
	return p.Commander(ctx, id, c, v)
}

// HorsInventaire rassemble les équipements non déclarés de toutes les
// passerelles, triés par protocole puis identifiant unique.
func (m *Multi) HorsInventaire() []modele.Inconnu {
	out := []modele.Inconnu{}
	for _, p := range m.passerelles {
		out = append(out, p.HorsInventaire()...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Protocole != out[j].Protocole {
			return out[i].Protocole < out[j].Protocole
		}
		return out[i].UniqueID < out[j].UniqueID
	})
	return out
}
