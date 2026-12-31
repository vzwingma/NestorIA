package modele

import "time"

// MesureLinky : la mesure technique du relevé de consommation (E08 AD-7).
const MesureLinky = "linky"

// Tarif de l'électricité, TTC, en vigueur à partir d'un jour (E08 AD-6).
type Tarif struct {
	Depuis string // AAAA-MM-JJ
	KwhEur float64
	// AbonnementAnEur ; nil s'il n'est pas connu.
	AbonnementAnEur *float64
}

// Energie consommée sur une période, par intervalle (E08 AD-5).
type Energie struct {
	Periode string      `json:"periode"`
	De      time.Time   `json:"de"`
	A       time.Time   `json:"a"`
	Pas     string      `json:"pas"`
	Debuts  []time.Time `json:"debuts"`
	// Wh : nil sans aucune donnée. Eur : nil aussi si un jour connu est sans tarif.
	Wh    []*int       `json:"wh"`
	Eur   []*float64   `json:"eur"`
	Total TotalEnergie `json:"total"`
	// Jours AAAA-MM-JJ, nil si rien n'est encore connu.
	Premiere     *string `json:"premiere"`
	Derniere     *string `json:"derniere"`
	DetailDepuis *string `json:"detailDepuis"`
}

// TotalEnergie d'une période ; Jours : ceux qui sont finis.
type TotalEnergie struct {
	Wh            *int     `json:"wh"`
	Eur           *float64 `json:"eur"`
	AbonnementEur *float64 `json:"abonnementEur"`
	JoursConnus   int      `json:"joursConnus"`
	Jours         int      `json:"jours"`
}
