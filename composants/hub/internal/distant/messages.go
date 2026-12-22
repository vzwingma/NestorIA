package distant

import (
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// VersionMessages : version courante des messages échangés avec AWS.
const VersionMessages = 1

// SujetCommandes et SujetReponses : sujets MQTT du hub.
func SujetCommandes(hubID string) string { return "nestor-ia/" + hubID + "/commandes" }

// SujetReponses est le préfixe des réponses du hub.
func SujetReponses(hubID string) string { return "nestor-ia/" + hubID + "/reponses/" }

// Commande reçue d'AWS. Elle ne porte aucun nom, jeton ni adresse (AD-5).
type Commande struct {
	Version    int       `json:"version"`
	CommandeID string    `json:"commandeId"`
	EmiseLe    time.Time `json:"emiseLe"`
	ExpireLe   time.Time `json:"expireLe"`
	Auteur     struct {
		Sujet string `json:"sujet"`
		Role  string `json:"role"`
	} `json:"auteur"`
	Nature       string          `json:"nature"`
	EquipementID string          `json:"equipementId"`
	Capacite     modele.Capacite `json:"capacite"`
	Valeur       any             `json:"valeur"`
}

// Equipement renvoyé à AWS : ni nom, ni alias, ni pièce.
type Equipement struct {
	ID            string               `json:"id"`
	Disponibilite modele.Disponibilite `json:"disponibilite"`
	Etat          modele.Etat          `json:"etat"`
	MisAJour      *time.Time           `json:"misAJour,omitempty"`
}

// Reponse du hub à une commande.
type Reponse struct {
	Version    int         `json:"version"`
	CommandeID string      `json:"commandeId"`
	Resultat   string      `json:"resultat"`
	Motif      string      `json:"motif,omitempty"`
	Detail     string      `json:"detail,omitempty"`
	Equipement *Equipement `json:"equipement,omitempty"`
	DelaiHubMs float64     `json:"delaiHubMs"`
}
