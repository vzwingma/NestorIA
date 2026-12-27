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
	ID    string        `json:"id"`
	Alias string        `json:"alias,omitempty"`
	Nom   string        `json:"nom"`
	Quand []Declencheur `json:"quand"`
	// Rejeu : phases où un changement de présence, de mode ou d'Été
	// réévalue le scénario (E03 AD-21).
	Rejeu   []string    `json:"rejeu,omitempty"`
	Si      *Conditions `json:"si,omitempty"`
	Actions []Action    `json:"actions"`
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
	Mode     string   `json:"mode,omitempty"`
	Ete      string   `json:"ete,omitempty"`
	Phases   []string `json:"phases,omitempty"`
	Avant    string   `json:"avant,omitempty"`
	Minute   Heure    `json:"-"` // heure de « Avant »
}

// Contexte : la présence, le mode et l'Été du moment. Une valeur vide ne
// remplit aucune condition.
type Contexte struct {
	Presence, Mode, Ete string
}

// Remplies : la présence, le mode et l'Été demandés. Les phases et « avant »
// dépendent de l'heure, évaluées par le moteur.
func (c Conditions) Remplies(x Contexte) bool {
	return (c.Presence == "" || c.Presence == x.Presence) &&
		(c.Mode == "" || c.Mode == x.Mode) && (c.Ete == "" || c.Ete == x.Ete)
}

// Variante d'une valeur : la première dont toutes les conditions sont vraies
// l'emporte sur la valeur de base (E03 AD-19).
type Variante struct {
	Si       Conditions `json:"si"`
	Position *int       `json:"position,omitempty"`
	Consigne *float64   `json:"consigne,omitempty"`
}

// Action sur une lumière, un volet, un thermostat ou un groupe.
type Action struct {
	EquipementID      string     `json:"equipementId,omitempty"`
	GroupeID          string     `json:"groupeId,omitempty"`
	Marche            *bool      `json:"marche,omitempty"`
	Niveau            *int       `json:"niveau,omitempty"`
	Position          *int       `json:"position,omitempty"`
	Consigne          *float64   `json:"consigne,omitempty"`
	Variantes         []Variante `json:"variantes,omitempty"`
	SeulementAllumees bool       `json:"seulementAllumees,omitempty"`
	// SansRefermer et SansRouvrir bornent un volet : il n'est pas commandé
	// s'il est déjà plus ouvert, ou plus fermé (AD-20).
	SansRefermer bool `json:"sansRefermer,omitempty"`
	SansRouvrir  bool `json:"sansRouvrir,omitempty"`
	// Inverser éteint la cible si une de ses lumières est allumée, sinon
	// l'allume (E04 AD-6).
	Inverser bool `json:"inverser,omitempty"`
	// ValeurRetenue est calculée à la lecture, pour les volets et le
	// chauffage (E03-REQ-61).
	ValeurRetenue any `json:"valeurRetenue,omitempty"`
}

// Commande de l'action : la capacité et sa valeur de base, à calculer selon
// l'état des lumières pour « inverser ».
func (a Action) Commande() (Capacite, any) {
	switch {
	case a.Niveau != nil:
		return Niveau, *a.Niveau
	case a.Position != nil:
		return Position, *a.Position
	case a.Consigne != nil:
		return Consigne, *a.Consigne
	}
	return Marche, a.Marche != nil && *a.Marche
}

// Retenue : la capacité et la valeur que donne le contexte.
func (a Action) Retenue(x Contexte) (Capacite, any) {
	for _, v := range a.Variantes {
		if !v.Si.Remplies(x) {
			continue
		}
		if v.Position != nil {
			return Position, *v.Position
		}
		if v.Consigne != nil {
			return Consigne, *v.Consigne
		}
	}
	return a.Commande()
}

// Ordre envoyé à une cible, ou qui le serait au prochain déclenchement.
type Ordre struct {
	EquipementID string   `json:"equipementId,omitempty"`
	GroupeID     string   `json:"groupeId,omitempty"`
	Capacite     Capacite `json:"capacite"`
	Valeur       any      `json:"valeur"`
	// Echecs : les équipements qui n'ont pas suivi.
	Echecs []string `json:"echecs,omitempty"`
}

// Declenchement prévu d'un scénario.
type Declenchement struct {
	Declencheur string    `json:"declencheur"`
	PrevueLe    time.Time `json:"prevueLe"`
	// Actions : les ordres que donnent la présence, le mode et l'Été du
	// moment ; absent quand ils dépendent de l'état des lumières (E03 AD-52).
	Actions *[]Ordre `json:"actions,omitempty"`
	Motif   string   `json:"motif,omitempty"`
}

// Execution : dernier déclenchement d'un scénario.
type Execution struct {
	Declencheur string    `json:"declencheur"`
	PrevueLe    time.Time `json:"prevueLe"`
	Heure       time.Time `json:"heure"`
	Resultat    string    `json:"resultat"`
	Motif       string    `json:"motif,omitempty"`
	// Actions : les ordres envoyés, liste vide si aucun ; absent pour une
	// exécution notée avant leur enregistrement (E03 AD-51).
	Actions *[]Ordre `json:"actions,omitempty"`
}

// PhaseDuCycle : heure prévue d'une phase du cycle en cours (E03-REQ-57).
type PhaseDuCycle struct {
	Valeur string    `json:"valeur"`
	Debut  time.Time `json:"debut"`
}
