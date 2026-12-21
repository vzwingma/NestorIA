package integration

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
)

const dossierBruno = "../../../../tests/bruno"

func operationsOpenAPI() map[string]bool {
	ops := map[string]bool{}
	for chemin, item := range doc.Paths.Map() {
		for methode := range item.Operations() {
			ops[methode+" "+chemin] = true
		}
	}
	return ops
}

// E01-REQ-44, E01-REQ-45 : chaque route enregistrée par le hub figure dans le
// document OpenAPI, et inversement.
func TestRoutesEtOpenAPI(t *testing.T) {
	ops := operationsOpenAPI()
	enregistrees := map[string]bool{}
	for _, r := range (&api.Serveur{}).Routes() {
		cle := r.Methode + " " + r.Chemin
		enregistrees[cle] = true
		if !ops[cle] {
			t.Errorf("route %s absente du document OpenAPI", cle)
		}
	}
	for op := range ops {
		if !enregistrees[op] {
			t.Errorf("opération OpenAPI %s non servie par le hub", op)
		}
	}
}

var (
	reMethode = regexp.MustCompile(`(?m)^(get|post|put|patch|delete) \{`)
	reURL     = regexp.MustCompile(`(?m)^\s+url: (\S+)`)
	// reMethodeRefusee : requête qui attend un 405.
	reMethodeRefusee = regexp.MustCompile(`(?m)^\s+res\.status: eq 405$`)
)

// E01-REQ-46 : chaque route de l'API locale a sa requête Bruno.
func TestBrunoParRoute(t *testing.T) {
	couvert := map[string][]string{}
	err := filepath.WalkDir(dossierBruno, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(chemin, ".bru") || strings.Contains(chemin, "environments") {
			return err
		}
		// collection.bru et folder.bru, écrits par Bruno, décrivent un dossier :
		// ce ne sont pas des requêtes.
		if d.Name() == "collection.bru" || d.Name() == "folder.bru" {
			return nil
		}
		data, err := os.ReadFile(chemin)
		if err != nil {
			return err
		}
		m, u := reMethode.FindSubmatch(data), reURL.FindSubmatch(data)
		if m == nil || u == nil {
			t.Errorf("%s : méthode ou url introuvable", chemin)
			return nil
		}
		url := strings.Replace(string(u[1]), "{{baseUrl}}", baseURL, 1)
		req, _ := http.NewRequest(strings.ToUpper(string(m[1])), url, nil)
		route, _, err := routeur.FindRoute(req)
		if err != nil && reMethodeRefusee.Match(data) {
			return nil // méthode non prévue, hors contrat par nature (E01-REQ-69)
		}
		if err != nil {
			t.Errorf("%s : %s %s hors du document OpenAPI", chemin, req.Method, u[1])
			return nil
		}
		cle := req.Method + " " + route.Path
		couvert[cle] = append(couvert[cle], filepath.Base(chemin))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var manquantes []string
	for op := range operationsOpenAPI() {
		if len(couvert[op]) == 0 {
			manquantes = append(manquantes, op)
		}
	}
	sort.Strings(manquantes)
	if len(manquantes) > 0 {
		t.Fatalf("routes sans requête Bruno : %s", strings.Join(manquantes, ", "))
	}
}
