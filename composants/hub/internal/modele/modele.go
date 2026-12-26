// Package modele porte le modèle d'équipement unifié du hub (E01-REQ-03,
// E01-REQ-04), documenté dans docs/hub/modele-donnees.md : chaque équipement
// expose les mêmes capacités, quel que soit son protocole, et tout objet est
// désigné par un UUID immuable.
package modele

import (
	"fmt"
	"regexp"
	"time"
)

// Capacite est le nom commun d'une capacité, identique pour tous les protocoles.
type Capacite string

// Capacités communes (E01-REQ-04).
const (
	Marche      Capacite = "marche"      // booléen : allumé / éteint
	Niveau      Capacite = "niveau"      // entier 0-100 %, mémorisé
	Ouvert      Capacite = "ouvert"      // booléen : ouvert / fermé
	Position    Capacite = "position"    // entier 0-100 %, mémorisée, 100 = ouvert en grand
	Consigne    Capacite = "consigne"    // décimal 10-30 °C
	Temperature Capacite = "temperature" // décimal °C (lecture seule)
	Humidite    Capacite = "humidite"    // décimal % (lecture seule)
	// Regime : mode d'un thermostat, choisi hors du hub (lecture seule, E02 AD-13).
	Regime Capacite = "regime" // normal, hors_gel, arret
)

// Toutes liste les capacités communes dans un ordre stable.
var Toutes = []Capacite{Marche, Niveau, Ouvert, Position, Consigne, Temperature, Humidite, Regime}

// Valeurs de la capacité « regime ».
const (
	RegimeNormal  = "normal"
	RegimeHorsGel = "hors_gel"
	RegimeArret   = "arret"
)

// Connue indique si le nom désigne une capacité commune.
func (c Capacite) Connue() bool {
	for _, k := range Toutes {
		if k == c {
			return true
		}
	}
	return false
}

// Type d'équipement.
type Type string

// Types d'équipement.
const (
	Lumiere          Type = "lumiere"
	LumiereSwitch    Type = "lumiere_switch"
	Prise            Type = "prise"
	CapteurClimat    Type = "capteur_climat"
	CapteurOuverture Type = "capteur_ouverture"
	// Bouton : sans capacité ni commande, seulement supervisé (AD-43).
	Bouton Type = "bouton"
	Volet  Type = "volet" // E02 AD-9
	// Thermostat : seule la consigne se commande (E02 AD-13).
	Thermostat Type = "thermostat"
)

// definition d'un type : ses capacités et celles qui se commandent.
type definition struct {
	capacites    []Capacite
	commandables []Capacite
}

var types = map[Type]definition{
	Lumiere:          {[]Capacite{Marche, Niveau}, []Capacite{Marche, Niveau}},
	LumiereSwitch:    {[]Capacite{Marche}, []Capacite{Marche}},
	Prise:            {[]Capacite{Marche}, []Capacite{Marche}},
	CapteurClimat:    {[]Capacite{Temperature, Humidite}, nil},
	CapteurOuverture: {[]Capacite{Ouvert}, nil},
	Bouton:           {nil, nil},
	Volet:            {[]Capacite{Ouvert, Position}, []Capacite{Ouvert, Position}},
	Thermostat:       {[]Capacite{Consigne, Temperature, Regime}, []Capacite{Consigne}},
}

// TypesConnus liste les types dans un ordre stable (messages d'erreur, documentation).
var TypesConnus = []Type{Lumiere, LumiereSwitch, Prise, CapteurClimat, CapteurOuverture, Bouton, Volet, Thermostat}

// CapacitesDe renvoie les capacités d'un type, ou une erreur si le type est inconnu.
func CapacitesDe(t Type) ([]Capacite, error) {
	d, ok := types[t]
	if !ok {
		return nil, fmt.Errorf("type d'équipement inconnu %q (attendu : %v)", t, TypesConnus)
	}
	return append([]Capacite{}, d.capacites...), nil
}

// Disponibilite d'un équipement.
type Disponibilite string

// Valeurs de disponibilité.
const (
	Disponible  Disponibilite = "disponible"
	Injoignable Disponibilite = "injoignable"
	Inconnue    Disponibilite = "inconnue"
)

var reUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// EstUUID indique si s est un UUID canonique (minuscules).
func EstUUID(s string) bool { return reUUID.MatchString(s) }

// Piece de la maison.
type Piece struct {
	ID    string `json:"id"`
	Alias string `json:"alias,omitempty"`
	Nom   string `json:"nom"`
	Ordre int    `json:"ordre"`
	// Plan : place de la pièce sur le plan de l'appartement (E06 AD-11) ; nil
	// si elle n'en a pas.
	Plan *Plan `json:"plan,omitempty"`
}

