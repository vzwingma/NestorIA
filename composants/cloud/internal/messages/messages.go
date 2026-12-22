// Package messages décrit ce que l'API distante et le hub s'échangent par
// IoT Core. Le hub a les mêmes types (internal/distant) : les deux sont
// vérifiés par les exemples de testdata/messages.
package messages

import "time"

// Version courante des messages.
const Version = 1

// SujetCommandes est le sujet des commandes vers le hub.
func SujetCommandes(hubID string) string { return "nestor-ia/" + hubID + "/commandes" }

// SujetReponse est le sujet de la réponse à une commande.
func SujetReponse(hubID, commandeID string) string {
	return "nestor-ia/" + hubID + "/reponses/" + commandeID
}

// Auteur d'une commande, tiré du jeton Cognito (ADR-0005).
type Auteur struct {
	Sujet string `json:"sujet"`
	Role  string `json:"role"`
}

// Commande envoyée au hub. Ni nom, ni jeton, ni adresse (E05 AD-5).
type Commande struct {
	Version      int       `json:"version"`
	CommandeID   string    `json:"commandeId"`
	EmiseLe      time.Time `json:"emiseLe"`
	ExpireLe     time.Time `json:"expireLe"`
	Auteur       Auteur    `json:"auteur"`
	Nature       string    `json:"nature"`
	EquipementID string    `json:"equipementId"`
	Capacite     string    `json:"capacite"`
	Valeur       any       `json:"valeur"`
}

// Equipement après une commande réussie.
type Equipement struct {
	ID            string         `json:"id"`
	Disponibilite string         `json:"disponibilite"`
	Etat          map[string]any `json:"etat"`
	MisAJour      *time.Time     `json:"misAJour,omitempty"`
}

// Reponse du hub.
type Reponse struct {
	Version    int         `json:"version"`
	CommandeID string      `json:"commandeId"`
	Resultat   string      `json:"resultat"`
	Motif      string      `json:"motif,omitempty"`
	Detail     string      `json:"detail,omitempty"`
	Equipement *Equipement `json:"equipement,omitempty"`
	DelaiHubMs float64     `json:"delaiHubMs"`
}
