package config

// supervision.yaml : seuils de supervision et heure de sauvegarde (AD-41).

import (
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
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
	return objet(doc.Content[0], "supervision", []string{"zigbee", "raspberryPi", "sauvegarde"}, func(section string, n *yaml.Node) error {
		champs, ok := sections[section]
		if !ok {
			return errors.New("champ inconnu")
		}
		noms := make([]string, 0, len(champs))
		for c := range champs {
			noms = append(noms, c)
		}
		return objet(n, section, noms, func(cle string, v *yaml.Node) error {
			lire, ok := champs[cle]
			if !ok {
				return errors.New("champ inconnu")
			}
			return lire(v.Value)
		})
	})
}
