// Package config charge les pièces et les équipements déclarés dans les
// fichiers YAML versionnés (E01-REQ-01), seule source de vérité de la maison,
// et refuse une configuration invalide en nommant le fichier, la ligne et
// l'erreur (E01-REQ-02). Le modèle est documenté dans docs/hub/modele-donnees.md.
package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Fichiers attendus dans le dossier de configuration, dans l'ordre de lecture.
const (
	FichierPieces      = "pieces.yaml"
	FichierEquipements = "equipements.yaml"
)

// ProtocoleZ2M est le seul protocole de la story 1.1.
const ProtocoleZ2M = "zigbee2mqtt"

var reAlias = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// Fichier tel que chargé, pour l'écran technique (lecture seule).
type Fichier struct {
	Nom     string `json:"nom"`
	Contenu string `json:"contenu"`
}

// Config est la configuration chargée et validée.
type Config struct {
	Pieces      []modele.Piece
	Equipements []modele.Equipement
	Fichiers    []Fichier
	Empreinte   string // SHA-256 des fichiers, dans l'ordre de lecture
}

// Erreur nomme le fichier en cause, la ligne si elle est connue, et l'erreur.
type Erreur struct {
	Fichier string
	Ligne   int
	Err     error
}

func (e *Erreur) Error() string {
	if e.Ligne > 0 {
		return fmt.Sprintf("configuration invalide : %s, ligne %d : %v", e.Fichier, e.Ligne, e.Err)
	}
	return fmt.Sprintf("configuration invalide : %s : %v", e.Fichier, e.Err)
}
func (e *Erreur) Unwrap() error { return e.Err }

type fichierPieces struct {
	Pieces []struct {
		ID    string `yaml:"id"`
		Alias string `yaml:"alias"`
		Nom   string `yaml:"nom"`
		Ordre int    `yaml:"ordre"`
	} `yaml:"pieces"`
}

type fichierEquipements struct {
	Equipements []struct {
		ID        string `yaml:"id"`
		Alias     string `yaml:"alias"`
		Nom       string `yaml:"nom"`
		PieceID   string `yaml:"pieceId"`
		Type      string `yaml:"type"`
		Protocole string `yaml:"protocole"`
		Adresse   struct {
			Nom string `yaml:"nom"`
		} `yaml:"adresse"`
		Murale bool `yaml:"murale"`
	} `yaml:"equipements"`
}

// Charger lit et valide la configuration du dossier dir.
func Charger(dir string) (*Config, error) {
	cfg := &Config{}
	h := sha256.New()
	ids, alias := map[string]bool{}, map[string]bool{}

	// Pièces.
	var fp fichierPieces
	cheminP := filepath.Join(dir, FichierPieces)
	lignesP, err := lire(cheminP, "pieces", &fp, cfg, h)
	if err != nil {
		return nil, err
	}
	pieces, noms := map[string]bool{}, map[string]bool{}
	for i, p := range fp.Pieces {
		ko := func(format string, a ...any) error {
			return &Erreur{cheminP, ligne(lignesP, i), fmt.Errorf("pièce n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if err := verifierIdentite(p.ID, p.Alias, p.Nom, ids, alias); err != nil {
			return nil, ko("%v", err)
		}
		if noms[p.Nom] {
			return nil, ko("nom %q déjà utilisé par une autre pièce", p.Nom)
		}
		noms[p.Nom], pieces[p.ID] = true, true
		cfg.Pieces = append(cfg.Pieces, modele.Piece{ID: p.ID, Alias: p.Alias, Nom: p.Nom, Ordre: p.Ordre})
	}
	if len(cfg.Pieces) == 0 {
		return nil, &Erreur{cheminP, 0, errors.New("aucune pièce déclarée")}
	}

	// Équipements.
	var fe fichierEquipements
	cheminE := filepath.Join(dir, FichierEquipements)
	lignesE, err := lire(cheminE, "equipements", &fe, cfg, h)
	if err != nil {
		return nil, err
	}
	adresses := map[string]bool{}
	for i, e := range fe.Equipements {
		ko := func(format string, a ...any) error {
			return &Erreur{cheminE, ligne(lignesE, i), fmt.Errorf("équipement n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if err := verifierIdentite(e.ID, e.Alias, e.Nom, ids, alias); err != nil {
			return nil, ko("%v", err)
		}
		if !pieces[e.PieceID] {
			return nil, ko("pieceId %q ne renvoie à aucune pièce", e.PieceID)
		}
		caps, err := modele.CapacitesDe(modele.Type(e.Type))
		if err != nil {
			return nil, ko("%v", err)
		}
		if e.Protocole != ProtocoleZ2M {
			return nil, ko("protocole %q non pris en charge (attendu : %s)", e.Protocole, ProtocoleZ2M)
		}
		nomZ := e.Adresse.Nom
		if nomZ == "" || strings.ContainsAny(nomZ, "#+/") {
			return nil, ko("adresse.nom %q invalide (friendly_name Zigbee2MQTT, sans #, + ni /)", nomZ)
		}
		if adresses[nomZ] {
			return nil, ko("adresse.nom %q déjà utilisée", nomZ)
		}
		if e.Murale && modele.Type(e.Type) != modele.Lumiere && modele.Type(e.Type) != modele.LumiereSwitch {
			return nil, ko("« murale » ne s'applique qu'aux lumières")
		}
		adresses[nomZ] = true
		cfg.Equipements = append(cfg.Equipements, modele.Equipement{
			ID: e.ID, Alias: e.Alias, Nom: e.Nom, PieceID: e.PieceID, Type: modele.Type(e.Type),
			Protocole: e.Protocole, Adresse: nomZ, Murale: e.Murale, Capacites: caps,
		})
	}
	cfg.Empreinte = hex.EncodeToString(h.Sum(nil))
	return cfg, nil
}

// verifierIdentite contrôle l'UUID (unique parmi tous les objets), l'alias
// facultatif (unique) et le nom.
func verifierIdentite(id, al, nom string, ids, alias map[string]bool) error {
	if !modele.EstUUID(id) {
		return fmt.Errorf("id %q invalide (UUID attendu, en minuscules ; « nestor-ia-hub id » en génère un)", id)
	}
	if ids[id] {
		return fmt.Errorf("id %s déjà utilisé", id)
	}
	ids[id] = true
	if al != "" {
		if !reAlias.MatchString(al) {
			return fmt.Errorf("alias %q invalide (minuscules, chiffres et -, 64 caractères au plus)", al)
		}
		if alias[al] {
			return fmt.Errorf("alias %q déjà utilisé", al)
		}
		alias[al] = true
	}
	if n := utf8.RuneCountInString(nom); n < 1 || n > 64 {
		return fmt.Errorf("nom obligatoire, de 1 à 64 caractères")
	}
	return nil
}

// lire décode un fichier en refusant les champs inconnus, l'ajoute à
// l'empreinte et renvoie la ligne de chaque élément de la liste racine.
func lire(chemin, racine string, v any, cfg *Config, h hash.Hash) ([]int, error) {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return nil, &Erreur{chemin, 0, err}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return nil, &Erreur{chemin, 0, err}
	}
	_, _ = h.Write(data)
	cfg.Fichiers = append(cfg.Fichiers, Fichier{Nom: filepath.Base(chemin), Contenu: string(data)})

	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return nil, nil
	}
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == racine {
			var lignes []int
			for _, el := range m.Content[i+1].Content {
				lignes = append(lignes, el.Line)
			}
			return lignes, nil
		}
	}
	return nil, nil
}

func ligne(lignes []int, i int) int {
	if i < len(lignes) {
		return lignes[i]
	}
	return 0
}
