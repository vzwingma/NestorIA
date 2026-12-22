package modele

import (
	"errors"
	"time"
)

// Erreurs de pilotage, communes à toutes les passerelles : chaque adaptateur
// (Zigbee2MQTT, deCONZ) renvoie ces mêmes erreurs, que l'API traduit en
// motifs (docs/hub/api.md#erreurs).
var (
	ErrInjoignable = errors.New("équipement injoignable")
	ErrSansAccuse  = errors.New("aucun accusé de l'équipement dans le délai")
	ErrRemplacee   = errors.New("commande remplacée par une commande plus récente")
	// ErrNonAutorisee : la passerelle refuse le hub, ou son accès manque
	// (E02 AD-4). Vaut pour la passerelle entière, pas pour une commande.
	ErrNonAutorisee = errors.New("accès à la passerelle absent ou refusé")
)

// Inconnu est un équipement présenté par une passerelle mais absent de
// l'inventaire déclaré (E01-REQ-39) : il est publié « hors inventaire » et
// ne se commande pas.
type Inconnu struct {
	Protocole     string    `json:"protocole"`
	UniqueID      string    `json:"uniqueid"`
	NomPasserelle string    `json:"nomPasserelle"`
	Modele        string    `json:"modele,omitempty"`
	Fabricant     string    `json:"fabricant,omitempty"`
	VuLe          time.Time `json:"vuLe"`
}
