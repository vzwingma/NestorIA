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
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Fichiers attendus dans le dossier de configuration, dans l'ordre de lecture.
const (
	FichierPieces      = "pieces.yaml"
	FichierEquipements = "equipements.yaml"
	FichierGroupes     = "groupes.yaml"
	FichierMesures     = "mesures.yaml"
	FichierPhases      = "phases.yaml"
	FichierScenarios   = "scenarios.yaml"
)

// Protocole d'équipement accepté dans equipements.yaml. Chaque adaptateur de
// passerelle enregistre le sien depuis cmd/ (AD-10) : config ne connaît ni
// les protocoles ni le format de leurs adresses.
type Protocole struct {
	Nom        string             // valeur de « protocole » (ex. zigbee2mqtt)
	CleAdresse string             // seule clé de « adresse » (ex. nom)
	Valider    func(string) error // contrôle de la valeur de l'adresse
	// Types admis ; vide pour une passerelle Zigbee : tous, sauf ceux de Tydom (volet, thermostat).
	Types []modele.Type
}

func (p Protocole) admet(t modele.Type) bool {
	if len(p.Types) == 0 {
		return t != modele.Volet && t != modele.Thermostat
	}
	return slices.Contains(p.Types, t)
}

var (
	muProtocoles sync.RWMutex
	protocoles   = map[string]Protocole{}
)

// EnregistrerProtocole rend un protocole utilisable dans la configuration ;
// un second enregistrement du même nom remplace le premier.
func EnregistrerProtocole(p Protocole) {
	muProtocoles.Lock()
	defer muProtocoles.Unlock()
	protocoles[p.Nom] = p
}

func protocole(nom string) (Protocole, bool) {
	muProtocoles.RLock()
	defer muProtocoles.RUnlock()
	p, ok := protocoles[nom]
	return p, ok
}

func nomsProtocoles() string {
	muProtocoles.RLock()
	defer muProtocoles.RUnlock()
	noms := make([]string, 0, len(protocoles))
	for n := range protocoles {
		noms = append(noms, n)
	}
	sort.Strings(noms)
	return strings.Join(noms, ", ")
}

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
	Groupes     []modele.Groupe
	Mesures     []modele.MesureDeclaree
	Calendrier  modele.Calendrier
	Scenarios   []modele.Scenario
	Supervision modele.Reglages
	Profils     modele.Profils
	Tarifs      []modele.Tarif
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
		Plan  *struct {
			X       *int `yaml:"x"`
			Y       *int `yaml:"y"`
			Largeur *int `yaml:"largeur"`
			Hauteur *int `yaml:"hauteur"`
		} `yaml:"plan"`
	} `yaml:"pieces"`
}

type fichierEquipements struct {
	Equipements []struct {
		ID        string            `yaml:"id"`
		Alias     string            `yaml:"alias"`
		Nom       string            `yaml:"nom"`
		PieceID   string            `yaml:"pieceId"`
		Type      string            `yaml:"type"`
		Protocole string            `yaml:"protocole"`
		Adresse   map[string]string `yaml:"adresse"`
		Murale    bool              `yaml:"murale"`
		Plan      *pointYAML        `yaml:"plan"`
	} `yaml:"equipements"`
}

type pointYAML struct {
	X *int `yaml:"x"`
	Y *int `yaml:"y"`
}

