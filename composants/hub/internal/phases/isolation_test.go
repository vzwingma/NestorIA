package phases

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// E03 AD-7 et INV-1 : phases ne dépend d'aucun paquet de pilotage (aucun
// équipement commandé) ni du réseau.
func TestAucunPilotage(t *testing.T) {
	const module = "github.com/vzwingma/NestorIA/composants/hub/internal/"
	sortie, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list : %v\n%s", err, sortie)
	}
	deps := strings.Fields(string(sortie))
	for _, interdit := range []string{module + "pilotage", module + "z2m", module + "deconz", module + "freebox", "net/http"} {
		if slices.Contains(deps, interdit) {
			t.Errorf("phases dépend de %s", interdit)
		}
	}
	if !slices.Contains(deps, module+"modele") {
		t.Fatal("liste des dépendances incomplète")
	}
}
