package integration

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const depot = "../../../.."

// envoyer poste un corps brut, éventuellement mal formé.
func envoyer(t *testing.T, base, methode, chemin, corps, j string) (reponse, *http.Request, *http.Response) {
	t.Helper()
	req, _ := http.NewRequest(methode, base+chemin, strings.NewReader(corps))
	req.Header.Set("Content-Type", "application/json")
	if j != "" {
		req.Header.Set("Authorization", "Bearer "+j)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return reponse{res.StatusCode, data, res.Header}, req, res
}

// E01-REQ-69 : 405 et Allow avec jeton ; 401 sans jeton (INV-3) ; 404 hors
// des routes.
func TestMethodeNonPrevue(t *testing.T) {
	for _, c := range []struct{ methode, chemin, permises string }{
		{"POST", "/api/v1/pieces", "GET, HEAD"},
		{"DELETE", "/api/v1/equipements/hors-inventaire", "GET, HEAD"},
		{"PUT", "/api/v1/equipements/" + lumiereSalon, "GET, HEAD"},
		{"GET", "/api/v1/equipements/" + lumiereSalon + "/commandes", "POST"},
	} {
		r, _, _ := envoyer(t, baseURL, c.methode, c.chemin, "", jetonOK)
		if r.statut != 405 || r.entete.Get("Allow") != c.permises || r.json(t)["motif"] != "methode_non_prevue" {
			t.Errorf("%s %s : %d, Allow %q, %s", c.methode, c.chemin, r.statut, r.entete.Get("Allow"), r.corps)
		}
		if r, _, _ := envoyer(t, baseURL, c.methode, c.chemin, "", ""); r.statut != 401 {
			t.Errorf("%s %s sans jeton : %d", c.methode, c.chemin, r.statut)
		}
	}
	if r, _, _ := envoyer(t, baseURL, "GET", "/api/v1/inconnue", "", jetonOK); r.statut != 404 {
		t.Errorf("route inconnue : %d", r.statut)
	}
}

// E01-REQ-70, E01-REQ-71 : corps trop grand ou suivi de données, refus
// journalisé et rien publié.
func TestCorpsMalFormes(t *testing.T) {
	recus := ecouterSet(t)
	valide := `{"capacite":"marche","valeur":true}`
	chemin := "/api/v1/equipements/" + lumiereSalon + "/commandes"
	for nom, c := range map[string]struct {
		corps  string
		statut int
		motif  string
	}{
		"5 Ko dans l'objet": {`{"capacite":"marche","valeur":"` + strings.Repeat("x", 5000) + `"}`, 413, "corps_trop_grand"},
		"5 Ko après":        {valide + strings.Repeat(" ", 5000), 413, "corps_trop_grand"},
		"5 Ko de texte":     {valide + strings.Repeat("x", 5000), 413, "corps_trop_grand"},
		"deux objets":       {valide + valide, 400, "requete_invalide"},
		"texte après":       {valide + "x", 400, "requete_invalide"},
	} {
		r, req, res := envoyer(t, baseURL, "POST", chemin, c.corps, jetonOK)
		verifierContrat(t, req, res, r.corps)
		if r.statut != c.statut || r.json(t)["motif"] != c.motif {
			t.Errorf("%s : %d %s", nom, r.statut, r.corps)
		}
		if e := derniereEntree(t); e["resultat"] != "refus" || e["motif"] != c.motif {
			t.Errorf("%s : journal %v", nom, e)
		}
	}
	if m := recus(); len(m) != 0 {
		t.Fatalf("aucune commande ne doit partir : %v", m)
	}
}

// Revue de la story 1.1 : l'équipement reçoit la commande sans répondre à
// temps, 504 sans_accuse au journal.
func TestSansAccuse(t *testing.T) {
	attendreDispo(t, plafonnier, "disponible")
	piloterSimulateur(t, "sim_plafonnier_chambre", map[string]any{"delaiMs": 2600})
	t.Cleanup(func() {
		time.Sleep(800 * time.Millisecond) // réponse tardive passée avant les tests suivants
		piloterSimulateur(t, "sim_plafonnier_chambre", map[string]any{"delaiMs": 0})
	})
	time.Sleep(100 * time.Millisecond)
	if r := commander(t, plafonnier, "marche", true); r.statut != 504 || r.json(t)["motif"] != "sans_accuse" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	if e := derniereEntree(t); e["resultat"] != "echec" || e["motif"] != "sans_accuse" {
		t.Fatalf("journal %v", e)
	}
}

// piloteTemoin note les commandes reçues ; il attend l'abandon du client si
// bloque est vrai.
type piloteTemoin struct {
	recues chan modele.Capacite
	bloque bool
}

func (p *piloteTemoin) Etat(string) modele.Instantane    { return modele.Instantane{} }
func (p *piloteTemoin) HorsInventaire() []modele.Inconnu { return nil }
func (p *piloteTemoin) Commander(ctx context.Context, _ string, c modele.Capacite, v any) (modele.Etat, error) {
	p.recues <- c
	if p.bloque {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return modele.Etat{c: v}, nil
}

// hubIsole : un hub sans passerelle, avec son propre journal.
func hubIsole(t *testing.T, p api.Pilote, cheminJournal string) (*httptest.Server, *journal.Journal) {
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
	srv := &api.Serveur{Config: cfg, Equipements: cfg.Equipements, Groupes: cfg.Groupes, Pilote: p, Jetons: emetteur, Journal: jl, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, jl
}

// E01-REQ-65, AD-14 : journal impossible à écrire, commande refusée sans rien
// envoyer, puis acceptée une fois le journal réparé.
func TestJournalIndisponible(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	p := &piloteTemoin{recues: make(chan modele.Capacite, 5)}
	ts, _ := hubIsole(t, p, chemin)
	route, corps := "/api/v1/equipements/"+lumiereSalon+"/commandes", `{"capacite":"marche","valeur":true}`
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(chemin, 0o700); err != nil {
		t.Fatal(err)
	}
	r, _, _ := envoyer(t, ts.URL, "POST", route, corps, jetonOK)
	if r.statut != 503 || r.json(t)["motif"] != "journal_indisponible" || len(p.recues) != 0 {
		t.Fatalf("%d %s, %d commande(s) envoyée(s)", r.statut, r.corps, len(p.recues))
	}
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := envoyer(t, ts.URL, "POST", route, corps, jetonOK); r.statut != 200 || len(p.recues) != 1 {
		t.Fatalf("journal réparé : %d %s", r.statut, r.corps)
	}
}

// Revue de la story 1.1 : le client abandonne avant l'accusé (503 annulee).
func TestCommandeAnnulee(t *testing.T) {
	p := &piloteTemoin{recues: make(chan modele.Capacite, 1), bloque: true}
	ts, jl := hubIsole(t, p, "")
	ctx, abandonner := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "POST", ts.URL+"/api/v1/equipements/"+lumiereSalon+"/commandes", strings.NewReader(`{"capacite":"marche","valeur":true}`))
	req.Header.Set("Authorization", "Bearer "+jetonOK)
	fini := make(chan struct{})
	go func() {
		defer close(fini)
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
		}
	}()
	<-p.recues
	abandonner()
	<-fini
	for fin := time.Now().Add(3 * time.Second); time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		if l := jl.Dernieres(1); len(l) == 1 {
			if l[0].Motif != "annulee" || l[0].Resultat != journal.ResultatEchec {
				t.Fatalf("journal %+v", l[0])
			}
			return
		}
	}
	t.Fatal("abandon absent du journal")
}

