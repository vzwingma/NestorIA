package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	idSalon   = "01a28e1d-9f65-79de-990e-9a89139f2dbb"
	idChambre = "01a28e1d-9f68-793a-8213-af5fbae01a7c"
	idLampe   = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"
	idAutre   = "01a28e1d-9f6c-7d51-97db-840de01d761f"
)

const piecesOK = `pieces:
  - id: ` + idSalon + `
    alias: salon
    nom: Salon
  - id: ` + idChambre + `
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

// E01-REQ-01, E01-REQ-03 : la configuration du dépôt se charge (2 pièces, 5 équipements simulés).
func TestConfigurationDuDepot(t *testing.T) {
	cfg, err := Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Pieces) != 2 || len(cfg.Equipements) != 5 {
		t.Fatalf("attendu 2 pièces et 5 équipements, obtenu %d et %d", len(cfg.Pieces), len(cfg.Equipements))
	}
	for _, e := range cfg.Equipements {
		if !modele.EstUUID(e.ID) || e.Nom == "" || !modele.EstUUID(e.PieceID) || e.Type == "" || len(e.Capacites) == 0 {
			t.Errorf("équipement incomplet : %+v", e)
		}
	}
	if len(cfg.Fichiers) != 2 || cfg.Fichiers[0].Nom != FichierPieces || len(cfg.Empreinte) != 64 {
		t.Errorf("fichiers %v, empreinte %q", cfg.Fichiers, cfg.Empreinte)
	}
}

// L'empreinte change avec le contenu des fichiers.
func TestEmpreinte(t *testing.T) {
	base := "equipements: []\n"
	a, err := Charger(ecrire(t, piecesOK, base))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Charger(ecrire(t, strings.Replace(piecesOK, "Chambre", "Bureau", 1), base))
	if err != nil {
		t.Fatal(err)
	}
	if a.Empreinte == b.Empreinte {
		t.Fatal("empreinte identique pour deux contenus différents")
	}
}

// E01-REQ-02 : une configuration invalide est refusée en nommant le fichier, la ligne et l'erreur.
func TestConfigurationInvalide(t *testing.T) {
	eq := func(corps string) string {
		return "equipements:\n  - " + strings.ReplaceAll(corps, "\n", "\n    ") + "\n"
	}
	base := "id: " + idLampe + "\nalias: lampe\nnom: Lampe\npieceId: " + idSalon + "\ntype: lumiere\nprotocole: zigbee2mqtt\nadresse: { nom: lampe }"
	second := func(corps string) string {
		return eq(base) + "  - " + strings.ReplaceAll(corps, "\n", "\n    ") + "\n"
	}
	autre := strings.NewReplacer(idLampe, idAutre, "alias: lampe", "alias: autre", "nom: lampe", "nom: autre").Replace(base)
	cas := []struct {
		nom, pieces, equipements, fichier, message string
		ligne                                      int
	}{
		{"pièce inconnue", piecesOK, eq(strings.Replace(base, idSalon, idAutre, 1)), FichierEquipements, "ne renvoie à aucune pièce", 2},
		{"champ inconnu", piecesOK, eq(base + "\ncouleur: rouge"), FichierEquipements, "couleur", 0},
		{"type inconnu", piecesOK, eq(strings.Replace(base, "type: lumiere", "type: volet", 1)), FichierEquipements, "type d'équipement inconnu", 2},
		{"protocole inconnu", piecesOK, eq(strings.Replace(base, "zigbee2mqtt", "zwave", 1)), FichierEquipements, "protocole", 2},
		{"adresse joker", piecesOK, eq(strings.Replace(base, "nom: lampe", "nom: lampe/#", 1)), FichierEquipements, "adresse.nom", 2},
		{"adresse absente", piecesOK, eq(strings.Replace(base, "\nadresse: { nom: lampe }", "", 1)), FichierEquipements, "adresse.nom", 2},
		{"id slug", piecesOK, eq(strings.Replace(base, idLampe, "lampe-salon", 1)), FichierEquipements, "UUID attendu", 2},
		{"id majuscules", piecesOK, eq(strings.Replace(base, idLampe, strings.ToUpper(idLampe), 1)), FichierEquipements, "UUID attendu", 2},
		{"id d'une pièce", piecesOK, eq(strings.Replace(base, idLampe, idSalon, 1)), FichierEquipements, "déjà utilisé", 2},
		{"id en double", piecesOK, second(strings.Replace(autre, idAutre, idLampe, 1)), FichierEquipements, "déjà utilisé", 9},
		{"alias en double", piecesOK, second(strings.Replace(autre, "alias: autre", "alias: lampe", 1)), FichierEquipements, "alias \"lampe\" déjà utilisé", 9},
		{"alias invalide", piecesOK, eq(strings.Replace(base, "alias: lampe", "alias: Lampe Salon", 1)), FichierEquipements, "alias", 2},
		{"adresse en double", piecesOK, second(strings.Replace(autre, "nom: autre", "nom: lampe", 1)), FichierEquipements, "déjà utilisée", 9},
		{"nom absent", piecesOK, eq(strings.Replace(base, "\nnom: Lampe", "", 1)), FichierEquipements, "nom obligatoire", 2},
		{"murale sur prise", piecesOK, eq(strings.Replace(base, "type: lumiere", "type: prise", 1) + "\nmurale: true"), FichierEquipements, "murale", 2},
		{"pièce sans nom", "pieces:\n  - id: " + idSalon + "\n", eq(base), FichierPieces, "nom obligatoire", 2},
		{"pièces homonymes", strings.Replace(piecesOK, "Chambre", "Salon", 1), eq(base), FichierPieces, "déjà utilisé", 5},
		{"aucune pièce", "pieces: []\n", eq(base), FichierPieces, "aucune pièce", 0},
		{"yaml cassé", piecesOK, "equipements: [", FichierEquipements, "yaml", 0},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			_, err := Charger(ecrire(t, c.pieces, c.equipements))
			var e *Erreur
			if !errors.As(err, &e) {
				t.Fatalf("erreur de configuration attendue, obtenu %v", err)
			}
			if filepath.Base(e.Fichier) != c.fichier {
				t.Errorf("fichier nommé %q, attendu %q", e.Fichier, c.fichier)
			}
			if c.ligne > 0 && e.Ligne != c.ligne {
				t.Errorf("ligne %d, attendu %d (%v)", e.Ligne, c.ligne, err)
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
