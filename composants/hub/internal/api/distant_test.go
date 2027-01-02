package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	lampe    = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"
	volet    = "01a28e1d-9f6a-7b74-b2cd-02d7616c5603"
	groupe   = "01a28e1d-9f6a-7b74-b2cd-02d7616c5604"
	commande = "01a29b10-0000-7000-8000-000000000001"
)

type pilote struct{ recus []string }

func (p *pilote) Etat(string) modele.Instantane {
	return modele.Instantane{Disponibilite: modele.Disponible, Etat: modele.Etat{modele.Marche: false}}
}

func (p *pilote) Commander(_ context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	p.recus = append(p.recus, id)
	return modele.Etat{c: v}, nil
}
func (p *pilote) nombre() int                      { return len(p.recus) }
func (p *pilote) HorsInventaire() []modele.Inconnu { return nil }

func monter(t *testing.T) (*api.Serveur, *pilote) {
	t.Helper()
	jl, err := journal.Ouvrir(filepath.Join(t.TempDir(), "journal.jsonl"), 100)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = jl.Fermer() })
	p := &pilote{}
	dir := t.TempDir()
	cle, err := jeton.Generer(filepath.Join(dir, "cle.pem"))
	if err != nil {
		t.Fatal(err)
	}
	emetteur := &jeton.Emetteur{HubID: "essai", Cle: cle}
	return &api.Serveur{
		Invites: invites.Ouvrir(invites.Options{Chemin: filepath.Join(dir, invites.Fichier), Jetons: emetteur, Log: slog.New(slog.DiscardHandler),
			Synchronisee: func() (bool, error) { return true, nil }}),
		Config: &config.Config{Profils: modele.Profils{
			{Sujet: "sujet-cognito", Role: modele.Administrateur}, {Sujet: "sujet-utilisateur", Role: modele.Utilisateur},
			{Sujet: "sujet-invite", Role: modele.Invite}}}, Pilote: p, Journal: jl, Log: slog.New(slog.DiscardHandler), Version: "essai",
		Alertes: alertes.Nouveau(nil), Jetons: emetteur,
		Equipements: []modele.Equipement{
			{ID: lampe, Type: modele.Lumiere, Capacites: []modele.Capacite{modele.Marche}},
			{ID: volet, Type: modele.Volet, Capacites: []modele.Capacite{modele.Ouvert, modele.Position}},
		},
		Groupes: []modele.Groupe{{ID: groupe, EquipementIDs: []string{lampe}, Capacites: []modele.Capacite{modele.Marche}}},
	}, p
}

func distante(methode, chemin, corps string) api.Distante {
	return api.Distante{Methode: methode, Chemin: chemin, Corps: []byte(corps),
		Sujet: "sujet-cognito", Role: jeton.RoleAdmin, CommandeID: commande, Recu: time.Now()}
}

// E05 AD-20 : la table du hub et le contrat disent la même chose, et une
// opération sans marque est fermée.
func TestRoutesOuvertesADistance(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	fermees, reglage := map[string]bool{}, map[string]bool{}
	marques := map[api.Ouverture]any{api.Fermee: nil, api.Ouverte: true, api.SelonReglage: "reglage", api.Seulement: "seulement", api.Assistant: "assistant"}
	for _, r := range (&api.Serveur{}).Routes() {
		if marque := doc.Paths.Value(r.Chemin).GetOperation(r.Methode).Extensions["x-distante"]; marque != marques[r.Distante] {
			t.Errorf("%s %s : %v dans openapi.yaml, %v attendu", r.Methode, r.Chemin, marque, marques[r.Distante])
		}
		switch r.Distante {
		case api.Fermee:
			fermees[r.Chemin] = true
		case api.SelonReglage:
			reglage[r.Chemin] = true
		}
	}
	// Les relevés ne sortent jamais (E05-REQ-12).
	for _, c := range []string{"equipements/hors-inventaire", "openapi.yaml", "appareils/echange", "appareils/moi/jeton", "appareils/moi/association"} {
		if !fermees["/api/v1/"+c] {
			t.Errorf("%s est ouverte à distance", c)
		}
	}
	for _, c := range []string{"configuration", "journal", "supervision/zigbee", "supervision/zigbee/maillage"} {
		if !reglage["/api/v1/"+c] {
			t.Errorf("%s ne suit pas le réglage", c)
		}
	}
	if len(fermees) != 5 || len(reglage) != 4 {
		t.Errorf("routes fermées : %v ; selon le réglage : %v", fermees, reglage)
	}
}

