package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const piecesOK = `pieces:
  - id: salon
    nom: Salon
  - id: chambre
    nom: Chambre
`

func ecrire(t *testing.T, pieces, equipements string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FichierPieces), []byte(pieces), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, FichierEquipements), []byte(equipements), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// E01-REQ-01, E01-REQ-03 : la configuration du dépôt se charge (2 pièces, 4 équipements simulés).
func TestConfigurationDuDepot(t *testing.T) {
	cfg, err := Charger("../../config")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Pieces) != 2 || len(cfg.Equipements) != 4 {
		t.Fatalf("attendu 2 pièces et 4 équipements, obtenu %d et %d", len(cfg.Pieces), len(cfg.Equipements))
	}
	for _, e := range cfg.Equipements {
		if e.ID == "" || e.Nom == "" || e.Piece == "" || e.Type == "" || len(e.Capacites) == 0 {
			t.Errorf("équipement incomplet : %+v", e)
		}
	}
}

// E01-REQ-02 : une configuration invalide est refusée en nommant le fichier et l'erreur.
func TestConfigurationInvalide(t *testing.T) {
	eq := func(corps string) string {
		return "equipements:\n  - " + strings.ReplaceAll(corps, "\n", "\n    ") + "\n"
	}
	base := "id: lampe\nnom: Lampe\npiece: salon\ntype: lumiere\nprotocole: zigbee2mqtt\nadresse: lampe"
	cas := []struct {
		nom, pieces, equipements, fichier, message string
	}{
		{"pièce inconnue", piecesOK, eq(strings.Replace(base, "piece: salon", "piece: grenier", 1)), FichierEquipements, `pièce inconnue "grenier"`},
		{"champ inconnu", piecesOK, eq(base + "\ncouleur: rouge"), FichierEquipements, "couleur"},
		{"type inconnu", piecesOK, eq(strings.Replace(base, "lumiere", "volet", 1)), FichierEquipements, "type d'équipement inconnu"},
		{"protocole inconnu", piecesOK, eq(strings.Replace(base, "zigbee2mqtt", "zwave", 1)), FichierEquipements, "protocole"},
		{"adresse joker", piecesOK, eq(strings.Replace(base, "adresse: lampe", "adresse: lampe/#", 1)), FichierEquipements, "adresse"},
		{"id invalide", piecesOK, eq(strings.Replace(base, "id: lampe", "id: Lampe Salon", 1)), FichierEquipements, "identifiant"},
		{"doublon", piecesOK, eq(base) + "  - " + strings.ReplaceAll(strings.Replace(base, "adresse: lampe", "adresse: autre", 1), "\n", "\n    ") + "\n", FichierEquipements, "deux fois"},
		{"pièce sans nom", "pieces:\n  - id: salon\n", eq(base), FichierPieces, "nom manquant"},
		{"aucune pièce", "pieces: []\n", eq(base), FichierPieces, "aucune pièce"},
		{"yaml cassé", piecesOK, "equipements: [", FichierEquipements, "yaml"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			dir := ecrire(t, c.pieces, c.equipements)
			_, err := Charger(dir)
			var e *Erreur
			if !errors.As(err, &e) {
				t.Fatalf("erreur de configuration attendue, obtenu %v", err)
			}
			if filepath.Base(e.Fichier) != c.fichier {
				t.Errorf("fichier nommé %q, attendu %q", e.Fichier, c.fichier)
			}
			if !strings.Contains(err.Error(), c.message) {
				t.Errorf("message %q ne contient pas %q", err.Error(), c.message)
			}
		})
	}
}

func TestFichierAbsent(t *testing.T) {
	_, err := Charger(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), FichierPieces) {
		t.Fatalf("erreur nommant %s attendue, obtenu %v", FichierPieces, err)
	}
}
