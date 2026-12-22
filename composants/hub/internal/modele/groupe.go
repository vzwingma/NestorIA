package modele

import "slices"

// Famille d'un groupe : elle fixe les types admis et les capacités communes
// (AD-18).
type Famille string

// Familles de groupes.
const (
	FamilleLumieres Famille = "lumieres"
	FamillePrises   Famille = "prises"
	FamilleVolets   Famille = "volets"
)

var typesDeFamille = map[Famille][]Type{
	FamilleLumieres: {Lumiere, LumiereSwitch},
	FamillePrises:   {Prise},
	FamilleVolets:   {Volet},
}

// FamillesConnues liste les familles dans un ordre stable (messages d'erreur).
var FamillesConnues = []Famille{FamilleLumieres, FamillePrises, FamilleVolets}

// Capacites d'un groupe de la famille (AD-18, E02 AD-9) ; variable : au moins
// un équipement final a un niveau.
func (f Famille) Capacites(variable bool) []Capacite {
	switch {
	case f == FamilleVolets:
		return []Capacite{Ouvert, Position}
	case variable:
		return []Capacite{Marche, Niveau}
	}
	return []Capacite{Marche}
}

// Connue indique si la famille est prise en charge.
func (f Famille) Connue() bool { return typesDeFamille[f] != nil }

// Admet indique si un équipement de ce type peut être membre d'un groupe de la famille.
func (f Famille) Admet(t Type) bool {
	for _, k := range typesDeFamille[f] {
		if k == t {
			return true
		}
	}
	return false
}

// Groupe d'équipements ou de groupes commandé d'un coup (E01-REQ-12).
type Groupe struct {
	ID      string   `json:"id"`
	Alias   string   `json:"alias,omitempty"`
	Nom     string   `json:"nom"`
	Famille Famille  `json:"famille"`
	PieceID string   `json:"pieceId,omitempty"`
	Membres []string `json:"membres"` // tels que déclarés : équipements ou groupes
	// EquipementIDs : équipements finals, sans doublon, dans l'ordre des membres.
	EquipementIDs []string   `json:"equipementIds"`
	Capacites     []Capacite `json:"capacites"`
}

// Commandable indique si la capacité se commande sur ce groupe.
func (g Groupe) Commandable(c Capacite) bool {
	for _, k := range g.Capacites {
		if k == c {
			return true
		}
	}
	return false
}

// EtatMarche d'un groupe (« marche » ou « ouvert ») : allumé ou ouvert si au
// moins un équipement l'est, mixte s'ils diffèrent (AD-19).
type EtatMarche struct {
	Valeur bool `json:"valeur"`
	Mixte  bool `json:"mixte"`
}

// EtatNiveau d'un groupe (« niveau » ou « position ») : la valeur commune, sinon le minimum et le maximum.
type EtatNiveau struct {
	Mixte  bool `json:"mixte"`
	Valeur *int `json:"valeur,omitempty"`
	Min    *int `json:"min,omitempty"`
	Max    *int `json:"max,omitempty"`
}

// EtatGroupe : une capacité sans aucune valeur connue en est absente.
type EtatGroupe struct {
	Marche   *EtatMarche `json:"marche,omitempty"`
	Niveau   *EtatNiveau `json:"niveau,omitempty"`
	Ouvert   *EtatMarche `json:"ouvert,omitempty"`
	Position *EtatNiveau `json:"position,omitempty"`
}

// CalculerEtatGroupe déduit l'état d'un groupe des instantanés de ses
// équipements finals, sans rien commander (E01-REQ-14) : seuls les équipements
// disponibles comptent, les autres sont renvoyés dans indisponibles (AD-19).
func CalculerEtatGroupe(g Groupe, lire func(id string) Instantane) (e EtatGroupe, indisponibles []string) {
	indisponibles = []string{}
	binaires := map[Capacite][]bool{}
	entiers := map[Capacite][]int{}
	for _, id := range g.EquipementIDs {
		inst := lire(id)
		if inst.Disponibilite != Disponible {
			indisponibles = append(indisponibles, id)
			continue
		}
		for c, v := range inst.Etat {
			switch x := v.(type) {
			case bool:
				binaires[c] = append(binaires[c], x)
			case int:
				entiers[c] = append(entiers[c], x)
			}
		}
	}
	e.Marche, e.Ouvert = etatBinaire(binaires[Marche]), etatBinaire(binaires[Ouvert])
	if g.Commandable(Niveau) {
		e.Niveau = etatEntier(entiers[Niveau])
	}
	e.Position = etatEntier(entiers[Position])
	return e, indisponibles
}

func etatBinaire(valeurs []bool) *EtatMarche {
	if len(valeurs) == 0 {
		return nil
	}
	m := EtatMarche{}
	for _, b := range valeurs {
		m.Valeur = m.Valeur || b
		m.Mixte = m.Mixte || b != valeurs[0]
	}
	return &m
}

func etatEntier(valeurs []int) *EtatNiveau {
	if len(valeurs) == 0 {
		return nil
	}
	lo, hi := slices.Min(valeurs), slices.Max(valeurs)
	if lo == hi {
		return &EtatNiveau{Valeur: &lo}
	}
	return &EtatNiveau{Mixte: true, Min: &lo, Max: &hi}
}
