package muse_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/muse"
)

const compte = "sujet-cognito"

// canal : un faux hub, qui garde tout ce qu'on lui demande.
type canal struct {
	recus  []messages.Commande
	statut int
	corps  string
	err    error
}

func (c *canal) Commander(_ context.Context, id string, brut []byte) ([]byte, error) {
	var m messages.Commande
	if err := json.Unmarshal(brut, &m); err != nil {
		return nil, err
	}
	c.recus = append(c.recus, m)
	if c.err != nil {
		return nil, c.err
	}
	return json.Marshal(messages.Reponse{Version: messages.Version, CommandeID: id, Statut: c.statut, Corps: json.RawMessage(c.corps)})
}

// annuaireEssai : le nom d'utilisateur du jeton d'essai dit ses groupes.
type annuaireEssai struct{}

func (annuaireEssai) Membre(_ context.Context, utilisateur string) (bool, error) {
	if utilisateur == "panne" {
		return false, errors.New("AccessDeniedException")
	}
	return strings.Contains(utilisateur, "administrateurs"), nil
}

// porte sert la fonction par HTTP, comme le ferait API Gateway.
func porte(t *testing.T, c *canal, groupes string) (string, *bytes.Buffer) {
	t.Helper()
	traces := &bytes.Buffer{}
	log := slog.New(slog.NewJSONHandler(traces, nil))
	p := &muse.Porte{
		Hub:     &api.Handler{Canal: c, Groupe: "administrateurs", Log: slog.New(slog.DiscardHandler), Attente: time.Second},
		Comptes: annuaireEssai{}, Log: log, Emetteur: "https://comptes.test/annuaire", Droit: "nestor-ia/lire",
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		corps, _ := io.ReadAll(r.Body)
		req := requete(groupes, r.Method, r.URL.Path, string(corps))
		for nom := range r.Header {
			req.Headers[strings.ToLower(nom)] = r.Header.Get(nom)
		}
		rep, err := p.Traiter(context.Background(), req)
		if err != nil {
			t.Error(err)
		}
		for nom, valeur := range rep.Headers {
			w.Header().Set(nom, valeur)
		}
		w.WriteHeader(rep.StatusCode)
		_, _ = io.WriteString(w, rep.Body)
	}))
	t.Cleanup(s.Close)
	return s.URL, traces
}

func requete(groupes, methode, chemin, corps string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		Body: corps, RawPath: chemin, Headers: map[string]string{},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			DomainName: "muse.test", HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: methode},
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": compte, "username": groupes}}}},
	}
}

