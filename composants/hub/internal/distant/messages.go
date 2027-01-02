package distant

import (
	"encoding/json"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Versions des messages échangés avec AWS : la 2 porte une requête de l'API
// locale (AD-19) ; la 1, une commande de lumière, reste acceptée (AD-22).
const (
	VersionMessages  = 2
	versionCommandes = 1
)

// SujetCommandes et SujetReponses : sujets MQTT du hub.
func SujetCommandes(hubID string) string { return "nestor-ia/" + hubID + "/commandes" }

// SujetAssistant : les demandes d'un assistant (Muse), sur un sujet à part
// que seule sa fonction AWS peut écrire (E09 AD-21).
func SujetAssistant(hubID string) string { return "nestor-ia/" + hubID + "/assistant" }

// SujetReponses est le préfixe des réponses du hub.
func SujetReponses(hubID string) string { return "nestor-ia/" + hubID + "/reponses/" }

// Auteur d'une demande, tiré par AWS du jeton Cognito ; pour un invité, le
// rôle « invite » et aucun sujet : c'est le pass qui l'identifie (E07 AD-3).
type Auteur struct {
	Sujet string `json:"sujet"`
	Role  string `json:"role"`
}

// Requete reçue d'AWS, version 2 : une requête de l'API locale.
type Requete struct {
	Version    int             `json:"version"`
	CommandeID string          `json:"commandeId"`
	EmiseLe    time.Time       `json:"emiseLe"`
	ExpireLe   time.Time       `json:"expireLe"`
	Auteur     Auteur          `json:"auteur"`
	Nature     string          `json:"nature"`
	Methode    string          `json:"methode"`
	Chemin     string          `json:"chemin"`
	Corps      json.RawMessage `json:"corps,omitempty"`
	// Pass d'un invité, vérifié par l'API locale ; jamais journalisé.
	Pass string `json:"pass,omitempty"`
	// Droits accordés à un assistant par la personne (E09 AD-25).
	Droits []string `json:"droits,omitempty"`
	// Assistant : déduit du sujet d'arrivée, jamais lu dans le message.
	Assistant bool `json:"-"`
}

// ReponseRequete, version 2 : statut et corps de l'API locale, tels quels.
type ReponseRequete struct {
	Version    int             `json:"version"`
	CommandeID string          `json:"commandeId"`
	Statut     int             `json:"statut"`
	Corps      json.RawMessage `json:"corps,omitempty"`
	DelaiHubMs float64         `json:"delaiHubMs"`
}

// Commande reçue d'AWS, version 1. Elle ne porte aucun nom, jeton ni adresse (AD-5).
type Commande struct {
	Version      int             `json:"version"`
	CommandeID   string          `json:"commandeId"`
	EmiseLe      time.Time       `json:"emiseLe"`
	ExpireLe     time.Time       `json:"expireLe"`
	Auteur       Auteur          `json:"auteur"`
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

// Reponse du hub à une commande, version 1.
type Reponse struct {
	Version    int         `json:"version"`
	CommandeID string      `json:"commandeId"`
	Resultat   string      `json:"resultat"`
	Motif      string      `json:"motif,omitempty"`
	Detail     string      `json:"detail,omitempty"`
	Equipement *Equipement `json:"equipement,omitempty"`
	DelaiHubMs float64     `json:"delaiHubMs"`
}
