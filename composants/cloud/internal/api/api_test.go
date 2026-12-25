package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

const lampe = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"

type canal struct {
	recu    *messages.Commande
	reponse func(messages.Commande) messages.Reponse
	brut    func(commandeID string) []byte
	err     error
}

func (c *canal) Commander(ctx context.Context, id string, brut []byte) ([]byte, error) {
	var m messages.Commande
	if err := json.Unmarshal(brut, &m); err != nil {
		return nil, err
	}
	c.recu = &m
	if c.err != nil {
		return nil, c.err
	}
	if c.brut != nil {
		return c.brut(id), nil
	}
	if c.reponse == nil {
		<-ctx.Done()
		return nil, api.ErrSansReponse
	}
	return json.Marshal(c.reponse(m))
}

func relayer(statut int, corps string) func(messages.Commande) messages.Reponse {
	return func(m messages.Commande) messages.Reponse {
		return messages.Reponse{Version: 2, CommandeID: m.CommandeID, Statut: statut, Corps: json.RawMessage(corps), DelaiHubMs: 18.2}
	}
}

func requete(groupes, methode, chemin, corps string) events.APIGatewayV2HTTPRequest {
	chemin, parametres, _ := strings.Cut(chemin, "?")
	return events.APIGatewayV2HTTPRequest{
		Body: corps, RawPath: chemin, RawQueryString: parametres,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: methode},
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": "sujet-cognito", "cognito:groups": groupes}}}},
	}
}

const (
	admin    = "[administrateurs]"
	allumer  = `{"capacite":"marche","valeur":true}`
	commande = "/api/v1/equipements/" + lampe + "/commandes"
)

// ordre est la commande d'une lumière par un administrateur.
func ordre(groupes, corps string) events.APIGatewayV2HTTPRequest {
	return requete(groupes, http.MethodPost, commande, corps)
}

func traiter(t *testing.T, c *canal, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, map[string]any, string) {
	t.Helper()
	var journal bytes.Buffer
	h := &api.Handler{Canal: c, Groupe: "administrateurs", Log: slog.New(slog.NewJSONHandler(&journal, nil)), Attente: 20 * time.Millisecond}
	res, err := h.Traiter(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	conforme(t, req, res)
	var corps map[string]any
	if err := json.Unmarshal([]byte(res.Body), &corps); err != nil {
		t.Fatal(err)
	}
	return res, corps, journal.String()
}

// conforme vérifie la réponse contre contrat-distant.yaml.
func conforme(t *testing.T, req events.APIGatewayV2HTTPRequest, res events.APIGatewayV2HTTPResponse) {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile("../../contrat-distant.yaml")
	if err != nil {
		t.Fatal(err)
	}
	entree := "/api/v1/{chemin}"
	if strings.HasPrefix(req.RawPath, "/invite/") {
		entree = "/invite" + entree
	}
	chemin := doc.Paths.Value(entree)
	operation := chemin.GetOperation(req.RequestContext.HTTP.Method)
	if operation == nil {
		return // méthode que la passerelle n'envoie jamais
	}
	entetes := http.Header{}
	for k, v := range res.Headers {
		entetes.Set(k, v)
	}
	r := httptest.NewRequest(req.RequestContext.HTTP.Method, "/api/v1/x", nil)
	openapi3filter.RegisterBodyDecoder("application/problem+json", openapi3filter.JSONBodyDecoder)
	err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: r,
			Route: &routers.Route{Spec: doc, PathItem: chemin, Method: r.Method, Operation: operation}},
		Status: res.StatusCode, Header: entetes,
		Body:    io.NopCloser(strings.NewReader(res.Body)),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	})
	if err != nil {
		t.Errorf("réponse %d hors contrat : %v\n%s", res.StatusCode, err, res.Body)
	}
}

func TestLectureRelayee(t *testing.T) { // E05-REQ-23, 24, AD-19
	c := &canal{reponse: relayer(200, `{"alertes":[{"message":"secret-de-la-maison"}]}`)}
	res, corps, journal := traiter(t, c, requete("[enfants administrateurs]", http.MethodGet, "/api/v1/alertes?etat=ouverte", ""))
	if res.StatusCode != 200 || len(corps["alertes"].([]any)) != 1 || res.Headers["Cache-Control"] != "no-store" {
		t.Fatalf("%d %v", res.StatusCode, corps)
	}
	m := c.recu
	if m.Version != 2 || m.Methode != http.MethodGet || m.Chemin != "/api/v1/alertes?etat=ouverte" || m.Corps != nil ||
		m.Auteur.Sujet != "sujet-cognito" || m.Auteur.Role != "admin" || m.Nature != "humain" ||
		m.ExpireLe.Sub(m.EmiseLe) != 4*time.Second {
		t.Errorf("message : %+v", m)
	}
	for _, prive := range []string{"secret-de-la-maison", "etat=ouverte", "alertes", "sujet-cognito"} {
		if strings.Contains(journal, prive) {
			t.Errorf("%q au journal : %s", prive, journal)
		}
	}
	if !strings.Contains(journal, m.CommandeID) {
		t.Errorf("commandeId absent du journal : %s", journal)
	}
}

