package config

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"
	"unicode/utf8"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type fichierMesures struct {
	Mesures *[]struct {
		Cle        string `yaml:"cle"`
		Nom        string `yaml:"nom"`
		NomFreebox string `yaml:"nomFreebox"`
	} `yaml:"mesures"`
}

// Clés de mesure technique admises (AD-30) ; « nas » arrivera avec la story 4.
var clesMesures = map[string]bool{modele.MesurePlayer: true, modele.MesureNas: true}

// chargerMesures lit mesures.yaml, obligatoire ; la liste peut être vide.
func chargerMesures(dir string, cfg *Config, h hash.Hash) error {
	var f fichierMesures
	chemin := filepath.Join(dir, FichierMesures)
	lignes, err := lire(chemin, "mesures", &f, cfg, h)
	if err != nil {
		return err
	}
	if f.Mesures == nil {
		return &Erreur{chemin, 0, errors.New("liste « mesures » absente (« mesures: [] » si aucune)")}
	}
	cles, noms := map[string]bool{}, map[string]bool{}
	for i, m := range *f.Mesures {
		ko := func(format string, a ...any) error {
			return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("mesure n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if !clesMesures[m.Cle] {
			return ko("cle %q inconnue (attendu : %s ou %s)", m.Cle, modele.MesurePlayer, modele.MesureNas)
		}
		if cles[m.Cle] {
			return ko("cle %q déjà déclarée", m.Cle)
		}
		if n := utf8.RuneCountInString(m.Nom); n < 1 || n > 64 {
			return ko("nom obligatoire, de 1 à 64 caractères")
		}
		if m.NomFreebox == "" {
			return ko("nomFreebox absent")
		}
		if noms[m.NomFreebox] {
			return ko("nomFreebox %q déjà utilisé", m.NomFreebox)
		}
		cles[m.Cle], noms[m.NomFreebox] = true, true
		cfg.Mesures = append(cfg.Mesures, modele.MesureDeclaree{Cle: m.Cle, Nom: m.Nom, NomFreebox: m.NomFreebox})
	}
	return nil
}
