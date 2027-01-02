// Package messages décrit ce que l'API distante et le hub s'échangent par
// IoT Core. Le hub a les mêmes types (internal/distant) : les deux sont
// vérifiés par les exemples de testdata/messages.
package messages

import (
	"encoding/json"
	"time"
)

// Version courante des messages : une requête de l'API locale, relayée telle
// quelle (E05 AD-19). Un hub d'une version antérieure répond en version 1.
const Version = 2

// SujetCommandes est le sujet des commandes vers le hub.
func SujetCommandes(hubID string) string { return "nestor-ia/" + hubID + "/commandes" }

// SujetAssistant est le sujet des demandes de Muse : le hub y applique au plus
// le rôle « utilisateur » (E09 AD-21).
func SujetAssistant(hubID string) string { return "nestor-ia/" + hubID + "/assistant" }

// SujetReponse est le sujet de la réponse à une commande.
func SujetReponse(hubID, commandeID string) string {
	return "nestor-ia/" + hubID + "/reponses/" + commandeID
}

// Auteur d'une commande, tiré du jeton Cognito (ADR-0005) ; pour un invité,
// aucun sujet : son pass l'identifie.
type Auteur struct {
	Sujet string `json:"sujet"`
	Role  string `json:"role"`
}

// Commande envoyée au hub : une requête de son API locale. Ni jeton d'un
// appareil, ni adresse (E05 AD-5).
type Commande struct {
	Version    int             `json:"version"`
	CommandeID string          `json:"commandeId"`
	EmiseLe    time.Time       `json:"emiseLe"`
	ExpireLe   time.Time       `json:"expireLe"`
	Auteur     Auteur          `json:"auteur"`
	Nature     string          `json:"nature"`
	Methode    string          `json:"methode"`
	Chemin     string          `json:"chemin"`
	Corps      json.RawMessage `json:"corps,omitempty"`
	// Pass d'un invité, contrôlé aussi par le hub (E07 AD-3).
	Pass string `json:"pass,omitempty"`
	// Droits accordés à Muse par la personne ; par son seul sujet (E09 AD-25).
	Droits []string `json:"droits,omitempty"`
}

// Reponse du hub : statut et corps de son API locale.
type Reponse struct {
	Version    int             `json:"version"`
	CommandeID string          `json:"commandeId"`
	Statut     int             `json:"statut"`
	Corps      json.RawMessage `json:"corps,omitempty"`
	DelaiHubMs float64         `json:"delaiHubMs"`
}
