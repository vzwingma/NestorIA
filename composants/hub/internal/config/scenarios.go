package config

import (
	"errors"
	"fmt"
	"hash"
	"maps"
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
	Rejeu   []string          `yaml:"rejeu"`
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
	Mode     *string  `yaml:"mode"`
	Ete      *string  `yaml:"ete"`
	Phases   []string `yaml:"phases"`
	Avant    *string  `yaml:"avant"`
}

type actionYAML struct {
	EquipementID      string `yaml:"equipementId"`
	GroupeID          string `yaml:"groupeId"`
	Marche            *bool  `yaml:"marche"`
	Niveau            *int   `yaml:"niveau"`
	valeurYAML        `yaml:",inline"`
	Variantes         []varianteYAML `yaml:"variantes"`
	SeulementAllumees *bool          `yaml:"seulementAllumees"`
	Inverser          *bool          `yaml:"inverser"`
	SansRefermer      *bool          `yaml:"sansRefermer"`
	SansRouvrir       *bool          `yaml:"sansRouvrir"`
}

type valeurYAML struct {
	Position *int     `yaml:"position"`
	Consigne *float64 `yaml:"consigne"`
}

type varianteYAML struct {
	Si         *conditionsVarianteYAML `yaml:"si"`
	valeurYAML `yaml:",inline"`
}

type conditionsVarianteYAML struct {
	Presence *string `yaml:"presence"`
	Mode     *string `yaml:"mode"`
	Ete      *string `yaml:"ete"`
}

// Valeurs qu'un scénario peut nommer.
var (
	presences = []string{"presents", "absents"}
	modes     = []string{"normal", "vacances"}
	etes      = []string{"actif", "inactif"}
)