// Point sur la carte Zigbee, en % de la pièce depuis son coin haut gauche
// (E06 AD-25).
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Coordinateur : la place de la passerelle Zigbee sur la carte.
type Coordinateur struct {
	PieceID string `json:"pieceId"`
	Plan    Point  `json:"plan"`
}

// Plan d'une pièce : coin haut gauche et taille, en % du plan.
type Plan struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Largeur int `json:"largeur"`
	Hauteur int `json:"hauteur"`
}

// Couleur d'accent d'un profil (E06 AD-10).
type Couleur string

// Couleurs admises.
const (
	Jaune Couleur = "jaune"
	Bleu  Couleur = "bleu"
)

// Role d'une personne, du plus bas au plus élevé (E06 AD-61).
type Role string

// Rôles, tels qu'écrits dans les jetons.
const (
	Invite         Role = "invite"
	Utilisateur    Role = "utilisateur"
	Administrateur Role = "admin"
)

// rang : un rôle inconnu vaut celui d'un invité.
func (r Role) rang() int {
	switch r {
	case Administrateur:
		return 2
	case Utilisateur:
		return 1
	}
	return 0
}

// Suffit dit si le rôle atteint le minimum demandé ; un minimum inconnu ou
// absent réserve à l'administrateur (AD-63).
func (r Role) Suffit(minimal Role) bool {
	if minimal != Invite && minimal != Utilisateur {
		minimal = Administrateur
	}
	return r.rang() >= minimal.rang()
}

// PlusBas des deux rôles (AD-62).
func PlusBas(a, b Role) Role {
	switch min(a.rang(), b.rang()) {
	case 2:
		return Administrateur
	case 1:
		return Utilisateur
	}
	return Invite
}

// Profil d'une personne, retrouvé par le sujet de son jeton (E06 AD-10, AD-61).
type Profil struct {
	ID      string
	Alias   string
	Sujet   string
	Couleur Couleur
	Role    Role
}

// Profils de la maison.
type Profils []Profil

// De rend le profil de cette personne ; sans profil déclaré, celui d'un invité.
func (l Profils) De(sujet string) Profil {
	for _, p := range l {
		if p.Sujet == sujet {
			return p
		}
	}
	return Profil{Role: Invite}
}

// Equipement décrit un équipement déclaré (E01-REQ-03).
type Equipement struct {
	ID        string
	Alias     string
	Nom       string
	PieceID   string
	Type      Type
	Protocole string
	Adresse   string // valeur de la clé d'adresse du protocole (ex. friendly_name Zigbee2MQTT)
	Murale    bool
	Capacites []Capacite
	// Plan : place sur la carte Zigbee ; nil si la configuration n'en donne pas.
	Plan *Point
}

// A indique si l'équipement possède la capacité.
func (e Equipement) A(c Capacite) bool {
	for _, k := range e.Capacites {
		if k == c {
			return true
		}
	}
	return false
}

// Commandable indique si la capacité se commande sur cet équipement.
func (e Equipement) Commandable(c Capacite) bool {
	for _, k := range types[e.Type].commandables {
		if k == c {
			return true
		}
	}
	return false
}

// Etat est l'état courant d'un équipement : valeur par capacité.
type Etat map[Capacite]any

// Instantane est l'état d'un équipement à un instant.
type Instantane struct {
	Etat          Etat
	Disponibilite Disponibilite
	MisAJour      time.Time // dernier message reçu de l'équipement ; zéro si aucun
	// Mouvement en cours d'un volet, jamais conservé ; nil à l'arrêt (E02 AD-5).
	Mouvement *Mouvement
	// Demande en attente sur un thermostat, jamais conservée (E02 AD-14).
	Demande *Demande
	// PositionMemorisee d'un volet, rendue par « ouvrir » ; nil sans mémoire
	// (E02 AD-7).
	PositionMemorisee *int
}

// Demande : valeur acceptée par la passerelle, pas encore confirmée par
// l'équipement (E02 AD-14).
type Demande struct {
	Capacite Capacite  `json:"capacite"`
	Valeur   float64   `json:"valeur"`
	Depuis   time.Time `json:"depuis"`
}

// Mouvement d'un volet : la position visée et l'heure à laquelle la passerelle
// a accepté la commande.
type Mouvement struct {
	Cible  int       `json:"cible"`
	Depuis time.Time `json:"depuis"`
}
