package config

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	// Fuseaux embarqués : le calendrier ne dépend pas du système de l'image.
	_ "time/tzdata"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type fichierPhases struct {
	Fuseau string      `yaml:"fuseau"`
	Phases []phaseYAML `yaml:"phases"`
}

type phaseYAML struct {
	Cle      string  `yaml:"cle"`
	Ouvre    *string `yaml:"ouvre"`
	Repos    *string `yaml:"repos"`
	Vacances *string `yaml:"vacances"`
	Ete      *string `yaml:"ete"`
	Coucher  *struct {
		Hiver *int `yaml:"hiver"`
		Ete   *int `yaml:"ete"`
	} `yaml:"coucher"`
}

// decalageMax : décalage maximal de la Soirée après ou avant le coucher, en
// minutes.
const decalageMax = 120

var reHeure = regexp.MustCompile(`^([01][0-9]|2[0-3]):([0-5][0-9])$`)

// lireHeure lit « HH:MM » ; 02:00 à 02:59 est refusé : cette heure est absente
// ou double les jours de changement d'heure.
func lireHeure(champ string, s *string) (modele.Heure, error) {
	if s == nil {
		return 0, fmt.Errorf("%q absent", champ)
	}
	m := reHeure.FindStringSubmatch(*s)
	if m == nil {
		return 0, fmt.Errorf("%s %q illisible (attendu : \"HH:MM\")", champ, *s)
	}
	h, _ := strconv.Atoi(m[1])
	mn, _ := strconv.Atoi(m[2])
	if h == 2 {
		return 0, fmt.Errorf("%s %q interdit : de 02:00 à 02:59, l'heure est absente ou double aux changements d'heure", champ, *s)
	}
	return modele.Heure(h*60 + mn), nil
}

// chargerPhases lit phases.yaml, obligatoire : les cinq phases, dans l'ordre.
func chargerPhases(dir string, cfg *Config, h hash.Hash) error {
	var f fichierPhases
	chemin := filepath.Join(dir, FichierPhases)
	lignes, err := lire(chemin, "phases", &f, cfg, h)
	if err != nil {
		return err
	}
	contenu := cfg.Fichiers[len(cfg.Fichiers)-1].Contenu
	cal := &cfg.Calendrier
	// « Local » et « » désigneraient le fuseau du conteneur.
	if f.Fuseau == "" || f.Fuseau == "Local" {
		return &Erreur{chemin, ligneCle(contenu, "fuseau"), errors.New("fuseau absent (ex. Europe/Paris)")}
	}
	if cal.Fuseau, err = time.LoadLocation(f.Fuseau); err != nil {
		return &Erreur{chemin, ligneCle(contenu, "fuseau"), fmt.Errorf("fuseau %q inconnu", f.Fuseau)}
	}
	vues := map[string]bool{}
	for i, p := range f.Phases {
		ko := func(format string, a ...any) error {
			return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("phase n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		switch {
		case !slices.Contains(modele.Phases, p.Cle):
			return ko("cle %q inconnue (attendu : %s)", p.Cle, strings.Join(modele.Phases, ", "))
		case vues[p.Cle]:
			return ko("phase %q en double", p.Cle)
		case p.Cle != modele.Phases[i]:
			return ko("%q hors de sa place : la phase %q est attendue (ordre : %s)", p.Cle, modele.Phases[i], strings.Join(modele.Phases, ", "))
		}
		vues[p.Cle] = true
		if err := lirePhase(p, cal); err != nil {
			return ko("%s : %v", p.Cle, err)
		}
	}
	if n := len(f.Phases); n < len(modele.Phases) {
		return &Erreur{chemin, ligneCle(contenu, "phases"), fmt.Errorf("phase %q absente", modele.Phases[n])}
	}
	return nil
}

// lirePhase contrôle les champs propres à une phase ; les phases sont lues
// dans l'ordre du cycle, pour comparer chaque horaire au précédent.
func lirePhase(p phaseYAML, cal *modele.Calendrier) error {
	if p.Cle != modele.PhaseJournee && (p.Vacances != nil || p.Ete != nil) {
		return errors.New("« vacances » et « ete » sont réservés à la phase journee")
	}
	if p.Cle == modele.PhaseSoiree {
		return lireSoiree(p, cal)
	}
	if p.Coucher != nil {
		return errors.New("« coucher » est réservé à la phase soiree")
	}
	var h modele.Horaire
	var err error
	if h.Ouvre, err = lireHeure("ouvre", p.Ouvre); err != nil {
		return err
	}
	if h.Repos, err = lireHeure("repos", p.Repos); err != nil {
		return err
	}
	apres := func(avant modele.Horaire) error {
		if h.Ouvre <= avant.Ouvre || h.Repos <= avant.Repos {
			return errors.New("horaire non croissant : il doit suivre celui de la phase précédente")
		}
		return nil
	}
	switch p.Cle {
	case modele.PhasePetitMatin:
		cal.PetitMatin = h
	case modele.PhaseReveil:
		cal.Reveil = h
		return apres(cal.PetitMatin)
	case modele.PhaseJournee:
		cal.Journee = h
		if cal.JourneeVacances, err = lireHeure("vacances", p.Vacances); err != nil {
			return err
		}
		if cal.JourneeEte, err = lireHeure("ete", p.Ete); err != nil {
			return err
		}
		// Au-delà, la Nuit passerait avant la Journée, qui serait sautée.
		if cal.JourneeVacances >= 22*60 || cal.JourneeEte >= 22*60 {
			return errors.New("« vacances » et « ete » précèdent 22:00, avant la Nuit")
		}
		return apres(cal.Reveil)
	case modele.PhaseNuit:
		cal.Nuit = h
		if h.Ouvre < 22*60 || h.Repos < 22*60 {
			return errors.New("la Nuit commence entre 22:00 et 23:59")
		}
	}
	return nil
}

func lireSoiree(p phaseYAML, cal *modele.Calendrier) error {
	if p.Ouvre != nil || p.Repos != nil {
		return errors.New("la Soirée suit le soleil : « coucher » seulement, sans « ouvre » ni « repos »")
	}
	if p.Coucher == nil || p.Coucher.Hiver == nil || p.Coucher.Ete == nil {
		return errors.New("« coucher: { hiver: …, ete: … } » attendu")
	}
	for _, v := range []int{*p.Coucher.Hiver, *p.Coucher.Ete} {
		if v < -decalageMax || v > decalageMax {
			return fmt.Errorf("coucher %d hors bornes (de -%d à %d minutes)", v, decalageMax, decalageMax)
		}
	}
	cal.CoucherHiver = time.Duration(*p.Coucher.Hiver) * time.Minute
	cal.CoucherEte = time.Duration(*p.Coucher.Ete) * time.Minute
	return nil
}

// ligneCle renvoie la ligne d'une clé racine du fichier, 0 si elle manque.
func ligneCle(contenu, cle string) int {
	for i, l := range strings.Split(contenu, "\n") {
		if strings.HasPrefix(l, cle+":") {
			return i + 1
		}
	}
	return 0
}