// E01-REQ-62 : un jeton émis par une horloge en avance de 3 min est accepté.
func TestJetonHorlogeEnRetard(t *testing.T) {
	avance := &jeton.Emetteur{HubID: emetteur.HubID, Cle: emetteur.Cle, Maintenant: func() time.Time { return time.Now().Add(3 * time.Minute) }}
	j, err := avance.Emettre(jeton.Demande{Sujet: "s", Role: jeton.RoleAdmin, Appareil: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if r := appeler(t, "GET", "/api/v1/pieces", nil, j); r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
}

// E01-REQ-73 : un seul contrat OpenAPI dans le dépôt.
func TestContratUnique(t *testing.T) {
	var trouves []string
	err := filepath.WalkDir(depot, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.Name() == "openapi.yaml" {
			trouves = append(trouves, chemin)
		}
		return nil
	})
	if err != nil || len(trouves) != 1 {
		t.Fatalf("un seul openapi.yaml attendu : %v (%v)", trouves, err)
	}
}

// E01-REQ-74 : chaque action GitHub est épinglée par empreinte.
func TestActionsEpinglees(t *testing.T) {
	workflows, _ := filepath.Glob(depot + "/.github/workflows/*.y*ml")
	if len(workflows) == 0 {
		t.Fatal("aucun workflow trouvé")
	}
	uses := regexp.MustCompile(`(?m)^\s*(?:-\s+)?uses:\s*(\S+)`)
	epinglee := regexp.MustCompile(`@[0-9a-f]{40}$`)
	for _, w := range workflows {
		data, err := os.ReadFile(w)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range uses.FindAllStringSubmatch(string(data), -1) {
			if !strings.HasPrefix(m[1], "./") && !epinglee.MatchString(m[1]) {
				t.Errorf("%s : %s non épinglée", filepath.Base(w), m[1])
			}
		}
	}
}
