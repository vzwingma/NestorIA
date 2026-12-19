// Package config charge les pièces et les équipements déclarés dans les fichiers
// versionnés du dépôt (E01-REQ-01) et refuse une configuration invalide en
// nommant le fichier et l'erreur (E01-REQ-02).
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"

	"github.com/vzwingma/nestoria/hub/internal/modele"
)

// Fichiers attendus dans le dossier de configuration.
const (
	FichierPieces      = "pieces.yaml"
	FichierEquipements = "equipements.yaml"
)

// Protocoles pris en charge.
const ProtocoleZ2M = "zigbee2mqtt"

var reID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Config est la configuration chargée et validée.
type Config struct {
	Pieces      []modele.Piece
	Equipements []modele.Equipement
}

// Erreur nomme le fichier en cause et l'erreur.
type Erreur struct {
	Fichier string
	Err     error
}

func (e *Erreur) Error() string {
	return fmt.Sprintf("configuration invalide : %s : %v", e.Fichier, e.Err)
}
func (e *Erreur) Unwrap() error { return e.Err }

type fichierPieces struct {
	Pieces []struct {
		ID  string `yaml:"id"`
		Nom string `yaml:"nom"`
	} `yaml:"pieces"`
}

type fichierEquipements struct {
	Equipements []struct {
		ID        string `yaml:"id"`
		Nom       string `yaml:"nom"`
		Piece     string `yaml:"piece"`
		Type      string `yaml:"type"`
		Protocole string `yaml:"protocole"`
		Adresse   string `yaml:"adresse"`
	} `yaml:"equipements"`
}

// Charger lit et valide la configuration du dossier dir.
func Charger(dir string) (*Config, error) {
	var fp fichierPieces
	cheminP := filepath.Join(dir, FichierPieces)
	if err := lireStrict(cheminP, &fp); err != nil {
		return nil, &Erreur{cheminP, err}
	}
	cfg := &Config{}
	pieces := map[string]bool{}
	for i, p := range fp.Pieces {
		if !reID.MatchString(p.ID) {
			return nil, &Erreur{cheminP, fmt.Errorf("pièce n°%d : identifiant %q invalide (minuscules, chiffres, - et _)", i+1, p.ID)}
		}
		if p.Nom == "" {
			return nil, &Erreur{cheminP, fmt.Errorf("pièce %q : nom manquant", p.ID)}
		}
		if pieces[p.ID] {
			return nil, &Erreur{cheminP, fmt.Errorf("pièce %q déclarée deux fois", p.ID)}
		}
		pieces[p.ID] = true
		cfg.Pieces = append(cfg.Pieces, modele.Piece{ID: p.ID, Nom: p.Nom})
	}
	if len(cfg.Pieces) == 0 {
		return nil, &Erreur{cheminP, errors.New("aucune pièce déclarée")}
	}

	var fe fichierEquipements
	cheminE := filepath.Join(dir, FichierEquipements)
	if err := lireStrict(cheminE, &fe); err != nil {
		return nil, &Erreur{cheminE, err}
	}
	ids, adresses := map[string]bool{}, map[string]bool{}
	for i, e := range fe.Equipements {
		ko := func(format string, a ...any) error {
			return &Erreur{cheminE, fmt.Errorf("équipement %q : "+format, append([]any{e.ID}, a...)...)}
		}
		if !reID.MatchString(e.ID) {
			return nil, &Erreur{cheminE, fmt.Errorf("équipement n°%d : identifiant %q invalide (minuscules, chiffres, - et _)", i+1, e.ID)}
		}
		if ids[e.ID] {
			return nil, ko("déclaré deux fois")
		}
		ids[e.ID] = true
		if e.Nom == "" {
			return nil, ko("nom manquant")
		}
		if !pieces[e.Piece] {
			return nil, ko("pièce inconnue %q", e.Piece)
		}
		caps, err := modele.CapacitesDe(modele.Type(e.Type))
		if err != nil {
			return nil, ko("%v", err)
		}
		if e.Protocole != ProtocoleZ2M {
			return nil, ko("protocole %q non pris en charge (attendu : %s)", e.Protocole, ProtocoleZ2M)
		}
		if e.Adresse == "" || bytes.ContainsAny([]byte(e.Adresse), "#+") {
			return nil, ko("adresse %q invalide (nom Zigbee2MQTT sans # ni +)", e.Adresse)
		}
		if adresses[e.Adresse] {
			return nil, ko("adresse %q déjà utilisée", e.Adresse)
		}
		adresses[e.Adresse] = true
		cfg.Equipements = append(cfg.Equipements, modele.Equipement{
			ID: e.ID, Nom: e.Nom, Piece: e.Piece, Type: modele.Type(e.Type),
			Protocole: e.Protocole, Adresse: e.Adresse, Capacites: caps,
		})
	}
	return cfg, nil
}

// lireStrict décode un YAML en refusant les champs inconnus.
func lireStrict(chemin string, v any) error {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}