// lirePoint contrôle une place sur la carte Zigbee (E06 AD-25).
func lirePoint(p *pointYAML) (*modele.Point, error) {
	if p == nil {
		return nil, nil
	}
	if p.X == nil || p.Y == nil || *p.X < 0 || *p.X > 100 || *p.Y < 0 || *p.Y > 100 {
		return nil, errors.New("plan : « x » et « y » de 0 à 100 attendus")
	}
	return &modele.Point{X: *p.X, Y: *p.Y}, nil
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
		piece := modele.Piece{ID: p.ID, Alias: p.Alias, Nom: p.Nom, Ordre: p.Ordre}
		if q := p.Plan; q != nil {
			if piece.Plan, err = lirePlan(q.X, q.Y, q.Largeur, q.Hauteur); err != nil {
				return nil, ko("%v", err)
			}
		}
		cfg.Pieces = append(cfg.Pieces, piece)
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
	if len(fe.Equipements) == 0 {
		return nil, &Erreur{cheminE, 0, errors.New("aucun équipement déclaré")}
	}
	adresses, nomsE := map[string]bool{}, map[string]bool{}
	for i, e := range fe.Equipements {
		ko := func(format string, a ...any) error {
			return &Erreur{cheminE, ligne(lignesE, i), fmt.Errorf("équipement n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if err := verifierIdentite(e.ID, e.Alias, e.Nom, ids, alias); err != nil {
			return nil, ko("%v", err)
		}
		if nomsE[e.Nom] {
			return nil, ko("nom %q déjà utilisé par un autre équipement", e.Nom)
		}
		nomsE[e.Nom] = true
		if !pieces[e.PieceID] {
			return nil, ko("pieceId %q ne renvoie à aucune pièce", e.PieceID)
		}
		caps, err := modele.CapacitesDe(modele.Type(e.Type))
		if err != nil {
			return nil, ko("%v", err)
		}
		proto, ok := protocole(e.Protocole)
		if !ok {
			return nil, ko("protocole %q non pris en charge (attendu : %s)", e.Protocole, nomsProtocoles())
		}
		if !proto.admet(modele.Type(e.Type)) {
			return nil, ko("le type %s n'est pas admis avec le protocole %s", e.Type, proto.Nom)
		}
		adr, err := lireAdresse(proto, e.Adresse)
		if err != nil {
			return nil, ko("%v", err)
		}
		cleUnique := proto.Nom + "/" + adr
		if adresses[cleUnique] {
			return nil, ko("adresse.%s %q déjà utilisée", proto.CleAdresse, adr)
		}
		if e.Murale && modele.Type(e.Type) != modele.Lumiere && modele.Type(e.Type) != modele.LumiereSwitch {
			return nil, ko("« murale » ne s'applique qu'aux lumières")
		}
		plan, err := lirePoint(e.Plan)
		if err != nil {
			return nil, ko("%v", err)
		}
		adresses[cleUnique] = true
		cfg.Equipements = append(cfg.Equipements, modele.Equipement{
			ID: e.ID, Alias: e.Alias, Nom: e.Nom, PieceID: e.PieceID, Type: modele.Type(e.Type),
			Protocole: e.Protocole, Adresse: adr, Murale: e.Murale, Capacites: caps, Plan: plan,
		})
	}
	if err := chargerGroupes(dir, cfg, h, pieces, ids, alias); err != nil {
		return nil, err
	}
	if err := chargerMesures(dir, cfg, h); err != nil {
		return nil, err
	}
	if err := chargerProfils(dir, cfg, h, ids, alias); err != nil {
		return nil, err
	}
	if err := chargerPhases(dir, cfg, h); err != nil {
		return nil, err
	}
	if err := chargerSupervision(dir, cfg, h); err != nil {
		return nil, err
	}
	if err := chargerScenarios(dir, cfg, h, ids, alias); err != nil {
		return nil, err
	}
	if err := chargerEnergie(dir, cfg, h); err != nil {
		return nil, err
	}
	cfg.Empreinte = hex.EncodeToString(h.Sum(nil))
	return cfg, nil
}

// lirePlan contrôle la place d'une pièce : les quatre valeurs, sans sortir du
// plan (E06 AD-11).
func lirePlan(x, y, largeur, hauteur *int) (*modele.Plan, error) {
	if x == nil || y == nil || largeur == nil || hauteur == nil {
		return nil, errors.New("plan : x, y, largeur et hauteur sont attendus ensemble")
	}
	p := &modele.Plan{X: *x, Y: *y, Largeur: *largeur, Hauteur: *hauteur}
	if p.X < 0 || p.Y < 0 || p.Largeur < 1 || p.Hauteur < 1 || p.X+p.Largeur > 100 || p.Y+p.Hauteur > 100 {
		return nil, errors.New("plan : x et y de 0 à 100, largeur et hauteur de 1 à 100, sans sortir du plan")
	}
	return p, nil
}

// lireAdresse contrôle que « adresse » porte la seule clé du protocole et
// que sa valeur est valide pour ce protocole.
func lireAdresse(p Protocole, adresse map[string]string) (string, error) {
	v, ok := adresse[p.CleAdresse]
	if !ok || v == "" {
		return "", fmt.Errorf("adresse.%s absente (protocole %s)", p.CleAdresse, p.Nom)
	}
	if len(adresse) != 1 {
		return "", fmt.Errorf("adresse : seule la clé %q est attendue pour le protocole %s", p.CleAdresse, p.Nom)
	}
	if p.Valider != nil {
		if err := p.Valider(v); err != nil {
			return "", fmt.Errorf("adresse.%s %q invalide : %v", p.CleAdresse, v, err)
		}
	}
	return v, nil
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