func TestCommandeRelayee(t *testing.T) { // E05-REQ-25 : le statut et le corps du hub, sans changement
	for _, statut := range []int{200, 207, 403, 422, 504} {
		c := &canal{reponse: relayer(statut, `{"title":"t","status":504,"motif":"sans_accuse","x":1}`)}
		res, corps, _ := traiter(t, c, ordre(admin, allumer))
		if res.StatusCode != statut || corps["x"] != 1.0 || string(c.recu.Corps) != allumer {
			t.Errorf("%d %v %s", res.StatusCode, corps, c.recu.Corps)
		}
	}
}

func TestCorpsEnBase64(t *testing.T) {
	req := ordre(admin, base64.StdEncoding.EncodeToString([]byte(allumer)))
	req.IsBase64Encoded = true
	c := &canal{reponse: relayer(200, "{}")}
	if res, corps, _ := traiter(t, c, req); res.StatusCode != 200 || string(c.recu.Corps) != allumer {
		t.Fatalf("%d %v", res.StatusCode, corps)
	}
}

// Une commande sans contenu part telle quelle : l'application n'envoie ni corps
// ni type pour l'essai de notification et le relevé du maillage.
func TestCommandeSansCorps(t *testing.T) {
	c := &canal{reponse: relayer(200, `{"envoye":true}`)}
	res, corps, _ := traiter(t, c, requete(admin, http.MethodPost, "/api/v1/notifications/appareils/"+lampe+"/essai", ""))
	if res.StatusCode != 200 || c.recu == nil {
		t.Fatalf("%d %v, envoyé=%v", res.StatusCode, corps, c.recu != nil)
	}
	if c.recu.Methode != http.MethodPost || c.recu.Corps != nil {
		t.Fatalf("message : %+v", c.recu)
	}
}

func TestRefusSansEnvoi(t *testing.T) { // E05-REQ-05, 06
	illisible := ordre(admin, "%")
	illisible.IsBase64Encoded = true
	for nom, cas := range map[string]struct {
		req    events.APIGatewayV2HTTPRequest
		statut int
		motif  string
	}{
		"hors groupe":        {ordre("[enfants]", allumer), 403, "role_insuffisant"},
		"sans groupe":        {ordre("", allumer), 403, "role_insuffisant"},
		"sans jeton":         {events.APIGatewayV2HTTPRequest{}, 403, "role_insuffisant"},
		"réglage sans corps": {requete(admin, "PUT", "/api/v1/mode", ""), 400, "requete_invalide"},
		"corps nul":          {ordre(admin, "null"), 400, "requete_invalide"},
		"deux objets":        {ordre(admin, allumer+allumer), 400, "requete_invalide"},
		"base64 illisible":   {illisible, 400, "requete_invalide"},
		"trop grand":         {ordre(admin, strings.Repeat(" ", 5000)), 413, "corps_trop_grand"},
		"autre chemin":       {requete(admin, "GET", "/metrics", ""), 400, "requete_invalide"},
		"chemin trop long":   {requete(admin, "GET", "/api/v1/"+strings.Repeat("a", 600), ""), 400, "requete_invalide"},
		"autre méthode":      {requete(admin, "DELETE", "/api/v1/statuts", ""), 400, "requete_invalide"},
	} {
		c := &canal{reponse: relayer(200, "{}")}
		res, corps, _ := traiter(t, c, cas.req)
		if res.StatusCode != cas.statut || corps["motif"] != cas.motif || c.recu != nil {
			t.Errorf("%s : %d %v, envoyé=%v", nom, res.StatusCode, corps, c.recu != nil)
		}
	}
}

func TestEchecs(t *testing.T) { // E05-REQ-02, 07, 09, 43
	ancien := func(id string) []byte {
		return []byte(`{"version":1,"commandeId":"` + id + `","resultat":"refus","motif":"requete_invalide","delaiHubMs":0.3}`)
	}
	for nom, cas := range map[string]struct {
		c      *canal
		statut int
		motif  string
	}{
		"hub absent":        {&canal{err: api.ErrHubAbsent}, 503, "hub_injoignable"},
		"non envoyée":       {&canal{err: api.ErrNonEnvoyee}, 503, "hub_injoignable"},
		"sans réponse":      {&canal{}, 504, "sans_reponse"},
		"réponse illisible": {&canal{brut: func(string) []byte { return []byte("x") }}, 504, "sans_reponse"},
		"autre commande":    {&canal{brut: func(string) []byte { return ancien("autre") }}, 504, "sans_reponse"},
		"statut absent":     {&canal{reponse: relayer(0, "{}")}, 504, "sans_reponse"},
		"hub ancien":        {&canal{brut: ancien}, 503, "hub_a_mettre_a_jour"},
	} {
		res, corps, _ := traiter(t, cas.c, ordre(admin, allumer))
		if res.StatusCode != cas.statut || corps["motif"] != cas.motif {
			t.Errorf("%s : %d %v", nom, res.StatusCode, corps)
		}
	}
}
