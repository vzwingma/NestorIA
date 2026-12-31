package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E01-REQ-16 : autorisation par la commande, jeton illisible en clair, puis
// liste des appareils Wi-Fi.
func TestCommandesFreebox(t *testing.T) {
	f := faux.Nouvelle()
	f.Modifier(func(e *faux.Etat) { e.Stations["AA:BB:CC:00:00:01"] = "telephone" })
	srv := httptest.NewServer(f)
	defer srv.Close()
	donnees := t.TempDir()
	var cle bytes.Buffer
	if err := executer([]string{"chiffrement", "generer"}, &cle, io.Discard); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NESTOR_IA_CHIFFREMENT_CLE", strings.TrimSpace(cle.String()))
	args := []string{"--freebox-url", srv.URL, "--donnees", donnees}
	var sortie bytes.Buffer
	if err := executer(append([]string{"freebox", "autoriser"}, args...), &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(donnees, freebox.FichierJeton))
	if err != nil || len(data) == 0 {
		t.Fatal(err)
	}
	sortie.Reset()
	if err := executer(append([]string{"freebox", "appareils"}, args...), &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sortie.String(), "aa:bb:cc:00:00:01\ttelephone") {
		t.Fatalf("appareils : %q", sortie.String())
	}
	attenteAutorisation = time.Millisecond
	f.Modifier(func(e *faux.Etat) { e.Autorisation = "denied" })
	if err := executer(append([]string{"freebox", "autoriser"}, args...), &sortie, io.Discard); err == nil {
		t.Fatal("refus accepté")
	}
	if e := f.Ecritures(); len(e) != 0 {
		t.Fatal(e)
	}
	t.Setenv("NESTOR_IA_CHIFFREMENT_CLE", "")
	if err := executer(append([]string{"freebox", "autoriser"}, args...), &sortie, io.Discard); err == nil || !strings.Contains(err.Error(), "NESTOR_IA_CHIFFREMENT_CLE") {
		t.Fatal(err)
	}
}

// Une valeur présente mais illisible est refusée en nommant la variable.
func TestVariablesIllisibles(t *testing.T) {
	for _, c := range []struct{ variable, valeur, url string }{
		{"NESTOR_IA_TELEPHONES", "aa:bb:cc:00:00:01,pas-une-adresse", freebox.URLDefaut},
		{"NESTOR_IA_CHIFFREMENT_CLE", "courte", freebox.URLDefaut},
		{"NESTOR_IA_FREEBOX_URL", "", "mafreebox"},
	} {
		t.Run(c.variable, func(t *testing.T) {
			if c.valeur != "" {
				t.Setenv(c.variable, c.valeur)
			}
			_, err := configurerFreebox(&options{freeboxURL: c.url})
			if err == nil || !strings.Contains(err.Error(), c.variable) || strings.Contains(err.Error(), "pas-une") {
				t.Fatal(err)
			}
		})
	}
}

// AD-24 : 10 s sans réglage ; plus court seulement, pour les tests.
func TestPeriodeFreebox(t *testing.T) {
	r, err := configurerFreebox(&options{freeboxURL: freebox.URLDefaut})
	if err != nil || r.periode != 10*time.Second {
		t.Fatal(r.periode, err)
	}
	for _, v := range []string{"1", "0s", "-1s", "999ms", "11s"} {
		t.Setenv("NESTOR_IA_FREEBOX_PERIODE", v)
		if _, err := configurerFreebox(&options{freeboxURL: freebox.URLDefaut}); err == nil || !strings.Contains(err.Error(), "NESTOR_IA_FREEBOX_PERIODE") {
			t.Errorf("%q : %v", v, err)
		}
	}
	t.Setenv("NESTOR_IA_FREEBOX_PERIODE", "1s")
	if r, err := configurerFreebox(&options{freeboxURL: freebox.URLDefaut}); err != nil || r.periode != time.Second {
		t.Fatal(r.periode, err)
	}
}

// E01-REQ-23 : seuls les états des capacités encore déclarées sont repris.
func TestEtatsConserves(t *testing.T) {
	depot := etats.Ouvrir("", slog.New(slog.NewTextHandler(io.Discard, nil)))
	depot.Modifier(func(c *etats.Contenu) {
		c.Equipements["a"] = etats.Equipement{Etat: modele.Etat{modele.Marche: true, modele.Niveau: 40}}
	})
	got := etatsConserves(depot, []modele.Equipement{{ID: "a", Capacites: []modele.Capacite{modele.Marche}}, {ID: "b"}})
	if len(got) != 1 || len(got["a"].Etat) != 1 || got["a"].Etat[modele.Marche] != true {
		t.Fatalf("%+v", got)
	}
}

// Secours : la liste déclarée compte seule, comme avant les téléphones appairés.
func TestListeDeSecours(t *testing.T) {
	t.Setenv("NESTOR_IA_TELEPHONES", " AA:BB:CC:00:00:01, ,aa-bb-cc-00-00-01")
	r, err := configurerFreebox(&options{freeboxURL: freebox.URLDefaut})
	if err != nil {
		t.Fatal(err)
	}
	comptes, empreinte := r.comptage(nil)
	c := comptes()
	if !c.Complet || len(c.Empreintes) != 1 || c.Empreintes[0] != empreinte("AA-BB-CC-00-00-01") || empreinte("?") != "" {
		t.Fatal(c)
	}
}
