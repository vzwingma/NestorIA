package deconz

import (
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const module = "github.com/vzwingma/NestorIA/composants/hub"

// Seul fichier du paquet integration autorisé à importer deconz (AD-10) : il
// regroupe le câblage et les assertions propres à deCONZ.
const fichierIntegration = "deconz_test.go"

func estDeconz(chemin string) bool {
	return chemin == module+"/internal/deconz" || strings.HasPrefix(chemin, module+"/internal/deconz/")
}

// AD-10 : seuls cmd/nestor-ia-hub, cmd/nestor-ia-sim et
// internal/integration/deconz_test.go importent deconz, tests compris ; le
// retirer après la bascule Zigbee2MQTT ne touche pas le reste du hub.
func TestIsolation(t *testing.T) {
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	sortie, err := exec.Command(goBin, "list", "-deps", "-test", "-f", `{{.ImportPath}}: {{join .Deps " "}}`, "../../...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list : %v\n%s", err, sortie)
	}
	autorises := map[string]bool{
		module + "/cmd/nestor-ia-hub": true, module + "/cmd/nestor-ia-sim": true,
		module + "/internal/integration": true, // contrôlé fichier par fichier ci-dessous
	}
	vus := 0
	for _, ligne := range strings.Split(strings.TrimSpace(string(sortie)), "\n") {
		variante, deps, _ := strings.Cut(ligne, ": ")
		// « p [p.test] » et « p.test » : variantes de test du paquet p.
		paquet, _, _ := strings.Cut(variante, " ")
		paquet = strings.TrimSuffix(paquet, ".test")
		if !strings.HasPrefix(paquet, module+"/") || estDeconz(paquet) {
			continue
		}
		vus++
		for _, d := range strings.Fields(deps) {
			if estDeconz(d) && !autorises[paquet] {
				t.Errorf("%s dépend de %s (AD-10 : seuls cmd/ et integration/deconz_test.go importent deconz)", variante, d)
			}
		}
	}
	if vus < 5 {
		t.Fatalf("go list n'a listé que %d paquets du hub", vus)
	}

	// internal/integration : seul deconz_test.go importe deconz ou faux.
	fichiers, err := filepath.Glob("../integration/*.go")
	if err != nil || len(fichiers) == 0 {
		t.Fatalf("fichiers de internal/integration introuvables : %v", err)
	}
	for _, f := range fichiers {
		ast, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range ast.Imports {
			chemin, _ := strconv.Unquote(imp.Path.Value)
			if estDeconz(chemin) && filepath.Base(f) != fichierIntegration {
				t.Errorf("%s importe %s (AD-10 : seul integration/%s le peut)", f, chemin, fichierIntegration)
			}
		}
	}
}

// E01-REQ-39 : l'inventaire réel de config/ se charge avec le protocole
// deconz : 6 pièces, 17 équipements deCONZ, chacun avec pièce et libellé.
func TestInventaireReel(t *testing.T) {
	config.EnregistrerProtocole(config.Protocole{Nom: Protocole, CleAdresse: CleAdresse, Valider: ValiderAdresse})
	config.EnregistrerProtocole(config.Protocole{Nom: "tydom", CleAdresse: "endpoint", Types: []modele.Type{modele.Volet, modele.Thermostat}})
	cfg, err := config.Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Pieces) != 6 {
		t.Fatalf("6 pièces attendues : %d", len(cfg.Pieces))
	}
	parType, n := map[string]int{}, 0
	for _, e := range cfg.Equipements {
		if e.Protocole != Protocole {
			continue
		}
		n++
		if e.Nom == "" || e.PieceID == "" {
			t.Errorf("équipement %+v", e)
		}
		parType[string(e.Type)]++
	}
	if n != 17 || parType["lumiere"] != 5 || parType["lumiere_switch"] != 2 || parType["capteur_climat"] != 5 || parType["capteur_ouverture"] != 4 || parType["bouton"] != 1 {
		t.Fatalf("répartition %v", parType)
	}
}
