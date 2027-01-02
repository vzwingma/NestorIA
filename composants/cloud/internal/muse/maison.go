package muse

import (
	"encoding/json"
	"slices"
	"time"
)

// cheminMaison : la seule lecture faite au hub (E09 AD-15).
const cheminMaison = "/api/v1/maison"

// Droits de commande, un par famille (E09 AD-25).
const (
	droitLumieres = "lumieres"
	droitVolets   = "volets"
)

// etatHub : les seuls champs lus dans la réponse du hub. Tout le reste, champ
// ajouté plus tard compris, est ignoré (E09 AD-16).
type etatHub struct {
	Pieces []struct {
		ID  string `json:"id"`
		Nom string `json:"nom"`
	} `json:"pieces"`
	Equipements []struct {
		ID            string `json:"id"`
		Nom           string `json:"nom"`
		PieceID       string `json:"pieceId"`
		Type          string `json:"type"`
		Disponibilite string `json:"disponibilite"`
		Etat          struct {
			Marche      *bool    `json:"marche"`
			Niveau      *float64 `json:"niveau"`
			Position    *float64 `json:"position"`
			Ouvert      *bool    `json:"ouvert"`
			Consigne    *float64 `json:"consigne"`
			Temperature *float64 `json:"temperature"`
			Regime      string   `json:"regime"`
		} `json:"etat"`
		MisAJour  *time.Time `json:"misAJour"`
		Mouvement *struct {
			Cible int `json:"cible"`
		} `json:"mouvement"`
	} `json:"equipements"`
	Groupes []struct {
		ID      string `json:"id"`
		Nom     string `json:"nom"`
		Famille string `json:"famille"`
	} `json:"groupes"`
	CoupeesAuMur []string `json:"coupeesAuMur"`
	Alertes      []struct {
		Type  string `json:"type"`
		Cible *struct {
			Genre string `json:"genre"`
			ID    string `json:"id"`
		} `json:"cible"`
		Etat      string     `json:"etat"`
		OuverteLe time.Time  `json:"ouverteLe"`
		Depuis    *time.Time `json:"depuis"`
	} `json:"alertes"`
}

// Maison : tout ce que Muse reçoit.
type Maison struct {
	Lumieres     []Lumiere     `json:"lumieres"`
	Volets       []Volet       `json:"volets" jsonschema:"volets roulants"`
	Ouvertures   []Ouverture   `json:"ouvertures" jsonschema:"fenêtres et porte"`
	Temperatures []Temperature `json:"temperatures"`
	Chauffage    []Chauffage   `json:"chauffage"`
	Alertes      []Alerte      `json:"alertes" jsonschema:"alertes en cours ; vide s'il n'y en a aucune"`
	Groupes      []Groupe      `json:"groupes,omitempty" jsonschema:"groupes que vous pouvez commander d'un coup"`
}

// Groupe de lumières ou de volets.
type Groupe struct {
	ID      string `json:"groupeId"`
	Nom     string `json:"nom"`
	Famille string `json:"famille" jsonschema:"lumieres ou volets"`
}

// Commun à tous les équipements transmis.
type Commun struct {
	ID        string     `json:"equipementId,omitempty" jsonschema:"seulement pour ce qui peut être commandé"`
	Nom       string     `json:"nom"`
	Piece     string     `json:"piece"`
	Joignable bool       `json:"joignable" jsonschema:"faux : la valeur est peut-être ancienne"`
	MesureeLe *time.Time `json:"mesureeLe,omitempty"`
}

// Lumiere, ou prise qui porte une lumière.
type Lumiere struct {
	Commun
	Allumee     *bool    `json:"allumee,omitempty" jsonschema:"absent si l'état est inconnu"`
	Intensite   *float64 `json:"intensite,omitempty" jsonschema:"en %, celle du prochain allumage si la lumière est éteinte"`
	CoupeeAuMur bool     `json:"coupeeAuMur,omitempty" jsonschema:"vrai : coupée à l'interrupteur, ce qui est normal"`
}

// Volet de la maison.
type Volet struct {
	Commun
	Position *float64 `json:"position,omitempty" jsonschema:"ouverture en %, 0 fermé, 100 ouvert ; absente si elle est inconnue"`
	VaVers   *int     `json:"vaVers,omitempty" jsonschema:"position visée, seulement pendant un mouvement"`
}

// Ouverture : une fenêtre ou la porte.
type Ouverture struct {
	Commun
	Ouverte *bool `json:"ouverte,omitempty" jsonschema:"absent si l'état est inconnu"`
}