func connecter(t *testing.T, adresse string) *mcp.ClientSession {
	t.Helper()
	s, err := mcp.NewClient(&mcp.Implementation{Name: "essai", Version: "1"}, nil).Connect(t.Context(),
		&mcp.StreamableClientTransport{Endpoint: adresse + muse.Chemin, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func lire(t *testing.T, s *mcp.ClientSession, arguments any) (string, bool) {
	t.Helper()
	r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "lire_maison", Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func maison(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/maison.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUnSeulOutilEnLectureSeule(t *testing.T) { // E09-REQ-15
	adresse, _ := porte(t, &canal{}, "[administrateurs]")
	r, err := connecter(t, adresse).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Tools) != 1 || r.Tools[0].Name != "lire_maison" || !r.Tools[0].Annotations.ReadOnlyHint {
		t.Fatalf("%+v", r.Tools)
	}
}

func TestLireLaMaison(t *testing.T) { // E09-REQ-14, 17
	c := &canal{statut: 200, corps: maison(t)}
	adresse, _ := porte(t, c, "[administrateurs]")
	recu, erreur := lire(t, connecter(t, adresse), nil)
	if erreur {
		t.Fatal(recu)
	}
	attendu, err := os.ReadFile("testdata/muse.json")
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if json.Unmarshal(attendu, &a) != nil || json.Unmarshal([]byte(recu), &b) != nil {
		t.Fatal(recu)
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if !bytes.Equal(ja, jb) {
		t.Errorf("reçu   %s\nattendu %s", jb, ja)
	}
	// Tout ce que le hub sait et que Muse ne doit pas voir est marqué ainsi.
	if strings.Contains(recu, "SECRET") || strings.Contains(recu, "01a2") {
		t.Errorf("donnée retenue transmise : %s", recu)
	}
}

func TestSeuleLaLectureDeLaMaisonPart(t *testing.T) { // E09-REQ-15
	c := &canal{statut: 200, corps: maison(t)}
	adresse, _ := porte(t, c, "[administrateurs]")
	s := connecter(t, adresse)
	lire(t, s, nil)
	// Un argument inconnu est refusé, sans rien demander au hub.
	if r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "lire_maison",
		Arguments: map[string]any{"chemin": "/api/v1/mode", "methode": "PUT"}}); err == nil && !r.IsError {
		t.Error("arguments inconnus acceptés")
	}
	if _, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "commander"}); err == nil {
		t.Error("outil inconnu accepté")
	}
	if len(c.recus) != 1 {
		t.Fatalf("%d requêtes au hub", len(c.recus))
	}
	m := c.recus[0]
	if m.Methode != http.MethodGet || m.Chemin != "/api/v1/maison" || m.Corps != nil || m.Auteur.Sujet != compte {
		t.Errorf("%+v", m)
	}
}

func TestCompteHorsDuGroupe(t *testing.T) { // E09-REQ-16
	c := &canal{statut: 200, corps: `{}`}
	for _, groupes := range []string{"", "[enfants]"} {
		adresse, traces := porte(t, c, groupes)
		r, err := http.Post(adresse+muse.Chemin, "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Errorf("%q : %d", groupes, r.StatusCode)
		}
		if trace := traces.String(); !strings.Contains(trace, "role_insuffisant") {
			t.Errorf("trace du refus : %s", trace)
		}
	}
	// Annuaire muet : ni lecture, ni refus de rôle.
	adresse, _ := porte(t, c, "panne")
	r, err := http.Post(adresse+muse.Chemin, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Body.Close()
	if r.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("annuaire en panne : %d", r.StatusCode)
	}
	if len(c.recus) != 0 {
		t.Error("requête partie au hub")
	}
}

func TestPannesEtTrace(t *testing.T) { // E09-REQ-18, 19
	const muette = "La maison ne répond pas"
	for nom, cas := range map[string]struct {
		c       canal
		message string
		motif   string
	}{
		"hub absent":       {canal{err: api.ErrHubAbsent}, muette, "hub_injoignable"},
		"sans réponse":     {canal{err: api.ErrSansReponse}, muette, "sans_reponse"},
		"réponse en panne": {canal{statut: 500, corps: `{}`}, muette, "Internal Server Error"},
		"forme inattendue": {canal{statut: 200, corps: `{"equipements":"SECRET"}`}, muette, "reponse_illisible"},
		"sans profil":      {canal{statut: 403, corps: `{"motif":"compte_sans_profil"}`}, "n'est associé à personne", "compte_sans_profil"},
	} {
		t.Run(nom, func(t *testing.T) {
			adresse, traces := porte(t, &cas.c, "[administrateurs]")
			recu, erreur := lire(t, connecter(t, adresse), nil)
			if !erreur || !strings.Contains(recu, cas.message) {
				t.Errorf("erreur=%v %s", erreur, recu)
			}
			var ligne struct{ Outil, Compte, Resultat, Motif string }
			if err := json.Unmarshal(traces.Bytes(), &ligne); err != nil {
				t.Fatalf("une ligne attendue : %v %s", err, traces)
			}
			if ligne.Outil != "lire_maison" || ligne.Compte != compte || ligne.Resultat != "echec" || ligne.Motif != cas.motif {
				t.Errorf("%+v", ligne)
			}
		})
	}
	adresse, traces := porte(t, &canal{statut: 200, corps: maison(t)}, "[administrateurs]")
	lire(t, connecter(t, adresse), nil)
	if s := traces.String(); strings.Count(s, "\n") != 1 || !strings.Contains(s, `"resultat":"succes"`) || strings.Contains(s, "Volet") {
		t.Errorf("trace : %s", s)
	}
}

func TestFicheDeDecouverte(t *testing.T) { // E09 AD-14
	adresse, _ := porte(t, &canal{}, "")
	for _, chemin := range []string{"", muse.Chemin} {
		r, err := http.Get(adresse + "/.well-known/oauth-protected-resource" + chemin)
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Resource string   `json:"resource"`
			Serveurs []string `json:"authorization_servers"`
			Droits   []string `json:"scopes_supported"`
		}
		err = json.NewDecoder(r.Body).Decode(&f)
		_ = r.Body.Close()
		if err != nil || f.Resource != "https://muse.test/mcp" || f.Serveurs[0] != "https://comptes.test/annuaire" || f.Droits[0] != "nestor-ia/lire" {
			t.Errorf("%v %+v", err, f)
		}
	}
}

func TestCorpsRefuses(t *testing.T) {
	p := &muse.Porte{Hub: &api.Handler{}, Comptes: annuaireEssai{}, Log: slog.New(slog.DiscardHandler)}
	illisible := requete("[administrateurs]", http.MethodPost, muse.Chemin, "é")
	illisible.IsBase64Encoded = true
	trop := requete("[administrateurs]", http.MethodPost, muse.Chemin, base64.StdEncoding.EncodeToString(make([]byte, 65<<10)))
	trop.IsBase64Encoded = true
	methode := requete("[administrateurs]", "MAUVAISE METHODE", muse.Chemin, "")
	for statut, req := range map[int]events.APIGatewayV2HTTPRequest{400: illisible, 413: trop} {
		if r, err := p.Traiter(t.Context(), req); err != nil || r.StatusCode != statut {
			t.Errorf("%d attendu : %d %v", statut, r.StatusCode, err)
		}
	}
	if r, err := p.Traiter(t.Context(), methode); err != nil || r.StatusCode != 400 {
		t.Errorf("%d %v", r.StatusCode, err)
	}
}
