package muse_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/muse"
)

const (
	lampe             = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"
	salon             = "01a28e1d-9f6a-7b74-b2cd-02d7616c5604"
	tous              = "nestor-ia/lire nestor-ia/lumieres nestor-ia/volets"
	maisonCommandable = `{"equipements":[
		{"id":"` + lampe + `","nom":"Lampe","type":"lumiere"},
		{"id":"id-volet","nom":"Volet","type":"volet"},
		{"id":"id-prise","nom":"Prise","type":"prise"}],
		"groupes":[{"id":"` + salon + `","nom":"Salon","famille":"lumieres"},
		{"id":"id-prises","nom":"Prises","famille":"prises"}]}`
)

// commandable sert la porte avec les scopes donnés.
func commandable(t *testing.T, c *canal, scopes string, active bool) (*mcp.ClientSession, func() string) {
	t.Helper()
	traces := &strings.Builder{}
	p := &muse.Porte{
		Hub:     &api.Handler{Canal: c, Log: slog.New(slog.DiscardHandler), Attente: time.Second},
		Comptes: annuaireEssai{}, Log: slog.New(slog.NewJSONHandler(traces, nil)),
		Droit: "nestor-ia/lire", Commandes: active,
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		corps, _ := io.ReadAll(r.Body)
		req := requete("[administrateurs]", r.Method, r.URL.Path, string(corps))
		req.RequestContext.Authorizer.JWT.Claims["scope"] = scopes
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
	return connecter(t, s.URL), traces.String
}

func appeler(t *testing.T, s *mcp.ClientSession, outil string, arguments any) (string, bool) {
	t.Helper()
	r, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: outil, Arguments: arguments})
	if err != nil {
		return err.Error(), true
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func TestOutilsSelonLesDroits(t *testing.T) { // E09 AD-25, AD-27, AD-31
	for _, cas := range []struct {
		scopes string
		active bool
		outils []string
		ids    []string
	}{
		{tous, false, []string{"lire_maison"}, nil},
		{"nestor-ia/lire", true, []string{"lire_maison"}, nil},
		{"nestor-ia/lire nestor-ia/lumieres", true, []string{"commander_lumieres", "lire_maison"}, []string{lampe, salon}},
		{tous, true, []string{"commander_lumieres", "confirmer_volets", "demander_volets", "lire_maison"}, []string{lampe, salon, "id-volet"}},
	} {
		s, _ := commandable(t, &canal{statut: 200, corps: maisonCommandable}, cas.scopes, cas.active)
		r, err := s.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var noms []string
		for _, o := range r.Tools {
			noms = append(noms, o.Name)
		}
		slices.Sort(noms)
		if !slices.Equal(noms, cas.outils) {
			t.Errorf("%q %v : %v", cas.scopes, cas.active, noms)
		}
		recu, _ := lire(t, s, nil)
		for _, id := range []string{lampe, salon, "id-volet", "id-prise", "id-prises"} {
			if strings.Contains(recu, id) != slices.Contains(cas.ids, id) {
				t.Errorf("%q : identifiant %s, %s", cas.scopes, id, recu)
			}
		}
	}
}

func TestCommanderDesLumieres(t *testing.T) { // E09-REQ-24
	c := &canal{statut: 200, corps: `{"equipement":{},"delaiMs":3}`}
	s, traces := commandable(t, c, tous, true)
	if recu, erreur := appeler(t, s, "commander_lumieres", map[string]any{"equipementId": lampe, "allumee": false}); erreur || !strings.Contains(recu, `"fait"`) {
		t.Fatal(recu)
	}
	m := c.recus[0]
	if m.Methode != http.MethodPost || m.Chemin != "/api/v1/equipements/"+lampe+"/commandes" ||
		string(m.Corps) != `{"capacite":"marche","valeur":false}` || !slices.Equal(m.Droits, []string{"lumieres", "volets"}) {
		t.Errorf("%+v %s", m, m.Corps)
	}
	c.statut, c.corps = 207, `{"resultats":[{"equipementId":"a","resultat":"succes"},{"equipementId":"b","resultat":"echec","motif":"injoignable"}]}`
	recu, erreur := appeler(t, s, "commander_lumieres", map[string]any{"groupeId": salon, "intensite": 30})
	if erreur || !strings.Contains(recu, "en_partie") || !strings.Contains(recu, "injoignable") || strings.Contains(recu, `"a"`) {
		t.Error(recu)
	}
	if m := c.recus[1]; m.Chemin != "/api/v1/groupes/"+salon+"/commandes" || string(m.Corps) != `{"capacite":"niveau","valeur":30}` {
		t.Errorf("%+v %s", m, m.Corps)
	}
	// Ni chemin injecté, ni ordre ambigu : rien ne part.
	for _, a := range []map[string]any{
		{"equipementId": "../mode", "allumee": true},
		{"equipementId": lampe, "groupeId": salon, "allumee": true},
		{"equipementId": lampe},
		{"equipementId": lampe, "allumee": true, "intensite": 3},
	} {
		if recu, erreur := appeler(t, s, "commander_lumieres", a); !erreur {
			t.Errorf("%v admis : %s", a, recu)
		}
	}
	if len(c.recus) != 2 || strings.Contains(traces(), lampe) {
		t.Errorf("%d requêtes ; %s", len(c.recus), traces())
	}
}

func TestVoletsAvecCode(t *testing.T) { // E09-REQ-25
	c := &canal{statut: 202, corps: `{"id":"x","expireLe":"2027-01-02T12:00:00Z","volets":[{"equipementId":"id-volet","nom":"Volet","position":20,"demandee":0}]}`}
	s, traces := commandable(t, c, tous, true)
	recu, erreur := appeler(t, s, "demander_volets", map[string]any{"groupeId": salon, "position": 0})
	if erreur || !strings.Contains(recu, "Rien n'a bougé") || !strings.Contains(recu, `"position":20`) || strings.Contains(recu, "id-volet") {
		t.Fatal(recu)
	}
	if m := c.recus[0]; m.Chemin != "/api/v1/assistant/volets" || string(m.Corps) != `{"cibleId":"`+salon+`","position":0}` {
		t.Errorf("%+v %s", m, m.Corps)
	}
	c.corps = `{"id":"x","resultats":[{"equipementId":"id-volet","resultat":"succes"}]}`
	if recu, erreur := appeler(t, s, "confirmer_volets", map[string]any{"code": "4821"}); erreur || !strings.Contains(recu, "en_cours") {
		t.Fatal(recu)
	}
	if m := c.recus[1]; m.Chemin != "/api/v1/assistant/volets/confirmation" || string(m.Corps) != `{"code":"4821"}` {
		t.Errorf("%+v %s", m, m.Corps)
	}
	if strings.Contains(traces(), "4821") {
		t.Errorf("code tracé : %s", traces())
	}
}

func TestRefusEtPannesDeCommande(t *testing.T) {
	for nom, cas := range map[string]struct {
		c       canal
		message string
	}{
		"code faux":   {canal{statut: 422, corps: `{"motif":"code_faux","detail":"Code faux."}`}, "Code faux."},
		"sans profil": {canal{statut: 403, corps: `{"motif":"compte_sans_profil","detail":"x"}`}, "n'est associé à personne"},
		"hub absent":  {canal{err: api.ErrHubAbsent}, "effet de la demande est inconnu"},
		"illisible":   {canal{statut: 500, corps: `{}`}, "effet de la demande est inconnu"},
		"statut":      {canal{statut: 201, corps: `{}`}, "effet de la demande est inconnu"},
	} {
		s, traces := commandable(t, &cas.c, tous, true)
		if recu, erreur := appeler(t, s, "confirmer_volets", map[string]any{"code": "1111"}); !erreur || !strings.Contains(recu, cas.message) {
			t.Errorf("%s : %s", nom, recu)
		}
		if !strings.Contains(traces(), `"resultat":"echec"`) {
			t.Errorf("%s : %s", nom, traces())
		}
	}
}
