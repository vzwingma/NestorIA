package tydom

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

// Seul fichier du paquet integration autorisé à importer tydom (E02 AD-1) : il
// regroupe le câblage et les assertions propres à Tydom.
const fichierIntegration = "tydom_test.go"

func estTydom(chemin string) bool {
	return chemin == module+"/internal/tydom" || strings.HasPrefix(chemin, module+"/internal/tydom/")
}

// E02 AD-1 : seuls cmd/nestor-ia-hub, cmd/nestor-ia-sim et
// internal/integration/tydom_test.go importent tydom, tests compris.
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
		if !strings.HasPrefix(paquet, module+"/") || estTydom(paquet) {
			continue
		}
		vus++
		for _, d := range strings.Fields(deps) {
			if estTydom(d) && !autorises[paquet] {
				t.Errorf("%s dépend de %s (E02 AD-1 : seuls cmd/ et integration/tydom_test.go importent tydom)", variante, d)
			}
		}
	}
	if vus < 5 {
		t.Fatalf("go list n'a listé que %d paquets du hub", vus)
	}

	// internal/integration : seul tydom_test.go importe tydom ou faux.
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
			if estTydom(chemin) && filepath.Base(f) != fichierIntegration {
				t.Errorf("%s importe %s (E02 AD-1 : seul integration/%s le peut)", f, chemin, fichierIntegration)
			}
		}
	}
}

// L'inventaire réel de config/ (repris de TYDOM_DEVICES) : 4 volets, le
// thermostat et les 3 groupes de Groupes_Volets.lua.
func TestInventaireReel(t *testing.T) {
	config.EnregistrerProtocole(config.Protocole{Nom: Protocole, CleAdresse: CleAdresse, Valider: ValiderAdresse, Types: Types()})
	config.EnregistrerProtocole(config.Protocole{Nom: "deconz", CleAdresse: "uniqueid"})
	cfg, err := config.Charger("../../../../config")
	if err != nil {
		t.Fatal(err)
	}
	n := map[modele.Type]int{}
	for _, e := range cfg.Equipements {
		if (e.Type == modele.Volet || e.Type == modele.Thermostat) != (e.Protocole == Protocole) {
			t.Errorf("équipement %+v", e)
		}
		n[e.Type]++
	}
	parAlias := map[string]int{}
	for _, g := range cfg.Groupes {
		if g.Famille == modele.FamilleVolets {
			parAlias[g.Alias] = len(g.EquipementIDs)
		}
	}
	if n[modele.Volet] != 4 || n[modele.Thermostat] != 1 || len(parAlias) != 3 || parAlias["volets-salon"] != 2 || parAlias["volets-chambres"] != 2 || parAlias["tous-volets"] != 4 {
		t.Fatalf("%v, groupes %v", n, parAlias)
	}
}
