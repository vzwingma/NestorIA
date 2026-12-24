package ouvertures

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// E03 AD-41 et INV-1 : ouvertures n'importe que modele et alertes ; il ne peut
// commander aucun équipement.
func TestAucunPilotage(t *testing.T) {
	const module = "github.com/vzwingma/NestorIA/composants/hub/internal/"
	sortie, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "list", "-f", `{{join .Imports "\n"}}`, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list : %v\n%s", err, sortie)
	}
	trouve := false
	for _, imp := range strings.Fields(string(sortie)) {
		if !strings.HasPrefix(imp, module) {
			continue
		}
		if imp != module+"modele" && imp != module+"alertes" {
			t.Errorf("ouvertures importe %s", imp)
		}
		trouve = true
	}
	if !trouve {
		t.Fatal("liste des imports incomplète")
	}
}
