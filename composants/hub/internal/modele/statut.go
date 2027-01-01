package modele

import "time"

// Statut publié (E01-REQ-49) ; le détail propre à une clé est facultatif (AD-39).
type Statut struct {
	Cle         string               `json:"cle"`
	Nom         string               `json:"nom"`
	Valeur      string               `json:"valeur"`
	Depuis      *time.Time           `json:"depuis,omitempty"`
	MisAJour    *time.Time           `json:"misAJour,omitempty"`
	Telephones  *Telephones          `json:"telephones,omitempty"`
	Equipements *ComptageEquipements `json:"equipements,omitempty"`
	Prochaine   *Prochaine           `json:"prochaine,omitempty"`
}

// Telephones : nombres seulement, jamais lesquels.
type Telephones struct {
	Declares  int `json:"declares"`
	Connectes int `json:"connectes"`
}

// Prochaine : la phase qui suit et son heure prévue (statut « phase »).
type Prochaine struct {
	Valeur   string    `json:"valeur"`
	PrevueLe time.Time `json:"prevueLe"`
}

// ComptageEquipements du statut equipements_connectes (E01-REQ-50).
type ComptageEquipements struct {
	Declares    int `json:"declares"`
	Connectes   int `json:"connectes"`
	CoupesAuMur int `json:"coupesAuMur"`
}

// Mesure technique publiée (E01-REQ-49).
type Mesure struct {
	Cle        string     `json:"cle"`
	Nom        string     `json:"nom"`
	Etat       string     `json:"etat,omitempty"`
	Connexion  string     `json:"connexion,omitempty"`
	VersionAPI string     `json:"versionApi,omitempty"`
	Depuis     *time.Time `json:"depuis,omitempty"`
	MisAJour   *time.Time `json:"misAJour,omitempty"`
	Pi         *MesuresPi `json:"pi,omitempty"`
	// SauvegardeLe : « nas » seule, dernière sauvegarde réussie.
	SauvegardeLe *time.Time `json:"sauvegardeLe,omitempty"`
	// EnAttente et Base : « historique » seule (E06 AD-104).
	EnAttente *int           `json:"enAttente,omitempty"`
	Base      *PlaceDeLaBase `json:"base,omitempty"`
}

// PlaceDeLaBase : la place prise dans MongoDB, comme la compte l'offre gratuite
// (données non compressées et index).
type PlaceDeLaBase struct {
	UtiliseOctets int64     `json:"utiliseOctets"`
	OffertsOctets int64     `json:"offertsOctets"`
	ReleveLe      time.Time `json:"releveLe"`
}

// MesuresPi : dernier relevé du Raspberry Pi ; une mesure illisible est
// absente (AD-35).
type MesuresPi struct {
	MemoirePct           *int     `json:"memoirePct,omitempty"`
	MemoireDisponibleMo  *int     `json:"memoireDisponibleMo,omitempty"`
	MemoireDisponibleMin *int     `json:"memoireDisponibleMinMo,omitempty"` // depuis le démarrage (AD-40)
	ProcesseurPct        *int     `json:"processeurPct,omitempty"`
	TemperatureC         *float64 `json:"temperatureC,omitempty"`
	DisquePct            *int     `json:"disquePct,omitempty"`
}
