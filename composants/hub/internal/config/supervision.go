package config

// supervision.yaml : seuils de supervision, heure de sauvegarde (AD-41) et
// ouvertures surveillées (E03 AD-40).

import (
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// FichierSupervision est le cinquième fichier obligatoire.
const FichierSupervision = "supervision.yaml"

func chargerSupervision(dir string, cfg *Config, h hash.Hash) error {
	chemin := filepath.Join(dir, FichierSupervision)
	data, err := os.ReadFile(chemin)
	if err != nil {
		return &Erreur{chemin, 0, err}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return &Erreur{chemin, 0, err}
	}
	if len(doc.Content) == 0 {
		return &Erreur{chemin, 0, errors.New("fichier vide")}
	}
	_, _ = h.Write(data)
	cfg.Fichiers = append(cfg.Fichiers, Fichier{Nom: FichierSupervision, Contenu: string(data)})

	s := &cfg.Supervision
	entier := func(dest *int, mini, maxi int) func(string) error {
		return func(v string) error {
			n, err := strconv.Atoi(v)
			if err != nil || n < mini || n > maxi {
				return fmt.Errorf("entier de %d à %d attendu", mini, maxi)
			}
			*dest = n
			return nil
		}
	}
	heures := func(dest *time.Duration) func(string) error {
		return func(v string) error {
			var n int
			if err := entier(&n, 1, 24*365)(v); err != nil {
				return err
			}
			*dest = time.Duration(n) * time.Hour
			return nil
		}
	}
	z, p := &s.Zigbee, &s.RaspberryPi
	sections := map[string]map[string]func(string) error{
		"zigbee": {
			"pileFaiblePct":           entier(&z.PileFaiblePct, 1, 99),
			"lienFaibleLqi":           entier(&z.LienFaibleLqi, 1, 255),
			"silenceClimatHeures":     heures(&z.SilenceClimat),
			"silenceOuvertureHeures":  heures(&z.SilenceOuverture),
			"lumiereHorsReseauHeures": heures(&z.LumiereHorsReseauDelais),
		},
		"raspberryPi": {
			"memoirePct":    entier(&p.MemoirePct, 1, 99),
			"processeurPct": entier(&p.ProcesseurPct, 1, 99),
			"temperatureC":  entier(&p.TemperatureC, 40, 85),
			"disquePct":     entier(&p.DisquePct, 1, 99),
		},
		"sauvegarde": {
			"heureUtc": func(v string) error {
				t, err := time.Parse("15:04", v)
				if err != nil {
					return errors.New("heure attendue, de \"00:00\" à \"23:59\"")
				}
				s.HeureSauvegarde = time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
				return nil
			},
		},
	}

	// objet parcourt un objet YAML : tout champ attendu est présent, une fois,
	// et aucun autre.
	objet := func(n *yaml.Node, nom string, champs []string, lire func(cle string, v *yaml.Node) error) error {
		if n.Kind != yaml.MappingNode {
			return &Erreur{chemin, n.Line, fmt.Errorf("%s : objet attendu", nom)}
		}
		vus := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			cle := n.Content[i]
			if vus[cle.Value] {
				return &Erreur{chemin, cle.Line, fmt.Errorf("%s : champ %q en double", nom, cle.Value)}
			}
			vus[cle.Value] = true
			if err := lire(cle.Value, n.Content[i+1]); err != nil {
				var e *Erreur
				if errors.As(err, &e) {
					return err
				}
				return &Erreur{chemin, cle.Line, fmt.Errorf("%s.%s : %w", nom, cle.Value, err)}
			}
		}
		for _, c := range champs {
			if !vus[c] {
				return &Erreur{chemin, n.Line, fmt.Errorf("%s : champ %q absent", nom, c)}
			}
		}
		return nil
	}
	// « zigbee.coordinateur » est facultatif (E06 AD-25) : il est lu à part.
	coordinateur := func(v *yaml.Node) error {
		var lu struct {
			PieceID string     `yaml:"pieceId"`
			Plan    *pointYAML `yaml:"plan"`
		}
		if err := v.Decode(&lu); err != nil {
			return err
		}
		if !slices.ContainsFunc(cfg.Pieces, func(p modele.Piece) bool { return p.ID == lu.PieceID }) {
			return fmt.Errorf("pieceId %q ne renvoie à aucune pièce", lu.PieceID)
		}
		point, err := lirePoint(lu.Plan)
		if err == nil && point == nil {
			err = errors.New("plan attendu")
		}
		if err != nil {
			return err
		}
		s.Coordinateur = &modele.Coordinateur{PieceID: lu.PieceID, Plan: *point}
		return nil
	}
	return objet(doc.Content[0], "supervision", []string{"zigbee", "raspberryPi", "sauvegarde", "ouvertures"}, func(section string, n *yaml.Node) error {
		if section == "ouvertures" {
			var err error
			s.Ouvertures, err = lireOuvertures(chemin, n, cfg.Equipements, objet)
			return err
		}
		champs, ok := sections[section]
		if !ok {
			return errors.New("champ inconnu")
		}
		noms := make([]string, 0, len(champs))
		for c := range champs {
			noms = append(noms, c)
		}
		return objet(n, section, noms, func(cle string, v *yaml.Node) error {
			if section == "zigbee" && cle == "coordinateur" {
				return coordinateur(v)
			}
			lire, ok := champs[cle]
			if !ok {
				return errors.New("champ inconnu")
			}
			return lire(v.Value)
		})
	})
}