func TestRouteFermeeADistance(t *testing.T) {
	s, _ := monter(t)
	appels := []api.Distante{
		distante("GET", "/api/v1/inconnue", ""), distante("PUT", "/api/v1/equipements/"+lampe, "{}"),
		distante("GET", "/api/v1/journal?limite=5", ""),
	}
	for _, r := range s.Routes() {
		if r.Distante == api.Fermee || r.Distante == api.SelonReglage {
			appels = append(appels, distante(r.Methode, r.Chemin, ""))
		}
	}
	for _, d := range appels {
		statut, corps := s.ServirDistante(context.Background(), d)
		if statut != http.StatusForbidden || !strings.Contains(string(corps), `"hors_perimetre_distant"`) {
			t.Errorf("%s %s : %d %s", d.Methode, d.Chemin, statut, corps)
		}
		l := s.Journal.Dernieres(1)[0]
		if l.Origine.Canal != "distante" || l.CommandeID != commande || strings.Contains(l.Action, "?") {
			t.Errorf("journal : %+v", l)
		}
	}
	for _, c := range []string{"", "/", "https://ailleurs.exemple/api/v1/hub", "/api/v1/../v1/hub", "/api/v1//hub", "/api/v1/hub/", "//ailleurs/api/v1/hub"} {
		avant := len(s.Journal.Dernieres(100))
		statut, corps := s.ServirDistante(context.Background(), distante("GET", c, ""))
		if statut != http.StatusForbidden || len(s.Journal.Dernieres(100)) != avant+1 {
			t.Errorf("chemin « %s » : %d %s", c, statut, corps)
		}
	}
}

// E05-REQ-25, AD-19 : même réponse qu'en local, identité et identifiant du message au journal.
func TestCommandesDistantes(t *testing.T) {
	s, p := monter(t)
	statut, corps := s.ServirDistante(context.Background(), distante("POST", "/api/v1/equipements/"+volet+"/commandes", `{"capacite":"ouvert","valeur":true}`))
	if statut != http.StatusOK || len(p.recus) != 1 || p.recus[0] != volet {
		t.Fatalf("volet : %d %s, commandés %v", statut, corps, p.recus)
	}
	statut, corps = s.ServirDistante(context.Background(), distante("POST", "/api/v1/groupes/"+groupe+"/commandes", `{"capacite":"marche","valeur":true}`))
	var r struct{ CommandeID string }
	if err := json.Unmarshal(corps, &r); err != nil || statut != http.StatusOK || r.CommandeID != commande {
		t.Fatalf("groupe : %d %s", statut, corps)
	}
	lignes := s.Journal.Dernieres(10)
	if len(lignes) != 3 { // volet, membre, groupe
		t.Fatalf("journal : %+v", lignes)
	}
	for _, l := range lignes {
		if l.Origine != (journal.Origine{Canal: "distante"}) || l.Auteur.Sujet != "sujet-cognito" || l.CommandeID != commande {
			t.Errorf("journal : %+v", l)
		}
	}
	statut, corps = s.ServirDistante(context.Background(), distante("POST", "/api/v1/equipements/"+lampe+"/commandes", `{"capacite":"marche","valeur":7}`))
	if statut != http.StatusUnprocessableEntity || !strings.Contains(string(corps), "valeur_invalide") {
		t.Errorf("valeur fausse : %d %s", statut, corps)
	}
}

// Un client local ne peut pas se faire passer pour une requête distante.
func TestLeJetonResteExigeEnLocal(t *testing.T) {
	s, _ := monter(t)
	h := httptest.NewServer(s.Handler())
	defer h.Close()
	r, err := http.Get(h.URL + "/api/v1/maison")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if corps, _ := io.ReadAll(r.Body); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sans jeton : %d %s", r.StatusCode, corps)
	}
}

// E06-REQ-51 : les routes techniques suivent le réglage.
func TestReglageTechniqueADistance(t *testing.T) {
	s, _ := monter(t)
	s.TechniqueADistance = true
	statut, corps := s.ServirDistante(context.Background(), distante("GET", "/api/v1/configuration", ""))
	if statut != http.StatusOK {
		t.Errorf("ouverte : %d %s", statut, corps)
	}
	statut, corps = s.ServirDistante(context.Background(), distante("GET", "/api/v1/equipements/hors-inventaire", ""))
	if statut != http.StatusForbidden {
		t.Errorf("hors inventaire : %d %s", statut, corps)
	}
}

// E05-REQ-53 : un compte sans profil n'obtient rien à distance, pas même ce
// qu'un invité lit.
func TestCompteSansProfilADistance(t *testing.T) {
	s, p := monter(t)
	for _, d := range []api.Distante{distante("GET", "/api/v1/hub", ""), distante("POST", "/api/v1/equipements/"+lampe+"/commandes", `{"capacite":"marche","valeur":true}`)} {
		d.Sujet = "inconnu"
		statut, corps := s.ServirDistante(context.Background(), d)
		if statut != http.StatusForbidden || !strings.Contains(string(corps), `"compte_sans_profil"`) {
			t.Errorf("%s %s : %d %s", d.Methode, d.Chemin, statut, corps)
		}
	}
	if len(p.recus) != 0 {
		t.Errorf("commandes parties : %v", p.recus)
	}
}
