package integration

// Story 3.1 : mode, réglage Été, phase et jours fériés.

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
)

// statut d'une clé dans la liste publiée.
func statut(t *testing.T, cle string) map[string]any {
	t.Helper()
	r := appeler(t, "GET", "/api/v1/statuts", nil, jetonOK)
	for _, v := range r.json(t)["statuts"].([]any) {
		if s := v.(map[string]any); s["cle"] == cle {
			return s
		}
	}
	t.Fatalf("statut %s absent : %s", cle, r.corps)
	return nil
}

func choisir(t *testing.T, cle string, valeur any, j string) reponse {
	t.Helper()
	return appeler(t, "PUT", "/api/v1/statuts/"+cle, map[string]any{"valeur": valeur}, j)
}

// remettre rétablit mode et Été à la fin d'un test (hub partagé).
func remettre(t *testing.T) {
	t.Cleanup(func() {
		choisir(t, "mode", "normal", jetonOK)
		choisir(t, "ete", "inactif", jetonOK)
	})
}

// E03-REQ-01, 08 : la phase et la suivante. « inconnue » reste possible en mode
// externe, si la machine n'a pas synchronisé son horloge.
func TestPhasePubliee(t *testing.T) {
	s := statut(t, "phase")
	if s["valeur"] == "inconnue" {
		if s["prochaine"] != nil {
			t.Fatalf("phase inconnue avec une suivante : %v", s)
		}
		return
	}
	p, ok := s["prochaine"].(map[string]any)
	if !slices.Contains(modele.Phases, s["valeur"].(string)) || s["depuis"] == nil || !ok || p["prevueLe"] == nil ||
		!slices.Contains(modele.Phases, p["valeur"].(string)) {
		t.Fatalf("phase %v", s)
	}
}

// E03-REQ-13, 14, 17, 48, 49 : un administrateur choisit le mode et l'Été, qui
// se cumulent et sont journalisés ; aucun équipement n'est commandé.
func TestModeEtEte(t *testing.T) {
	remettre(t)
	recus := ecouterSet(t)
	for _, c := range [][2]string{{"mode", "vacances"}, {"ete", "actif"}} {
		r := choisir(t, c[0], c[1], jetonOK)
		if r.statut != 200 || r.json(t)["valeur"] != c[1] || r.json(t)["cle"] != c[0] || r.json(t)["depuis"] == nil {
			t.Fatalf("%v : %d %s", c, r.statut, r.corps)
		}
		e := derniereEntree(t)
		auteur := e["auteur"].(map[string]any)
		if e["type"] != "commande" || e["action"] != c[0] || e["valeur"] != c[1] || e["resultat"] != "succes" ||
			e["equipementId"] != nil || auteur["sujet"] != "admin-test" || e["origine"].(map[string]any)["canal"] != "locale" {
			t.Fatalf("journal %v", e)
		}
	}
	mode, ete := statut(t, "mode"), statut(t, "ete")
	if mode["valeur"] != "vacances" || ete["valeur"] != "actif" {
		t.Fatal(mode, ete)
	}
	// La valeur en cours : 200, « depuis » inchangé.
	if r := choisir(t, "mode", "vacances", jetonOK); r.statut != 200 || r.json(t)["depuis"] != mode["depuis"] {
		t.Fatalf("%d %s, depuis %v", r.statut, r.corps, mode["depuis"])
	}
	if m := recus(); len(m) != 0 {
		t.Fatalf("aucun équipement ne doit être commandé : %v", m)
	}
}