func verifierReglage(champ, v string, admises []string) error {
	if !slices.Contains(admises, v) {
		return fmt.Errorf("%s %q inconnu (attendu : %s)", champ, v, strings.Join(admises, ", "))
	}
	return nil
}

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
	if y.Mode != nil {
		if err := verifierReglage("mode", *y.Mode, modes); err != nil {
			return nil, err
		}
		c.Mode = *y.Mode
	}
	if y.Ete != nil {
		if err := verifierReglage("ete", *y.Ete, etes); err != nil {
			return nil, err
		}
		c.Ete = *y.Ete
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

// cible d'une action : sa famille et ce qu'elle sait commander ; bouton, celle
// d'un déclencheur.
type cible struct {
	nom         string
	famille     string // « lumieres », « volets », « thermostat » ou autre
	bouton      bool
	commandable func(modele.Capacite) bool
}

const familleThermostat = "thermostat"

// capacitesDeFamille : les capacités qu'un scénario commande par famille.
var capacitesDeFamille = map[string][]modele.Capacite{
	string(modele.FamilleLumieres): {modele.Marche, modele.Niveau},
	string(modele.FamilleVolets):   {modele.Position},
	familleThermostat:              {modele.Consigne},
}

func normaliser(c modele.Capacite, v any) error {
	if n, ok := v.(int); ok {
		v = float64(n) // forme attendue d'une valeur lue en JSON
	}
	_, err := modele.NormaliserValeur(c, v)
	return err
}

func (y valeurYAML) nombre() (n int) {
	for _, present := range []bool{y.Position != nil, y.Consigne != nil} {
		if present {
			n++
		}
	}
	return n
}

func lireVariante(y varianteYAML, capacite modele.Capacite) (v modele.Variante, err error) {
	if y.Si == nil || y.Si.Presence == nil && y.Si.Mode == nil && y.Si.Ete == nil {
		return v, errors.New("variante : « si » avec presence, mode ou ete")
	}
	c, err := lireConditions(&conditionsYAML{Presence: y.Si.Presence, Mode: y.Si.Mode, Ete: y.Si.Ete})
	if err != nil {
		return v, err
	}
	v = modele.Variante{Si: *c, Position: y.Position, Consigne: y.Consigne}
	if y.nombre() != 1 || (capacite == modele.Position) != (y.Position != nil) {
		return v, fmt.Errorf("variante : une seule valeur « %s », comme l'action", capacite)
	}
	_, valeur := (modele.Action{Position: y.Position, Consigne: y.Consigne}).Commande()
	return v, normaliser(capacite, valeur)
}

// lireBornes lit seulementAllumees, sansRefermer et sansRouvrir.
func lireBornes(y actionYAML, a *modele.Action) error {
	if y.SeulementAllumees != nil {
		if !*y.SeulementAllumees || y.Marche == nil || *y.Marche {
			return errors.New("action : seulementAllumees vaut true, avec marche: false seulement")
		}
		a.SeulementAllumees = true
	}
	for _, b := range []struct {
		nom    string
		valeur *bool
		champ  *bool
	}{{"sansRefermer", y.SansRefermer, &a.SansRefermer}, {"sansRouvrir", y.SansRouvrir, &a.SansRouvrir}} {
		if b.valeur == nil {
			continue
		}
		if !*b.valeur || y.Position == nil {
			return fmt.Errorf("action : %s vaut true, avec position seulement", b.nom)
		}
		*b.champ = true
	}
	if a.SansRefermer && a.SansRouvrir {
		return errors.New("action : sansRefermer et sansRouvrir s'excluent")
	}
	return nil
}

func lireAction(y actionYAML, equipements, groupes map[string]cible) (a modele.Action, err error) {
	if (y.EquipementID == "") == (y.GroupeID == "") {
		return a, errors.New("action : un seul champ parmi equipementId et groupeId")
	}
	valeurs := y.nombre()
	for _, present := range []bool{y.Marche != nil, y.Niveau != nil, y.Inverser != nil} {
		if present {
			valeurs++
		}
	}
	if valeurs != 1 {
		return a, errors.New("action : un seul champ parmi marche, niveau, inverser, position et consigne")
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
	a = modele.Action{EquipementID: y.EquipementID, GroupeID: y.GroupeID, Marche: y.Marche, Niveau: y.Niveau,
		Position: y.Position, Consigne: y.Consigne, Inverser: y.Inverser != nil}
	capacite, valeur := a.Commande()
	if !slices.Contains(capacitesDeFamille[c.famille], capacite) || !c.commandable(capacite) {
		return a, fmt.Errorf("action : %q ne sait pas commander « %s »", c.nom, capacite)
	}
	if err := normaliser(capacite, valeur); err != nil {
		return a, fmt.Errorf("action : %v", err)
	}
	if y.Variantes != nil && (c.famille == string(modele.FamilleLumieres) || len(y.Variantes) == 0) {
		return a, errors.New("action : des variantes pour un volet ou le chauffage seulement, liste non vide")
	}
	vues := map[string]bool{}
	for _, yv := range y.Variantes {
		v, err := lireVariante(yv, capacite)
		if err != nil {
			return a, fmt.Errorf("action : %v", err)
		}
		cle := v.Si.Presence + "|" + v.Si.Mode + "|" + v.Si.Ete
		if vues[cle] {
			return a, errors.New("action : deux variantes aux mêmes conditions")
		}
		vues[cle] = true
		a.Variantes = append(a.Variantes, v)
	}
	return a, lireBornes(y, &a)
}

// verifierRejeu : des phases connues, dont celle d'un déclencheur, et aucune
// lumière, que ses déclencheurs de présence suffisent à suivre (AD-21).
func verifierRejeu(s modele.Scenario, cibles map[string]cible) error {
	if s.Rejeu == nil {
		return nil
	}
	if len(s.Rejeu) == 0 {
		return errors.New("rejeu : liste vide")
	}
	for _, p := range s.Rejeu {
		if err := verifierPhase(p); err != nil {
			return fmt.Errorf("rejeu : %v", err)
		}
	}
	if !slices.ContainsFunc(s.Quand, func(d modele.Declencheur) bool { return d.Phase != "" && slices.Contains(s.Rejeu, d.Phase) }) {
		return errors.New("rejeu : un déclencheur « phase » dont la phase est dans la liste est attendu")
	}
	for _, a := range s.Actions {
		if cibles[a.EquipementID+a.GroupeID].famille == string(modele.FamilleLumieres) {
			return errors.New("rejeu : refusé avec une action sur une lumière")
		}
	}
	return nil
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
		famille := ""
		switch {
		case modele.FamilleLumieres.Admet(e.Type):
			famille = string(modele.FamilleLumieres)
		case modele.FamilleVolets.Admet(e.Type):
			famille = string(modele.FamilleVolets)
		case e.Type == modele.Thermostat:
			famille = familleThermostat
		}
		equipements[e.ID] = cible{e.Nom, famille, e.Type == modele.Bouton, e.Commandable}
	}
	for _, g := range cfg.Groupes {
		groupes[g.ID] = cible{g.Nom, string(g.Famille), false, g.Commandable}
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
		sc := modele.Scenario{ID: s.ID, Alias: s.Alias, Nom: s.Nom, Rejeu: s.Rejeu}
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
		toutes := maps.Clone(equipements)
		maps.Copy(toutes, groupes)
		if err := verifierRejeu(sc, toutes); err != nil {
			return ko("%v", err)
		}
		cfg.Scenarios = append(cfg.Scenarios, sc)
	}
	return nil
}
