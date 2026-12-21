package modele

// Famille d'un groupe : elle fixe les types admis et les capacités communes
// (AD-18).
type Famille string

// Familles de l'epic E01 (volets arrive avec le type volet, en E02).
const (
	FamilleLumieres Famille = "lumieres"
	FamillePrises   Famille = "prises"
)

var typesDeFamille = map[Famille][]Type{
	FamilleLumieres: {Lumiere, LumiereSwitch},
	FamillePrises:   {Prise},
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

// EtatMarche d'un groupe : allumé si au moins un équipement l'est, mixte s'ils
// diffèrent (AD-19).
type EtatMarche struct {
	Valeur bool `json:"valeur"`
	Mixte  bool `json:"mixte"`
}

// EtatNiveau d'un groupe : la valeur commune, sinon le minimum et le maximum.
type EtatNiveau struct {
	Mixte  bool `json:"mixte"`
	Valeur *int `json:"valeur,omitempty"`
	Min    *int `json:"min,omitempty"`
	Max    *int `json:"max,omitempty"`
}

// EtatGroupe : une capacité sans aucune valeur connue en est absente.
type EtatGroupe struct {
	Marche *EtatMarche `json:"marche,omitempty"`
	Niveau *EtatNiveau `json:"niveau,omitempty"`
}

// CalculerEtatGroupe déduit l'état d'un groupe des instantanés de ses
// équipements finals, sans rien commander (E01-REQ-14) : seuls les équipements
// disponibles comptent, les autres sont renvoyés dans indisponibles (AD-19).
func CalculerEtatGroupe(g Groupe, lire func(id string) Instantane) (e EtatGroupe, indisponibles []string) {
	indisponibles = []string{}
	var marches []bool
	var niveaux []int
	for _, id := range g.EquipementIDs {
		inst := lire(id)
		if inst.Disponibilite != Disponible {
			indisponibles = append(indisponibles, id)
			continue
		}
		if b, ok := inst.Etat[Marche].(bool); ok {
			marches = append(marches, b)
		}
		if n, ok := inst.Etat[Niveau].(int); ok {
			niveaux = append(niveaux, n)
		}
	}
	if len(marches) > 0 {
		m := EtatMarche{}
		for _, b := range marches {
			m.Valeur = m.Valeur || b
			m.Mixte = m.Mixte || b != marches[0]
		}
		e.Marche = &m
	}
	if len(niveaux) > 0 && g.Commandable(Niveau) {
		lo, hi := niveaux[0], niveaux[0]
		for _, n := range niveaux {
			lo, hi = min(lo, n), max(hi, n)
		}
		if lo == hi {
			e.Niveau = &EtatNiveau{Valeur: &lo}
		} else {
			e.Niveau = &EtatNiveau{Mixte: true, Min: &lo, Max: &hi}
		}
	}
	return e, indisponibles
}
