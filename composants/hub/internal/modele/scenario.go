package modele

import "time"

// États d'un scénario (E03 AD-14).
const (
	ScenarioActif   = "actif"
	ScenarioInactif = "inactif"
)

// Scenario déclaré dans scenarios.yaml (E03 AD-9) : des déclencheurs, des
// conditions et des actions, en vocabulaire fermé. Les champs JSON reprennent
// ceux du fichier.
type Scenario struct {
	ID      string        `json:"id"`
	Alias   string        `json:"alias,omitempty"`
	Nom     string        `json:"nom"`
	Quand   []Declencheur `json:"quand"`
	Si      *Conditions   `json:"si,omitempty"`
	Actions []Action      `json:"actions"`
}

// Appuis d'un bouton (E04 AD-6).
const (
	AppuiSimple = "simple"
	AppuiDouble = "double"
)

// Declencheur : une phase, une heure, un lever, une présence, ou un bouton avec
// son appui.
type Declencheur struct {
	Phase    string `json:"phase,omitempty"`
	Heure    string `json:"heure,omitempty"` // « HH:MM », heure locale
	Lever    *Lever `json:"lever,omitempty"`
	Presence string `json:"presence,omitempty"`
	Bouton   string `json:"bouton,omitempty"` // équipement de type bouton
	Appui    string `json:"appui,omitempty"`  // « simple » ou « double »
	// Minute est l'heure de « Heure » depuis minuit.
	Minute Heure `json:"-"`
}

// Libelle du déclencheur dans le journal et l'API.
func (d Declencheur) Libelle() string {
	switch {
	case d.Phase != "":
		return "phase:" + d.Phase
	case d.Heure != "":
		return "heure:" + d.Heure
	case d.Lever != nil:
		return "lever"
	case d.Bouton != "":
		return "bouton:" + d.Appui
	}
	return "presence:" + d.Presence
}

// Lever : minutes après le lever du soleil, au jour le plus court et au jour
// le plus long (même règle progressive que le coucher, E03 AD-4).
type Lever struct {
	Hiver int `json:"hiver"`
	Ete   int `json:"ete"`
}

// Conditions : toutes celles qui sont présentes doivent être vraies.
type Conditions struct {
	Presence string   `json:"presence,omitempty"`
	Phases   []string `json:"phases,omitempty"`
	Avant    string   `json:"avant,omitempty"`
	Minute   Heure    `json:"-"` // heure de « Avant »
}

// Action sur une lumière ou un groupe de lumières.
type Action struct {
	EquipementID      string `json:"equipementId,omitempty"`
	GroupeID          string `json:"groupeId,omitempty"`
	Marche            *bool  `json:"marche,omitempty"`
	Niveau            *int   `json:"niveau,omitempty"`
	SeulementAllumees bool   `json:"seulementAllumees,omitempty"`
	// Inverser éteint la cible si une de ses lumières est allumée, sinon
	// l'allume (E04 AD-6).
	Inverser bool `json:"inverser,omitempty"`
}

// Commande de l'action : la capacité et sa valeur, à calculer selon l'état des
// lumières pour « inverser ».
func (a Action) Commande() (Capacite, any) {
	if a.Niveau != nil {
		return Niveau, *a.Niveau
	}
	return Marche, a.Marche != nil && *a.Marche
}

// Declenchement prévu d'un scénario.
type Declenchement struct {
	Declencheur string    `json:"declencheur"`
	PrevueLe    time.Time `json:"prevueLe"`
}

// Execution : dernier déclenchement d'un scénario.
type Execution struct {
	Declencheur string    `json:"declencheur"`
	PrevueLe    time.Time `json:"prevueLe"`
	Heure       time.Time `json:"heure"`
	Resultat    string    `json:"resultat"`
	Motif       string    `json:"motif,omitempty"`
}

// PhaseDuCycle : heure prévue d'une phase du cycle en cours (E03-REQ-57).
type PhaseDuCycle struct {
	Valeur string    `json:"valeur"`
	Debut  time.Time `json:"debut"`
}
