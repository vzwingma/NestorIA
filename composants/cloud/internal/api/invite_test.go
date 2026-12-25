package api_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// hub simulé : il rend sa clé publique, et note ce qu'il reçoit d'autre.
type hub struct {
	kid       string
	cle       ed25519.PrivateKey
	lectures  int
	recues    []messages.Commande
	statutCle int
	err       error
}

func (h *hub) Commander(_ context.Context, id string, brut []byte) ([]byte, error) {
	var m messages.Commande
	if err := json.Unmarshal(brut, &m); err != nil {
		return nil, err
	}
	if h.err != nil {
		return nil, h.err
	}
	rep := messages.Reponse{Version: 2, CommandeID: id, Statut: 200, Corps: json.RawMessage(`{"ok":true}`)}
	if m.Chemin == "/api/v1/invites/cle" {
		h.lectures++
		rep.Statut = h.statutCle
		rep.Corps, _ = json.Marshal(map[string]any{"kid": h.kid, "emetteur": "hub-test",
			"cle": base64.StdEncoding.EncodeToString(h.cle.Public().(ed25519.PublicKey))})
	} else {
		h.recues = append(h.recues, m)
	}
	return json.Marshal(rep)
}

func nouveauHub(t *testing.T) *hub {
	t.Helper()
	_, cle, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &hub{kid: "k1", cle: cle, statutCle: 200}
}

func (h *hub) signer(t *testing.T, typ, emetteur string, fin time.Time) string {
	t.Helper()
	j := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"typ": typ, "role": "invite", "iss": emetteur, "sub": "invité-secret", "exp": fin.Unix()})
	j.Header["kid"] = h.kid
	s, err := j.SignedString(h.cle)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func requeteInvite(methode, chemin, pass, corps string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		Body: corps, RawPath: "/invite" + chemin, Headers: map[string]string{"authorization": "Bearer " + pass},
		RequestContext: events.APIGatewayV2HTTPRequestContext{HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: methode}},
	}
}

type essai struct {
	h       *api.Handler
	journal bytes.Buffer
}

func essayer(h *hub) *essai {
	e := &essai{}
	e.h = &api.Handler{Canal: h, Groupe: "administrateurs", Log: slog.New(slog.NewJSONHandler(&e.journal, nil))}
	return e
}