// Bornes d'une ouverture surveillée (E03 AD-40).
const (
	delaiOuvertureMax = 86400 // secondes
	rappelsMax        = 5
	attenteRetourMax  = 600 // secondes (E03 AD-48)
)

// lireOuvertures contrôle la liste des ouvertures surveillées : chaque erreur
// nomme sa ligne (E03-REQ-77).
func lireOuvertures(chemin string, liste *yaml.Node, equipements []modele.Equipement,
	objet func(*yaml.Node, string, []string, func(string, *yaml.Node) error) error,
) ([]modele.Ouverture, error) {
	if liste.Kind != yaml.SequenceNode {
		return nil, &Erreur{chemin, liste.Line, errors.New("ouvertures : liste attendue ([] si aucune)")}
	}
	types := map[string]modele.Type{}
	for _, e := range equipements {
		types[e.ID] = e.Type
	}
	vues := map[string]bool{}
	var ouvertures []modele.Ouverture
	secondes := func(v *yaml.Node, mini, maxi int) (time.Duration, error) {
		n, err := strconv.Atoi(v.Value)
		if err != nil || n < mini || n > maxi {
			return 0, fmt.Errorf("entier de %d à %d attendu", mini, maxi)
		}
		return time.Duration(n) * time.Second, nil
	}
	for _, n := range liste.Content {
		var o modele.Ouverture
		var rappels *yaml.Node
		err := objet(n, "ouvertures", []string{"equipementId", "alerteSecondes", "rappelsSecondes"}, func(cle string, v *yaml.Node) error {
			switch cle {
			case "equipementId":
				t, connu := types[v.Value]
				switch {
				case !connu:
					return fmt.Errorf("équipement %q inconnu", v.Value)
				case t != modele.CapteurOuverture:
					return fmt.Errorf("équipement %q : type %q, %q attendu", v.Value, t, modele.CapteurOuverture)
				case vues[v.Value]:
					return fmt.Errorf("équipement %q déclaré deux fois", v.Value)
				}
				vues[v.Value], o.EquipementID = true, v.Value
			case "alerteSecondes":
				var err error
				o.Alerte, err = secondes(v, 1, delaiOuvertureMax)
				return err
			case "attenteRetourSecondes": // facultatif
				var err error
				o.AttenteRetour, err = secondes(v, 0, attenteRetourMax)
				return err
			case "rappelsSecondes":
				rappels = v
			default:
				return errors.New("champ inconnu")
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if rappels.Kind != yaml.SequenceNode || len(rappels.Content) > rappelsMax {
			return nil, &Erreur{chemin, rappels.Line, fmt.Errorf("ouvertures.rappelsSecondes : liste de 0 à %d valeurs attendue", rappelsMax)}
		}
		precedent := o.Alerte
		for _, v := range rappels.Content {
			d, err := secondes(v, 1, delaiOuvertureMax)
			if err == nil && d <= precedent {
				err = errors.New("les rappels sont croissants et suivent l'alerte")
			}
			if err != nil {
				return nil, &Erreur{chemin, v.Line, fmt.Errorf("ouvertures.rappelsSecondes : %w", err)}
			}
			o.Rappels, precedent = append(o.Rappels, d), d
		}
		ouvertures = append(ouvertures, o)
	}
	return ouvertures, nil
}
