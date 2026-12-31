package config

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// FichierEnergie : le tarif de l'électricité (E08 AD-6).
const FichierEnergie = "energie.yaml"

// Au-delà, c'est une faute de frappe (des centimes, ou un prix au MWh).
const (
	kwhMaxEur        = 2
	abonnementMaxEur = 2000
)

type fichierEnergie struct {
	Tarifs *[]struct {
		Depuis          string   `yaml:"depuis"`
		KwhEur          float64  `yaml:"kwhEur"`
		AbonnementAnEur *float64 `yaml:"abonnementAnEur"`
	} `yaml:"tarifs"`
}

// chargerEnergie lit energie.yaml, obligatoire ; la liste peut être vide.
func chargerEnergie(dir string, cfg *Config, h hash.Hash) error {
	var f fichierEnergie
	chemin := filepath.Join(dir, FichierEnergie)
	lignes, err := lire(chemin, "tarifs", &f, cfg, h)
	if err != nil {
		return err
	}
	if f.Tarifs == nil {
		return &Erreur{chemin, 0, errors.New("liste « tarifs » absente (« tarifs: [] » si aucun)")}
	}
	avant := ""
	for i, t := range *f.Tarifs {
		ko := func(format string, a ...any) error {
			return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("tarif n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if _, err := time.Parse(time.DateOnly, t.Depuis); err != nil {
			return ko("depuis %q illisible (attendu : \"AAAA-MM-JJ\")", t.Depuis)
		}
		if t.Depuis <= avant {
			return ko("depuis %q : les tarifs vont du plus ancien au plus récent, une date chacun", t.Depuis)
		}
		if !(t.KwhEur > 0 && t.KwhEur <= kwhMaxEur) {
			return ko("kwhEur attend un prix en euros par kWh, de 0 (exclu) à %d", kwhMaxEur)
		}
		if a := t.AbonnementAnEur; a != nil && !(*a >= 0 && *a <= abonnementMaxEur) {
			return ko("abonnementAnEur attend un prix en euros par an, de 0 à %d", abonnementMaxEur)
		}
		avant = t.Depuis
		cfg.Tarifs = append(cfg.Tarifs, modele.Tarif{Depuis: t.Depuis, KwhEur: t.KwhEur, AbonnementAnEur: t.AbonnementAnEur})
	}
	return nil
}
