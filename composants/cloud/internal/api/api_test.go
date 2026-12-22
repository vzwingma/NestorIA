package api_test

import (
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
	"github.com/getkin/kin-openapi/routers/legacy"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

const lampe = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"

type canal struct {
	recu    *messages.Commande
	reponse func(messages.Commande) messages.Reponse
	brut    []byte
	err     error
}

func (c *canal) Commander(ctx context.Context, id string, brut []byte) ([]byte, error) {
	var m messages.Commande
	if err := json.Unmarshal(brut, &m); err != nil {
		return nil, err
	}
	c.recu = &m
	if c.err != nil || c.brut != nil {
		return c.brut, c.err
	}
	if c.reponse == nil {
		<-ctx.Done()
		return nil, api.ErrSansReponse
	}
	return json.Marshal(c.reponse(m))
}

func succes(m messages.Commande) messages.Reponse {
	return messages.Reponse{Version: 1, CommandeID: m.CommandeID, Resultat: "succes", DelaiHubMs: 18.2,
		Equipement: &messages.Equipement{ID: m.EquipementID, Disponibilite: "disponible", Etat: map[string]any{"marche": true}}}
}

func requete(groupes, corps string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		Body: corps, PathParameters: map[string]string{"id": lampe},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": "sujet-cognito", "cognito:groups": groupes}}}},
	}
}

const allumer = `{"capacite":"marche","valeur":true}`

func traiter(t *testing.T, c *canal, req events.APIGatewayV2HTTPRequest) (int, map[string]any) {
	t.Helper()
	h := &api.Handler{Canal: c, Groupe: "administrateurs", Log: slog.New(slog.DiscardHandler), Attente: 20 * time.Millisecond}
	res, err := h.Traiter(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	conforme(t, req, res)
	var corps map[string]any
	if err := json.Unmarshal([]byte(res.Body), &corps); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, corps
}

// conforme vérifie la réponse contre contrat-distant.yaml.
func conforme(t *testing.T, req events.APIGatewayV2HTTPRequest, res events.APIGatewayV2HTTPResponse) {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile("../../contrat-distant.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc.Servers = nil
	routeur, err := legacy.NewRouter(doc, openapi3.DisableExamplesValidation())
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/equipements/"+req.PathParameters["id"]+"/commandes", nil)
	route, params, err := routeur.FindRoute(r)
	if err != nil {
		t.Fatal(err)
	}
	entetes := http.Header{}
	for k, v := range res.Headers {
		entetes.Set(k, v)
	}
	openapi3filter.RegisterBodyDecoder("application/problem+json", openapi3filter.JSONBodyDecoder)
	err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route},
		Status:                 res.StatusCode, Header: entetes,
		Body:    io.NopCloser(strings.NewReader(res.Body)),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	})
	if err != nil {
		t.Errorf("réponse %d hors contrat : %v\n%s", res.StatusCode, err, res.Body)
	}
}

func TestCommandeConfirmee(t *testing.T) { // E05-REQ-01, 02, 10, 13
	c := &canal{reponse: succes}
	statut, corps := traiter(t, c, requete("[enfants administrateurs]", allumer))
	if statut != 200 || corps["commandeId"] != c.recu.CommandeID || corps["delaiHubMs"] != 18.2 {
		t.Fatalf("%d %v", statut, corps)
	}
	m := c.recu
	if m.Auteur.Sujet != "sujet-cognito" || m.Auteur.Role != "admin" || m.Nature != "humain" ||
		m.ExpireLe.Sub(m.EmiseLe) != 4*time.Second || m.EquipementID != lampe {
		t.Errorf("message : %+v", m)
	}
}

func TestCorpsEnBase64(t *testing.T) {
	req := requete("[administrateurs]", base64.StdEncoding.EncodeToString([]byte(allumer)))
	req.IsBase64Encoded = true
	if statut, corps := traiter(t, &canal{reponse: succes}, req); statut != 200 {
		t.Fatalf("%d %v", statut, corps)
	}
}

func TestRefusSansEnvoi(t *testing.T) { // E05-REQ-05, 06
	for nom, cas := range map[string]struct {
		req    events.APIGatewayV2HTTPRequest
		statut int
		motif  string
	}{
		"hors groupe":   {requete("[enfants]", allumer), 403, "role_insuffisant"},
		"sans groupe":   {requete("", allumer), 403, "role_insuffisant"},
		"corps vide":    {requete("[administrateurs]", ""), 400, "requete_invalide"},
		"champ en trop": {requete("[administrateurs]", `{"capacite":"marche","valeur":true,"x":1}`), 400, "requete_invalide"},
		"deux objets":   {requete("[administrateurs]", allumer+allumer), 400, "requete_invalide"},
		"trop grand":    {requete("[administrateurs]", strings.Repeat(" ", 5000)), 413, "corps_trop_grand"},
	} {
		c := &canal{reponse: succes}
		statut, corps := traiter(t, c, cas.req)
		if statut != cas.statut || corps["motif"] != cas.motif || c.recu != nil {
			t.Errorf("%s : %d %v, envoyé=%v", nom, statut, corps, c.recu != nil)
		}
	}
}

func TestEchecs(t *testing.T) { // E05-REQ-02, 07, 09
	refusDuHub := func(motif string) func(messages.Commande) messages.Reponse {
		return func(m messages.Commande) messages.Reponse {
			return messages.Reponse{Version: 1, CommandeID: m.CommandeID, Resultat: "refus", Motif: motif, Detail: "d"}
		}
	}
	for nom, cas := range map[string]struct {
		c      *canal
		statut int
		motif  string
	}{
		"hub absent":        {&canal{err: api.ErrHubAbsent}, 503, "hub_injoignable"},
		"non envoyée":       {&canal{err: api.ErrNonEnvoyee}, 503, "hub_injoignable"},
		"sans réponse":      {&canal{}, 504, "sans_reponse"},
		"réponse illisible": {&canal{brut: []byte("x")}, 504, "sans_reponse"},
		"hors périmètre":    {&canal{reponse: refusDuHub("hors_perimetre_distant")}, 403, "hors_perimetre_distant"},
		"sans accusé":       {&canal{reponse: refusDuHub("sans_accuse")}, 504, "sans_accuse"},
		"motif inconnu":     {&canal{reponse: refusDuHub("nouveau")}, 500, "erreur_interne"},
	} {
		statut, corps := traiter(t, cas.c, requete("[administrateurs]", allumer))
		if statut != cas.statut || (cas.motif != "erreur_interne" && corps["motif"] != cas.motif) {
			t.Errorf("%s : %d %v", nom, statut, corps)
		}
	}
}
