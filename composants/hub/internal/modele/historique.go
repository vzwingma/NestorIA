package modele

import "time"

// MesureHistorique : la mesure technique de l'historique (E05 AD-78).
const MesureHistorique = "historique"

// DemandeHistorique : une lecture, telle que reçue (E05 AD-75).
type DemandeHistorique struct {
	Series  []string // « <uuid>.<capacite> » ou « raspberry_pi.<champ> »
	Periode string   // jour, semaine, mois ou annee
	Date    string   // AAAA-MM-JJ, à l'heure de la maison
	Pas     string   // facultatif
	Role    Role     // rôle appliqué à l'appelant
}

// Historique : une période résumée par intervalles.
type Historique struct {
	Periode string        `json:"periode"`
	De      time.Time     `json:"de"`
	A       time.Time     `json:"a"`
	Pas     string        `json:"pas"`
	Debuts  []time.Time   `json:"debuts"`
	Series  []SerieResume `json:"series"`
}

// SerieResume : une valeur par intervalle, nil sans donnée. Min et Max manquent
// avec un pas demandé, Nombre hors des booléens.
type SerieResume struct {
	Serie    string     `json:"serie"`
	Unite    string     `json:"unite"`
	Premiere *time.Time `json:"premiere"`
	Moy      []*float64 `json:"moy"`
	Min      []*float64 `json:"min,omitempty"`
	Max      []*float64 `json:"max,omitempty"`
	Nombre   []*int     `json:"nombre,omitempty"`
}

// Motifs de refus d'une lecture de l'historique.
const (
	HistoriqueInvalide    = "requete_invalide"
	HistoriqueInterdit    = "role_insuffisant"
	SerieInconnue         = "serie_inconnue"
	HistoriqueInjoignable = "historique_injoignable"
)

// RefusHistorique : la lecture n'a pas eu lieu ; Detail peut être montré.
type RefusHistorique struct{ Motif, Detail string }

func (r *RefusHistorique) Error() string { return r.Motif + " : " + r.Detail }
