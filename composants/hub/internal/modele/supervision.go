package modele

import "time"

// Reglages de supervision, lus dans supervision.yaml (AD-41).
type Reglages struct {
	Zigbee      SeuilsZigbee
	RaspberryPi SeuilsRaspberryPi
	// HeureSauvegarde : heure UTC de la sauvegarde quotidienne, depuis minuit.
	HeureSauvegarde time.Duration
	// Coordinateur Zigbee ; nil s'il n'est pas placé.
	Coordinateur *Coordinateur
	// Ouvertures surveillées (E03 AD-40).
	Ouvertures []Ouverture
}

// Ouverture surveillée : ses délais se comptent depuis l'ouverture (E03 AD-40).
type Ouverture struct {
	EquipementID string
	Alerte       time.Duration
	Rappels      []time.Duration // croissants, au-delà de Alerte
	// AttenteRetour laisse un téléphone retrouver le Wi-Fi avant de signaler un
	// passage maison vide (E03 AD-48) ; nulle, il est signalé aussitôt.
	AttenteRetour time.Duration
}

// SeuilsZigbee : seuils des alertes d'équipement (AD-33).
type SeuilsZigbee struct {
	PileFaiblePct           int
	LienFaibleLqi           int
	SilenceClimat           time.Duration
	SilenceOuverture        time.Duration
	LumiereHorsReseauDelais time.Duration
}

// SeuilsRaspberryPi : seuils du Raspberry Pi (AD-35).
type SeuilsRaspberryPi struct {
	MemoirePct, ProcesseurPct, TemperatureC, DisquePct int
}

// Sante d'un équipement, telle que la passerelle la connaît (AD-32).
type Sante struct {
	Joignable        bool
	Pile             *int      // nil : la passerelle n'en donne pas
	DerniereEmission time.Time // zéro : inconnue
}

// Genres de nœud du maillage.
const (
	NoeudCoordinateur = "coordinateur"
	NoeudEquipement   = "equipement"
	NoeudInconnu      = "inconnu"
)

// Noeud du maillage Zigbee.
type Noeud struct {
	ID           string `json:"id"`
	Genre        string `json:"genre"`
	EquipementID string `json:"equipementId,omitempty"`
}

// Lien orienté, avec la qualité reçue par sa source.
type Lien struct {
	Source string `json:"source"`
	Cible  string `json:"cible"`
	Lqi    int    `json:"lqi"`
}

// Maillage relevé par une passerelle.
type Maillage struct {
	ReleveLe time.Time `json:"releveLe"`
	Noeuds   []Noeud   `json:"noeuds"`
	Liens    []Lien    `json:"liens"`
}