// E03-REQ-15 à 17 : refus journalisés, mode et Été inchangés.
func TestModeRefus(t *testing.T) {
	enfant, err := emetteur.Emettre(jeton.Demande{Sujet: "enfant-test", Role: jeton.RoleEnfant, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	avant := []any{statut(t, "mode")["valeur"], statut(t, "ete")["valeur"]}
	verifier := func(nom, cle string, r reponse, code int, motif string) {
		t.Helper()
		if r.statut != code || r.json(t)["motif"] != motif {
			t.Errorf("%s : %d %s", nom, r.statut, r.corps)
		}
		if e := derniereEntree(t); e["action"] != cle || e["resultat"] != "refus" || e["motif"] != motif {
			t.Errorf("%s : journal %v", nom, e)
		}
	}
	verifier("enfant, mode", "mode", choisir(t, "mode", "vacances", enfant), 403, "role_insuffisant")
	verifier("enfant, Été", "ete", choisir(t, "ete", "actif", enfant), 403, "role_insuffisant")
	verifier("mode ete", "mode", choisir(t, "mode", "ete", jetonOK), 422, "valeur_invalide")
	verifier("Été oui", "ete", choisir(t, "ete", "oui", jetonOK), 422, "valeur_invalide")
	verifier("booléen", "ete", choisir(t, "ete", true, jetonOK), 422, "valeur_invalide")
	for _, cle := range []string{"mode", "ete"} {
		for nom, c := range map[string]struct {
			corps string
			code  int
			motif string
		}{
			"vide":          {``, 400, "requete_invalide"},
			"sans valeur":   {`{}`, 400, "requete_invalide"},
			"champ en trop": {`{"valeur":"actif","autre":1}`, 400, "requete_invalide"},
			"deux objets":   {`{"valeur":"actif"}{}`, 400, "requete_invalide"},
			"5 Ko":          {`{"valeur":"` + strings.Repeat("x", 5000) + `"}`, 413, "corps_trop_grand"},
		} {
			r, req, res := envoyer(t, baseURL, "PUT", "/api/v1/statuts/"+cle, c.corps, jetonOK)
			verifierContrat(t, req, res, r.corps)
			verifier(cle+", "+nom, cle, r, c.code, c.motif)
		}
		if r := choisir(t, cle, "actif", ""); r.statut != http.StatusUnauthorized {
			t.Errorf("%s sans jeton : %d", cle, r.statut)
		}
	}
	if apres := []any{statut(t, "mode")["valeur"], statut(t, "ete")["valeur"]}; !slices.Equal(avant, apres) {
		t.Fatalf("mode et Été changés : %v puis %v", avant, apres)
	}
}

// E03-REQ-47 : les fériés d'une année, ou de l'année en cours.
func TestJoursFeriesConsultables(t *testing.T) {
	const route = "/api/v1/configuration/jours-feries"
	r := appeler(t, "GET", route+"?annee=2027", nil, jetonOK)
	liste := r.json(t)["joursFeries"].([]any)
	if r.statut != 200 || r.json(t)["annee"] != 2027.0 || len(liste) != 11 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	if premier := liste[0].(map[string]any); premier["date"] != "2027-01-01" || premier["nom"] != "Jour de l'an" {
		t.Fatal(premier)
	}
	if r := appeler(t, "GET", route, nil, jetonOK); r.statut != 200 || len(r.json(t)["joursFeries"].([]any)) != 11 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	for _, annee := range []string{"1900", "1999", "2100", "deux-mille", ""} {
		// Hors du contrat par nature : la requête n'est pas validée, la réponse si.
		if r := appeler(t, "GET", route+"?annee="+annee, nil, jetonOK); r.statut != 422 || r.json(t)["motif"] != "valeur_invalide" {
			t.Errorf("%q : %d %s", annee, r.statut, r.corps)
		}
	}
	if r := appeler(t, "GET", route, nil, ""); r.statut != http.StatusUnauthorized {
		t.Errorf("sans jeton : %d", r.statut)
	}
}

// hubPhases : un hub isolé dont les phases sont conservées dans un fichier.
func hubPhases(t *testing.T, cheminEtats, cheminJournal string, recues chan modele.Capacite) string {
	t.Helper()
	cfg, err := config.Charger(dossierConfig)
	if err != nil {
		t.Fatal(err)
	}
	jl, err := journal.Ouvrir(cheminJournal, 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = jl.Fermer() })
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := phases.Nouveau(phases.Options{
		Calendrier: cfg.Calendrier, Position: phases.PositionDefaut, Depot: etats.Ouvrir(cheminEtats, log), Log: log,
		Synchronisee: func() (bool, error) { return true, nil },
	})
	srv := &api.Serveur{Config: cfg, Pilote: &piloteTemoin{recues: recues}, Phases: m, Jetons: emetteur, Journal: jl, Log: log}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts.URL
}

// E03-REQ-09, 18 : après un redémarrage, mode et Été sont restaurés, sans
// commande vers un équipement.
func TestRedemarrageModeEtEte(t *testing.T) {
	dir := t.TempDir()
	chemin, jl := filepath.Join(dir, "etats.json"), filepath.Join(dir, "journal.jsonl")
	recues := make(chan modele.Capacite, 5)
	recus := ecouterSet(t)
	base := hubPhases(t, chemin, jl, recues)
	for cle, valeur := range map[string]string{"mode": "vacances", "ete": "actif"} {
		if r, _, _ := envoyer(t, base, "PUT", "/api/v1/statuts/"+cle, `{"valeur":"`+valeur+`"}`, jetonOK); r.statut != 200 {
			t.Fatalf("%s : %d %s", cle, r.statut, r.corps)
		}
	}
	avant, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	// Nouveau hub sur le même fichier : mêmes mode, Été et phase.
	base = hubPhases(t, chemin, jl, recues)
	for cle, valeur := range map[string]string{"mode": "vacances", "ete": "actif"} {
		r, _, _ := envoyer(t, base, "PUT", "/api/v1/statuts/"+cle, `{"valeur":"`+valeur+`"}`, jetonOK)
		if r.statut != 200 || r.json(t)["valeur"] != valeur || !strings.Contains(string(avant), r.json(t)["depuis"].(string)) {
			t.Fatalf("%s non restauré : %d %s\n%s", cle, r.statut, r.corps, avant)
		}
	}
	if len(recues) != 0 || len(recus()) != 0 {
		t.Fatal("un équipement a été commandé")
	}
	var a, b etats.Contenu
	apres, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(json.Unmarshal(avant, &a), json.Unmarshal(apres, &b)); err != nil {
		t.Fatal(err)
	}
	if a.Phase.Valeur == "" || a.Phase != b.Phase {
		t.Fatalf("phase non restaurée : %+v puis %+v", a.Phase, b.Phase)
	}
}

// AD-14 : journal impossible à écrire, la valeur ne change pas.
func TestModeJournalIndisponible(t *testing.T) {
	dir := t.TempDir()
	etatsF, jl := filepath.Join(dir, "etats.json"), filepath.Join(dir, "journal.jsonl")
	base := hubPhases(t, etatsF, jl, nil)
	if err := os.Remove(jl); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(jl, 0o700); err != nil {
		t.Fatal(err)
	}
	r, _, _ := envoyer(t, base, "PUT", "/api/v1/statuts/mode", `{"valeur":"vacances"}`, jetonOK)
	if r.statut != 503 || r.json(t)["motif"] != "journal_indisponible" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	if data, _ := os.ReadFile(etatsF); strings.Contains(string(data), "vacances") {
		t.Fatalf("mode changé : %s", data)
	}
}
