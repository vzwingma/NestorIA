package config

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type fichierScenarios struct {
	Scenarios []scenarioYAML `yaml:"scenarios"`
}

type scenarioYAML struct {
	ID      string            `yaml:"id"`
	Alias   string            `yaml:"alias"`
	Nom     string            `yaml:"nom"`
	Quand   []declencheurYAML `yaml:"quand"`
	Si      *conditionsYAML   `yaml:"si"`
	Actions []actionYAML      `yaml:"actions"`
}

type declencheurYAML struct {
	Phase *string `yaml:"phase"`
	Heure *string `yaml:"heure"`
	Lever *struct {
		Hiver *int `yaml:"hiver"`
		Ete   *int `yaml:"ete"`
	} `yaml:"lever"`
	Presence *string `yaml:"presence"`
	Bouton   *string `yaml:"bouton"`
	Appui    *string `yaml:"appui"`
}

type conditionsYAML struct {
	Presence *string  `yaml:"presence"`
	Phases   []string `yaml:"phases"`
	Avant    *string  `yaml:"avant"`
}

type actionYAML struct {
	EquipementID      string `yaml:"equipementId"`
	GroupeID          string `yaml:"groupeId"`
	Marche            *bool  `yaml:"marche"`
	Niveau            *int   `yaml:"niveau"`
	SeulementAllumees *bool  `yaml:"seulementAllumees"`
	Inverser          *bool  `yaml:"inverser"`
}

// Présences qu'un scénario peut nommer.
var presences = []string{"presents", "absents"}

func verifierPresence(v string) error {
	if !slices.Contains(presences, v) {
		return fmt.Errorf("presence %q inconnue (attendu : %s)", v, strings.Join(presences, ", "))
	}
	return nil
}

func verifierPhase(v string) error {
	if !slices.Contains(modele.Phases, v) {
		return fmt.Errorf("phase %q inconnue (attendu : %s)", v, strings.Join(modele.Phases, ", "))
	}
	return nil
}

func lireDeclencheur(y declencheurYAML, equipements map[string]cible) (d modele.Declencheur, err error) {
	n := 0
	for _, present := range []bool{y.Phase != nil, y.Heure != nil, y.Lever != nil, y.Presence != nil, y.Bouton != nil} {
		if present {
			n++
		}
	}
	if n != 1 {
		return d, errors.New("déclencheur : un seul champ parmi phase, heure, lever, presence et bouton")
	}
	if (y.Bouton == nil) != (y.Appui == nil) {
		return d, errors.New("déclencheur : bouton et appui vont ensemble")
	}
	switch {
	case y.Phase != nil:
		d.Phase, err = *y.Phase, verifierPhase(*y.Phase)
	case y.Presence != nil:
		d.Presence, err = *y.Presence, verifierPresence(*y.Presence)
	case y.Bouton != nil:
		d.Bouton, d.Appui = *y.Bouton, *y.Appui
		if c, ok := equipements[d.Bouton]; !ok || !c.bouton {
			return d, fmt.Errorf("bouton %q : équipement de type bouton attendu", d.Bouton)
		}
		if d.Appui != modele.AppuiSimple && d.Appui != modele.AppuiDouble {
			err = fmt.Errorf("appui %q inconnu (attendu : %s, %s)", d.Appui, modele.AppuiSimple, modele.AppuiDouble)
		}
	case y.Heure != nil:
		d.Heure = *y.Heure
		d.Minute, err = lireHeure("heure", y.Heure)
	default:
		if y.Lever.Hiver == nil || y.Lever.Ete == nil {
			return d, errors.New("lever : « hiver » et « ete » attendus")
		}
		d.Lever = &modele.Lever{Hiver: *y.Lever.Hiver, Ete: *y.Lever.Ete}
		if max(d.Lever.Hiver, -d.Lever.Hiver, d.Lever.Ete, -d.Lever.Ete) > decalageMax {
			err = fmt.Errorf("lever : de -%d à %d minutes", decalageMax, decalageMax)
		}
	}
	return d, err
}

func lireConditions(y *conditionsYAML) (*modele.Conditions, error) {
	if y == nil {
		return nil, nil
	}
	c := &modele.Conditions{Phases: y.Phases}
	if y.Presence != nil {
		if err := verifierPresence(*y.Presence); err != nil {
			return nil, err
		}
		c.Presence = *y.Presence
	}
	if y.Phases != nil && len(y.Phases) == 0 {
		return nil, errors.New("si.phases : liste vide")
	}
	for _, p := range y.Phases {
		if err := verifierPhase(p); err != nil {
			return nil, err
		}
	}
	if y.Avant != nil {
		var err error
		if c.Minute, err = lireHeure("avant", y.Avant); err != nil {
			return nil, err
		}
		c.Avant = *y.Avant
	}
	return c, nil
}