// Temperature d'une pièce.
type Temperature struct {
	Commun
	Degres *float64 `json:"degres,omitempty" jsonschema:"en °C ; absent si elle est inconnue"`
}

// Chauffage : le thermostat.
type Chauffage struct {
	Commun
	Consigne *float64 `json:"consigne,omitempty" jsonschema:"température demandée, en °C"`
	Degres   *float64 `json:"degres,omitempty" jsonschema:"température mesurée par le thermostat, en °C"`
	Regime   string   `json:"regime,omitempty" jsonschema:"normal, hors_gel ou arret"`
}

// Alerte de la maison.
type Alerte struct {
	Equipement string    `json:"equipement"`
	Message    string    `json:"message"`
	Depuis     time.Time `json:"depuis"`
}

// phrases des alertes transmises. Les autres ne le sont pas : elles décrivent
// la technique, ou disent que la maison est vide (ouverture_maison_vide).
var phrases = map[string]string{
	"ouverture_oubliee":      "est restée ouverte",
	"equipement_muet":        "ne donne plus de nouvelles",
	"equipement_injoignable": "ne répond plus",
	"pile_faible":            "a une pile faible",
}

// filtrer garde les équipements et les alertes admis. Les identifiants ne sont
// donnés que pour les familles accordées (E09 AD-27).
func filtrer(corps json.RawMessage, droits []string) (Maison, error) {
	var h etatHub
	if err := json.Unmarshal(corps, &h); err != nil {
		return Maison{}, err
	}
	// Des listes vides plutôt qu'absentes : « aucune alerte » est une réponse.
	m := Maison{
		Lumieres: []Lumiere{}, Volets: []Volet{}, Ouvertures: []Ouverture{},
		Temperatures: []Temperature{}, Chauffage: []Chauffage{}, Alertes: []Alerte{},
	}
	pieces, noms := map[string]string{}, map[string]string{}
	for _, p := range h.Pieces {
		pieces[p.ID] = p.Nom
	}
	for _, e := range h.Equipements {
		noms[e.ID] = e.Nom
		c := Commun{ID: identifiant(e.ID, e.Type, droits), Nom: e.Nom, Piece: pieces[e.PieceID], Joignable: e.Disponibilite == "disponible", MesureeLe: e.MisAJour}
		switch e.Type {
		case "lumiere", "lumiere_switch":
			m.Lumieres = append(m.Lumieres, Lumiere{c, e.Etat.Marche, e.Etat.Niveau, slices.Contains(h.CoupeesAuMur, e.ID)})
		case "volet":
			v := Volet{Commun: c, Position: e.Etat.Position}
			if e.Mouvement != nil {
				v.VaVers = &e.Mouvement.Cible
			}
			m.Volets = append(m.Volets, v)
		case "capteur_ouverture":
			m.Ouvertures = append(m.Ouvertures, Ouverture{c, e.Etat.Ouvert})
		case "capteur_climat":
			m.Temperatures = append(m.Temperatures, Temperature{c, e.Etat.Temperature})
		case "thermostat":
			m.Chauffage = append(m.Chauffage, Chauffage{c, e.Etat.Consigne, e.Etat.Temperature, e.Etat.Regime})
		}
	}
	for _, g := range h.Groupes {
		if slices.Contains(droits, g.Famille) && (g.Famille == droitLumieres || g.Famille == droitVolets) {
			m.Groupes = append(m.Groupes, Groupe{g.ID, g.Nom, g.Famille})
		}
	}
	m.Alertes = append(m.Alertes, h.alertes(noms)...)
	return m, nil
}

func identifiant(id, type_ string, droits []string) string {
	famille := map[string]string{"lumiere": droitLumieres, "lumiere_switch": droitLumieres, "volet": droitVolets}[type_]
	if famille != "" && slices.Contains(droits, famille) {
		return id
	}
	return ""
}

// alertes en cours admises, la plus ancienne d'abord.
func (h etatHub) alertes(noms map[string]string) []Alerte {
	var out []Alerte
	for _, a := range h.Alertes {
		phrase, admise := phrases[a.Type]
		if !admise || a.Etat != "ouverte" || a.Cible == nil || a.Cible.Genre != "equipement" || noms[a.Cible.ID] == "" {
			continue
		}
		depuis := a.OuverteLe
		if a.Depuis != nil {
			depuis = *a.Depuis
		}
		nom := noms[a.Cible.ID]
		out = append(out, Alerte{Equipement: nom, Message: nom + " " + phrase + ".", Depuis: depuis})
	}
	slices.SortFunc(out, func(a, b Alerte) int { return a.Depuis.Compare(b.Depuis) })
	return out
}
