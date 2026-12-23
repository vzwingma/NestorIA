//go:debug rsa1024min=0

package main

// La fausse box présente une clé de 512 bits : le réglage ci-dessus sert à ce
// programme de test, jamais au hub livré (cmd/nestor-ia-tydom-tls le vérifie).

import (
	"bytes"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom/faux"
)

// repondre remplace l'entrée standard par ces lignes.
func repondre(t *testing.T, lignes ...string) {
	t.Helper()
	chemin := filepath.Join(t.TempDir(), "entree")
	if err := os.WriteFile(chemin, []byte(strings.Join(lignes, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(chemin)
	if err != nil {
		t.Fatal(err)
	}
	avant := entree
	entree = f
	t.Cleanup(func() { entree = avant; _ = f.Close() })
}

// E02-REQ-12, 13 : empreinte confirmée, accès vérifié puis chiffré, inventaire
// affiché ; rien n'est écrit sinon, et le mot de passe n'est jamais affiché.
func TestAutoriserTydom(t *testing.T) {
	relais := filepath.Join(t.TempDir(), "nestor-ia-tydom-tls")
	if s, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", relais, "../nestor-ia-tydom-tls").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, s)
	}
	relaisTydom = func() string { return relais }
	t.Cleanup(func() { relaisTydom = tydom.RelaisInstalle })
	box, err := faux.Nouvelle(time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: box, TLSConfig: box.TLS(), ReadHeaderTimeout: 5 * time.Second, ErrorLog: slog.NewLogLogger(slog.DiscardHandler, 0)}
	go func() { _ = srv.ServeTLS(l, "", "") }()
	t.Cleanup(func() { _ = srv.Close() })
	t.Setenv("NESTOR_IA_CHIFFREMENT_CLE", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")

	donnees := t.TempDir()
	fichier := filepath.Join(donnees, tydom.FichierAcces)
	autoriser := func(lignes ...string) (string, error) {
		repondre(t, lignes...)
		var sortie bytes.Buffer
		err := executer([]string{"tydom", "autoriser", "--tydom-hote", l.Addr().String(), "--donnees", donnees}, &sortie, io.Discard)
		return sortie.String(), err
	}
	for nom, lignes := range map[string][]string{
		"empreinte refusée":     {"non"},
		"identifiant illisible": {"oui", "ma-box", faux.MotDePasse},
		"mot de passe refusé":   {"oui", faux.Identifiant, "autre"},
	} {
		sortie, err := autoriser(lignes...)
		if err == nil || strings.Contains(sortie+err.Error(), "autre") {
			t.Errorf("%s : %v, %q", nom, err, sortie)
		}
		if _, err := os.Stat(fichier); !os.IsNotExist(err) {
			t.Fatalf("%s : accès écrit", nom)
		}
	}
	sortie, err := autoriser("oui", "00:1a:25:ff:ff:ff", faux.MotDePasse)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sortie, enOctets(box.Empreinte())) || !strings.Contains(sortie, "1001/1001\t") || strings.Contains(sortie, faux.MotDePasse) {
		t.Fatalf("sortie : %q", sortie)
	}
	cle, _ := secrets.Lire("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if a, err := tydom.LireAcces(cle, fichier); err != nil || a.MotDePasse != faux.MotDePasse || a.Empreinte != box.Empreinte() {
		t.Fatal(err)
	}
	if brut, _ := os.ReadFile(fichier); bytes.Contains(brut, []byte(faux.MotDePasse)) {
		t.Fatal("mot de passe en clair")
	}

	// E02 AD-12 : « tydom decrire » avec l'accès enregistré, sans le mot de passe.
	var description bytes.Buffer
	if err := executer([]string{"tydom", "decrire", "--tydom-hote", l.Addr().String(), "--donnees", donnees, faux.AdresseThermostat}, &description, io.Discard); err != nil {
		t.Fatal(err)
	}
	if d := description.String(); !strings.Contains(d, "setpoint : 21 upToDate\n    max=30\n") || strings.Contains(d, faux.MotDePasse) {
		t.Fatalf("description : %q", d)
	}
	if err := executer([]string{"tydom", "decrire", "--tydom-hote", l.Addr().String(), "--donnees", donnees}, io.Discard, io.Discard); err == nil {
		t.Fatal("adresse absente acceptée")
	}
}

func TestAutoriserTydomSansReglage(t *testing.T) {
	for _, c := range []struct{ hote, cle, attendu string }{
		{"", "", "NESTOR_IA_TYDOM_HOTE"},
		{"maison.local", "", "NESTOR_IA_TYDOM_HOTE"},
		{"8.8.8.8", "", "NESTOR_IA_TYDOM_HOTE"},
		{"192.168.1.20", "", "NESTOR_IA_CHIFFREMENT_CLE"},
		{"192.168.1.20", "courte", "NESTOR_IA_CHIFFREMENT_CLE"},
	} {
		t.Setenv("NESTOR_IA_TYDOM_HOTE", c.hote)
		t.Setenv("NESTOR_IA_CHIFFREMENT_CLE", c.cle)
		err := executer([]string{"tydom", "autoriser", "--donnees", t.TempDir()}, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), c.attendu) {
			t.Errorf("%+v : %v", c, err)
		}
	}
}

// E02 AD-5 : l'arrêt attend le plus long délai d'accusé.
func TestDelaiArret(t *testing.T) {
	o := &options{delaiAccuse: 2 * time.Second}
	if d := delaiArret(o, []modele.Equipement{{Protocole: "deconz"}}); d != 5*time.Second {
		t.Error(d)
	}
	if d := delaiArret(o, []modele.Equipement{{Protocole: tydom.Protocole}}); d != 8*time.Second {
		t.Error(d)
	}
}

// E02 AD-7 : la position mémorisée survit au redémarrage.
func TestPositionMemoriseeConservee(t *testing.T) {
	depot := etats.Ouvrir("", slog.New(slog.DiscardHandler))
	p := 40
	depot.Modifier(func(c *etats.Contenu) {
		c.Equipements["v"] = etats.Equipement{Etat: modele.Etat{modele.Position: 0}, PositionMemorisee: &p}
	})
	got := etatsConserves(depot, []modele.Equipement{{ID: "v", Capacites: []modele.Capacite{modele.Position}}})
	if m := got["v"].PositionMemorisee; m == nil || *m != 40 {
		t.Fatalf("%+v", got)
	}
}