// cible d'une action : ce qu'elle sait commander ; bouton, celle d'un déclencheur.
type cible struct {
	nom         string
	lumiere     bool
	bouton      bool
	commandable func(modele.Capacite) bool
}

func lireAction(y actionYAML, equipements, groupes map[string]cible) (a modele.Action, err error) {
	if (y.EquipementID == "") == (y.GroupeID == "") {
		return a, errors.New("action : un seul champ parmi equipementId et groupeId")
	}
	n := 0
	for _, present := range []bool{y.Marche != nil, y.Niveau != nil, y.Inverser != nil} {
		if present {
			n++
		}
	}
	if n != 1 {
		return a, errors.New("action : un seul champ parmi marche, niveau et inverser")
	}
	if y.Inverser != nil && !*y.Inverser {
		return a, errors.New("action : inverser vaut true")
	}
	id, cibles := y.EquipementID, equipements
	if y.GroupeID != "" {
		id, cibles = y.GroupeID, groupes
	}
	c, ok := cibles[id]
	if !ok {
		return a, fmt.Errorf("action : cible %q inconnue", id)
	}
	if !c.lumiere {
		return a, fmt.Errorf("action : %q n'est pas une lumière ; les autres types attendent les volets et le chauffage", c.nom)
	}
	a = modele.Action{EquipementID: y.EquipementID, GroupeID: y.GroupeID, Marche: y.Marche, Niveau: y.Niveau, Inverser: y.Inverser != nil}
	capacite, valeur := a.Commande()
	if !c.commandable(capacite) {
		return a, fmt.Errorf("action : %q ne sait pas commander « %s »", c.nom, capacite)
	}
	if n, ok := valeur.(int); ok {
		valeur = float64(n) // forme attendue d'une valeur lue en JSON
	}
	if _, err := modele.NormaliserValeur(capacite, valeur); err != nil {
		return a, fmt.Errorf("action : %v", err)
	}
	if y.SeulementAllumees != nil {
		if !*y.SeulementAllumees || y.Marche == nil || *y.Marche {
			return a, errors.New("action : seulementAllumees vaut true, avec marche: false seulement")
		}
		a.SeulementAllumees = true
	}
	return a, nil
}

// chargerScenarios lit scenarios.yaml, obligatoire, après les équipements et
// les groupes. Une liste vide est permise.
func chargerScenarios(dir string, cfg *Config, h hash.Hash, ids, alias map[string]bool) error {
	chemin := filepath.Join(dir, FichierScenarios)
	var f fichierScenarios
	lignes, err := lire(chemin, "scenarios", &f, cfg, h)
	if err != nil {
		return err
	}
	equipements, groupes := map[string]cible{}, map[string]cible{}
	for _, e := range cfg.Equipements {
		equipements[e.ID] = cible{e.Nom, modele.Famille("lumieres").Admet(e.Type), e.Type == modele.Bouton, e.Commandable}
	}
	for _, g := range cfg.Groupes {
		groupes[g.ID] = cible{g.Nom, g.Famille == "lumieres", false, g.Commandable}
	}
	noms := map[string]bool{}
	for i, s := range f.Scenarios {
		ko := func(format string, a ...any) error {
			return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("scénario n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if err := verifierIdentite(s.ID, s.Alias, s.Nom, ids, alias); err != nil {
			return ko("%v", err)
		}
		if noms[s.Nom] {
			return ko("nom %q déjà utilisé par un autre scénario", s.Nom)
		}
		noms[s.Nom] = true
		if len(s.Quand) == 0 || len(s.Actions) == 0 {
			return ko("au moins un déclencheur (quand) et une action (actions) sont attendus")
		}
		sc := modele.Scenario{ID: s.ID, Alias: s.Alias, Nom: s.Nom}
		for _, y := range s.Quand {
			d, err := lireDeclencheur(y, equipements)
			if err != nil {
				return ko("%v", err)
			}
			sc.Quand = append(sc.Quand, d)
		}
		if sc.Si, err = lireConditions(s.Si); err != nil {
			return ko("%v", err)
		}
		for _, y := range s.Actions {
			a, err := lireAction(y, equipements, groupes)
			if err != nil {
				return ko("%v", err)
			}
			sc.Actions = append(sc.Actions, a)
		}
		cfg.Scenarios = append(cfg.Scenarios, sc)
	}
	return nil
}