func (e *essai) traiter(t *testing.T, req events.APIGatewayV2HTTPRequest) (int, string) {
	t.Helper()
	res, err := e.h.Traiter(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	conforme(t, req, res)
	var c struct {
		Motif string `json:"motif"`
	}
	_ = json.Unmarshal([]byte(res.Body), &c)
	return res.StatusCode, c.Motif
}

func TestInviteRelaye(t *testing.T) { // E07-REQ-03, 05, AD-3
	h := nouveauHub(t)
	e := essayer(h)
	pass := h.signer(t, "invite", "hub-test", time.Now().Add(time.Hour))
	code := h.signer(t, "invitation", "hub-test", time.Now().Add(time.Minute))
	if s, _ := e.traiter(t, requeteInvite(http.MethodPost, "/api/v1/invites/echange", "", `{"code":"`+code+`"}`)); s != 200 {
		t.Fatalf("échange : %d", s)
	}
	if s, _ := e.traiter(t, requeteInvite(http.MethodPost, commande, pass, allumer)); s != 200 {
		t.Fatalf("commande : %d", s)
	}
	if len(h.recues) != 2 || h.lectures != 1 {
		t.Fatalf("%d requêtes et %d lectures de la clé", len(h.recues), h.lectures)
	}
	echange, ordre := h.recues[0], h.recues[1]
	if echange.Pass != "" || echange.Auteur != (messages.Auteur{Role: "invite"}) || echange.Chemin != "/api/v1/invites/echange" {
		t.Errorf("échange : %+v", echange)
	}
	if ordre.Pass != pass || ordre.Auteur != (messages.Auteur{Role: "invite"}) || ordre.Chemin != commande || string(ordre.Corps) != allumer {
		t.Errorf("commande : %+v", ordre)
	}
	for _, prive := range []string{pass, code, "invité-secret", "echange"} {
		if strings.Contains(e.journal.String(), prive) {
			t.Errorf("au journal : %.20s", prive)
		}
	}
}

func TestInviteRefuseSansEnvoi(t *testing.T) { // E07-REQ-04, 09
	h, autre := nouveauHub(t), nouveauHub(t)
	plusTard, avant := time.Now().Add(time.Hour), time.Now().Add(-time.Second)
	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"typ": "invite", "iss": "hub-test", "sub": "x", "exp": plusTard.Unix()})
	hs.Header["kid"] = h.kid
	confusion, err := hs.SignedString([]byte(h.cle.Public().(ed25519.PublicKey)))
	if err != nil {
		t.Fatal(err)
	}
	for nom, pass := range map[string]string{
		"absent": "", "illisible": "a.b.c", "autre clé": autre.signer(t, "invite", "hub-test", plusTard),
		"terminé": h.signer(t, "invite", "hub-test", avant), "code": h.signer(t, "invitation", "hub-test", plusTard),
		"jeton d'appareil": h.signer(t, "appareil", "hub-test", plusTard), "autre hub": h.signer(t, "invite", "autre", plusTard),
		"HS256": confusion,
	} {
		e := essayer(h)
		if s, m := e.traiter(t, requeteInvite(http.MethodGet, "/api/v1/maison", pass, "")); s != 401 || m != "pass_termine" {
			t.Errorf("%s : %d %s", nom, s, m)
		}
	}
	for nom, corps := range map[string]string{
		"sans code": `{}`, "nombre": `{"code":1}`, "pass": `{"code":"` + h.signer(t, "invite", "hub-test", plusTard) + `"}`,
		"périmé": `{"code":"` + h.signer(t, "invitation", "hub-test", avant) + `"}`,
	} {
		e := essayer(h)
		if s, m := e.traiter(t, requeteInvite(http.MethodPost, "/api/v1/invites/echange", "", corps)); s != 401 || m != "code_invalide" {
			t.Errorf("%s : %d %s", nom, s, m)
		}
	}
	// Un compte ne passe pas par l'entrée des invités, ni l'inverse.
	if s, m := essayer(h).traiter(t, requete(admin, http.MethodGet, "/invite/api/v1/maison", "")); s != 401 || m != "pass_termine" {
		t.Errorf("compte : %d %s", s, m)
	}
	req := requeteInvite(http.MethodGet, "/api/v1/maison", h.signer(t, "invite", "hub-test", plusTard), "")
	req.RawPath = "/api/v1/maison"
	if s, m := essayer(h).traiter(t, req); s != 403 || m != "role_insuffisant" {
		t.Errorf("invité par l'entrée des comptes : %d %s", s, m)
	}
	if len(h.recues) != 0 {
		t.Errorf("envoyé à la maison : %+v", h.recues)
	}
}

func TestCleDuHub(t *testing.T) { // E07 AD-3 : clé gardée, redemandée une fois par minute au plus
	h := nouveauHub(t)
	e := essayer(h)
	lire := func(pass string) (int, string) {
		return e.traiter(t, requeteInvite(http.MethodGet, "/api/v1/maison", pass, ""))
	}
	pass := h.signer(t, "invite", "hub-test", time.Now().Add(time.Hour))
	h.err = api.ErrHubAbsent
	if s, m := lire(pass); s != 503 || m != "hub_injoignable" {
		t.Errorf("hub absent : %d %s", s, m)
	}
	h.err, h.statutCle = nil, 403
	if s, m := lire(pass); s != 503 || m != "hub_a_mettre_a_jour" {
		t.Errorf("hub ancien : %d %s", s, m)
	}
	h.statutCle, h.lectures = 200, 0
	inconnu := nouveauHub(t)
	inconnu.kid = "autre"
	faux := inconnu.signer(t, "invite", "hub-test", time.Now().Add(time.Hour))
	for range 5 {
		if s, _ := lire(pass); s != 200 {
			t.Fatalf("pass : %d", s)
		}
		if s, _ := lire(faux); s != 401 {
			t.Fatalf("faux pass : %d", s)
		}
	}
	if h.lectures != 1 {
		t.Errorf("clé demandée %d fois", h.lectures)
	}
}
