package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/z2m"
)

// Protocoles enregistrés comme le fait cmd/ : zigbee2mqtt tel quel ; deconz
// par un protocole de même nom et de même clé, sans contrôle de format
// (config ne connaît pas le format uniqueid ; AD-10 : seul cmd/ importe
// deconz, qui teste son format).
func TestMain(m *testing.M) {
	EnregistrerProtocole(Protocole{Nom: z2m.Protocole, CleAdresse: z2m.CleAdresse, Valider: z2m.ValiderAdresse})
	EnregistrerProtocole(Protocole{Nom: "deconz", CleAdresse: "uniqueid"})
	EnregistrerProtocole(Protocole{Nom: "tydom", CleAdresse: "endpoint", Types: []modele.Type{modele.Volet, modele.Thermostat}})
	os.Exit(m.Run())
}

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
	ecrireGroupes(t, dir, "groupes: []\n")
	ecrireMesures(t, dir, "mesures: []\n")
	ecrirePhases(t, dir, phasesOK)
	ecrireSupervision(t, dir, supervisionOK)
	ecrireEnergie(t, dir, "tarifs: []\n")
	if err := os.WriteFile(filepath.Join(dir, FichierScenarios), []byte("scenarios: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, FichierProfils), []byte("profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: essai, couleur: bleu, role: administrateur}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func ecrireMesures(t *testing.T, dir, mesures string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FichierMesures), []byte(mesures), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ecrireGroupes(t *testing.T, dir, groupes string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FichierGroupes), []byte(groupes), 0o644); err != nil {
		t.Fatal(err)
	}
}

// E01-REQ-01, E01-REQ-03, AD-7 : les deux configurations du dépôt se
// chargent : la maison (config/, 6 pièces, 16 équipements deconz) et la
// maison simulée des tests (tests/config/, 2 pièces, 5 équipements sim_ et 4
// deconz simulés).
func TestConfigurationsDuDepot(t *testing.T) {
	for _, c := range []struct {
		dossier             string
		pieces, equipements int
		groupes             int
		protocoles          map[string]int
	}{
		{"../../../../config", 6, 22, 6, map[string]int{"deconz": 17, "tydom": 5}},
		{"../../../../tests/config", 2, 15, 5, map[string]int{"zigbee2mqtt": 8, "deconz": 4, "tydom": 3}},
	} {
		cfg, err := Charger(c.dossier)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Pieces) != c.pieces || len(cfg.Equipements) != c.equipements {
			t.Fatalf("%s : attendu %d pièces et %d équipements, obtenu %d et %d", c.dossier, c.pieces, c.equipements, len(cfg.Pieces), len(cfg.Equipements))
		}
		protos := map[string]int{}
		for _, e := range cfg.Equipements {
			protos[e.Protocole]++
			if !modele.EstUUID(e.ID) || e.Nom == "" || !modele.EstUUID(e.PieceID) || e.Type == "" || (len(e.Capacites) == 0 && e.Type != modele.Bouton) || e.Adresse == "" {
				t.Errorf("équipement incomplet : %+v", e)
			}
			if e.Protocole == z2m.Protocole && !strings.HasPrefix(e.Adresse, "sim_") {
				t.Errorf("%s : équipement zigbee2mqtt non simulé %s", c.dossier, e.Adresse)
			}
		}
		for p, n := range c.protocoles {
			if protos[p] != n {
				t.Errorf("%s : %d équipements %s, attendu %d", c.dossier, protos[p], p, n)
			}
		}
		if len(cfg.Groupes) != c.groupes || len(cfg.Fichiers) != 9 || cfg.Fichiers[0].Nom != FichierPieces || len(cfg.Empreinte) != 64 {
			t.Errorf("fichiers %v, empreinte %q", cfg.Fichiers, cfg.Empreinte)
		}
	}
}

// AD-10 : l'adresse se lit par la clé du protocole enregistré et se valide
// par sa fonction ; une même adresse peut servir à deux protocoles.
func TestRegistreDesProtocoles(t *testing.T) {
	EnregistrerProtocole(Protocole{Nom: "essai", CleAdresse: "code", Valider: func(s string) error {
		if !strings.HasPrefix(s, "e-") {
			return errors.New("préfixe e- attendu")
		}
		return nil
	}})
	t.Cleanup(func() {
		muProtocoles.Lock()
		delete(protocoles, "essai")
		muProtocoles.Unlock()
	})
	eq := "equipements:\n  - id: " + idLampe + "\n    nom: Lampe\n    pieceId: " + idSalon + "\n    type: prise\n    protocole: essai\n    adresse: { code: e-1 }\n" +
		"  - id: " + idAutre + "\n    nom: Autre\n    pieceId: " + idSalon + "\n    type: prise\n    protocole: zigbee2mqtt\n    adresse: { nom: e-1 }\n"
	cfg, err := Charger(ecrire(t, piecesOK, eq))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Equipements[0].Adresse != "e-1" || cfg.Equipements[0].Protocole != "essai" {
		t.Fatalf("équipement %+v", cfg.Equipements[0])
	}
	for nom, c := range map[string]struct{ eq, message string }{
		"valeur refusée":  {strings.Replace(eq, "code: e-1", "code: x", 1), "adresse.code \"x\" invalide : préfixe e- attendu"},
		"mauvaise clé":    {strings.Replace(eq, "code: e-1", "nom: e-1", 1), "adresse.code absente"},
		"deux clés":       {strings.Replace(eq, "code: e-1", "code: e-1, nom: e-2", 1), "seule la clé \"code\""},
		"protocole liste": {strings.Replace(eq, "protocole: essai", "protocole: zwave", 1), "deconz, essai, tydom, zigbee2mqtt"},
	} {
		_, err := Charger(ecrire(t, piecesOK, c.eq))
		if err == nil || !strings.Contains(err.Error(), c.message) {
			t.Errorf("%s : %v, attendu %q", nom, err, c.message)
		}
	}
}

// L'empreinte change avec le contenu des fichiers.
func TestEmpreinte(t *testing.T) {
	base := "equipements:\n  - { id: " + idLampe + ", nom: Lampe, pieceId: " + idSalon + ", type: prise, protocole: zigbee2mqtt, adresse: { nom: lampe } }\n"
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
	autre := strings.NewReplacer(idLampe, idAutre, "nom: Lampe", "nom: Autre", "alias: lampe", "alias: autre", "nom: lampe", "nom: autre").Replace(base)
	cas := []struct {
		nom, pieces, equipements, fichier, message string
		ligne                                      int
	}{
		{"pièce inconnue", piecesOK, eq(strings.Replace(base, idSalon, idAutre, 1)), FichierEquipements, "ne renvoie à aucune pièce", 2},
		{"champ inconnu", piecesOK, eq(base + "\ncouleur: rouge"), FichierEquipements, "couleur", 0},
		{"type inconnu", piecesOK, eq(strings.Replace(base, "type: lumiere", "type: inconnu", 1)), FichierEquipements, "type d'équipement inconnu", 2},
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
		{"aucun équipement", piecesOK, "equipements: []\n", FichierEquipements, "aucun équipement", 0},
		{"équipements homonymes", piecesOK, second(strings.Replace(autre, "nom: Autre", "nom: Lampe", 1)), FichierEquipements, "nom \"Lampe\" déjà utilisé", 9},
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
