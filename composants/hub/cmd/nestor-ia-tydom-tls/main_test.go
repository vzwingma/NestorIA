package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const module = "github.com/vzwingma/NestorIA/composants/hub"

func goCmd(t *testing.T, args ...string) string {
	t.Helper()
	sortie, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), args...).CombinedOutput()
	if err != nil {
		t.Fatalf("go %v : %v\n%s", args, err, sortie)
	}
	return string(sortie)
}

// E02-REQ-26, AD-2 : bibliothèque standard seulement, sans HTTP ni JSON.
func TestDependances(t *testing.T) {
	deps := strings.Fields(goCmd(t, "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}} {{end}}", "."))
	if len(deps) != 1 || deps[0] != module+"/cmd/nestor-ia-tydom-tls" {
		t.Fatalf("dépendances hors bibliothèque standard : %v", deps)
	}
	for _, d := range strings.Fields(goCmd(t, "list", "-deps", ".")) {
		if d == "net/http" || strings.HasPrefix(d, "net/http/") || d == "encoding/json" {
			t.Errorf("dépendance interdite : %s", d)
		}
	}
}

// E02-REQ-26, AD-2 : dans les programmes construits, seul le relais accepte
// les clés courtes ; le hub garde les réglages TLS par défaut de Go.
func TestReglageDesProgrammes(t *testing.T) {
	dir := t.TempDir()
	goCmd(t, "build", "-o", dir, "../nestor-ia-hub", ".")
	for programme, attendu := range map[string]bool{"nestor-ia-hub": false, "nestor-ia-tydom-tls": true} {
		infos := goCmd(t, "version", "-m", filepath.Join(dir, programme+suffixe()))
		if strings.Contains(infos, "rsa1024min=0") != attendu {
			t.Errorf("%s : rsa1024min=0 attendu %v\n%s", programme, attendu, infos)
		}
		for _, r := range []string{"tlsrsakex=1", "tls3des=1", "tls10server=1", "x509sha1=1", "x509negativeserial=1"} {
			if strings.Contains(infos, r) {
				t.Errorf("%s : réglage affaibli %s", programme, r)
			}
		}
	}
}

func suffixe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func TestArguments(t *testing.T) {
	empreinte := strings.Repeat("ab", 32)
	for _, cas := range []struct {
		args []string
		ok   bool
	}{
		{[]string{"192.168.1.20:443", empreinte}, true},
		{[]string{"192.168.1.20:443"}, true},
		{[]string{"127.0.0.1:9104", empreinte}, true},
		{nil, false},
		{[]string{"box.local:443", empreinte}, false},        // pas de résolution de nom
		{[]string{"mediation.tydom.com:443"}, false},         // jamais le service distant
		{[]string{"8.8.8.8:443", empreinte}, false},          // adresse publique
		{[]string{"[::ffff:8.8.8.8]:443", empreinte}, false}, // publique, déguisée en IPv6
		{[]string{"192.168.1.20", empreinte}, false},
		{[]string{"192.168.1.20:0", empreinte}, false},
		{[]string{"192.168.1.20:443", "abcd"}, false},
		{[]string{"192.168.1.20:443", ""}, false},
		{[]string{"192.168.1.20:443", empreinte, "x"}, false},
	} {
		if _, _, err := lireArguments(cas.args); (err == nil) != cas.ok {
			t.Errorf("%v : erreur %v, valide attendu %v", cas.args, err, cas.ok)
		}
	}
}
