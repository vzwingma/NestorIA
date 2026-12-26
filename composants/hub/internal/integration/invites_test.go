package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// lesInvites : registre du hub en processus.
var lesInvites *invites.Registre

const routeInvites = "/api/v1/invites"

func creerInvite(t *testing.T, present bool) (id, code string) {
	t.Helper()
	r := appeler(t, "POST", routeInvites, map[string]any{"jours": 1, "present": present, "repere": " Week-end "}, jetonOK)
	if r.statut != http.StatusCreated {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	c := r.json(t)
	i := c["invite"].(map[string]any)
	if i["repere"] != "Week-end" || i["etat"] != "attendu" || i["codeFinLe"] != c["codeFinLe"] {
		t.Errorf("invité : %v", i)
	}
	id = i["id"].(string)
	t.Cleanup(func() {
		appeler(t, "PUT", routeInvites+"/"+id+"/etat", map[string]any{"etat": "retire"}, jetonOK)
	})
	return id, c["code"].(string)
}

func echanger(t *testing.T, code string) reponse {
	t.Helper()
	return appeler(t, "POST", routeInvites+"/echange", map[string]any{"code": code}, jetonOK)
}

func passDe(t *testing.T, code string) string {
	t.Helper()
	r := echanger(t, code)
	if r.statut != http.StatusOK {
		t.Fatalf("échange : %d %s", r.statut, r.corps)
	}
	return r.json(t)["pass"].(string)
}

// E07-REQ-01 à 04, 07 : le parcours entier, sur chaque route.
func TestCycleDUnInvite(t *testing.T) {
	id, premier := creerInvite(t, false)
	r := appeler(t, "POST", routeInvites+"/"+id+"/code", map[string]any{}, jetonOK)
	if r.statut != http.StatusOK {
		t.Fatalf("nouveau code : %d %s", r.statut, r.corps)
	}
	if r := echanger(t, premier); r.statut != http.StatusUnauthorized || r.json(t)["motif"] != "code_invalide" {
		t.Errorf("ancien code : %d %s", r.statut, r.corps)
	}
	pass := passDe(t, r.json(t)["code"].(string))
	if e := derniereEntree(t); e["action"] != "invite_relie" || e["auteur"].(map[string]any)["sujet"] != id || strings.Contains(string(mustJSON(e)), pass) {
		t.Errorf("journal : %v", e)
	}
	// Un pass n'est pas un jeton d'appareil.
	if r := appeler(t, "GET", "/api/v1/maison", nil, pass); r.statut != http.StatusUnauthorized {
		t.Errorf("pass accepté sur le Wi-Fi : %d", r.statut)
	}
	liste := appeler(t, "GET", routeInvites, nil, jetonOK).json(t)["invites"].([]any)
	if v := liste[0].(map[string]any); v["id"] != id || v["etat"] != "actif" || v["codeFinLe"] != nil {
		t.Errorf("liste : %v", v)
	}
	if r := appeler(t, "PUT", routeInvites+"/"+id+"/etat", map[string]any{"etat": "retire"}, jetonOK); r.json(t)["etat"] != "retire" {
		t.Errorf("retrait : %d %s", r.statut, r.corps)
	}
	if e := derniereEntree(t); e["action"] != "invite_retire" || e["valeur"] != id {
		t.Errorf("journal : %v", e)
	}
	if c := appeler(t, "GET", routeInvites+"/cle", nil, jetonOK).json(t); c["kid"] == "" || c["cle"] == "" {
		t.Errorf("clé : %v", c)
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func TestInviteRefuse(t *testing.T) {
	inconnu := uuid.NewString()
	for _, c := range []struct {
		methode, chemin string
		corps           any
		statut          int
	}{
		{"POST", "", map[string]any{"jours": 2, "present": true}, 400},
		{"POST", "", map[string]any{"jours": 1}, 400},
		{"POST", "", map[string]any{"jours": 1, "present": true, "repere": strings.Repeat("é", 31)}, 400},
		{"POST", "/" + inconnu + "/code", map[string]any{}, 404},
		{"PUT", "/" + inconnu + "/etat", map[string]any{"etat": "retire"}, 404},
		{"PUT", "/" + inconnu + "/etat", map[string]any{"etat": "actif"}, 400},
		{"POST", "/echange", map[string]any{"code": ""}, 400},
		{"POST", "/echange", map[string]any{"code": strings.Repeat("a", 5000)}, 413},
	} {
		if r := appeler(t, c.methode, routeInvites+c.chemin, c.corps, jetonOK); r.statut != c.statut {
			t.Errorf("%s %s %v : %d %s", c.methode, c.chemin, c.corps, r.statut, r.corps)
		}
	}
}

// parPass fait la requête comme AWS pour un invité : son pass, sans sujet.
func parPass(t *testing.T, methode, chemin, pass, corps string) reponse {
	t.Helper()
	statut, rep := interne.ServirDistante(context.Background(), api.Distante{Methode: methode, Chemin: chemin, Corps: []byte(corps),
		Role: jeton.RoleInvite, Pass: pass, CommandeID: uuid.Must(uuid.NewV7()).String(), Recu: time.Now()})
	return reponse{statut: statut, corps: rep}
}

// E07-REQ-05, 07, 10 : un pass donne les droits du rôle invité, rien de plus,
// et plus rien après le retrait.
func TestPassSurChaqueRoute(t *testing.T) {
	if interne == nil {
		t.Skip("mode interne seulement ; la pile de tests passe par Playwright")
	}
	id, code := creerInvite(t, false)
	pass := passDe(t, code)
	for _, r := range interne.Routes() {
		chemin := strings.ReplaceAll(r.Chemin, "{id}", lumiereSalon)
		rep := parPass(t, r.Methode, chemin, pass, "{}")
		admis := r.Distante != api.Fermee && modele.Invite.Suffit(r.Role)
		if (rep.statut != http.StatusForbidden) != admis || (admis && rep.statut == http.StatusUnauthorized && !strings.Contains(string(rep.corps), "code_invalide")) {
			t.Errorf("%s %s : %d %.200s", r.Methode, r.Chemin, rep.statut, rep.corps)
		}
	}
	allumer := "/api/v1/equipements/" + lumiereSalon + "/commandes"
	if r := parPass(t, "POST", allumer, pass, `{"capacite":"marche","valeur":true}`); r.statut != http.StatusOK {
		t.Fatalf("commande : %d %s", r.statut, r.corps)
	}
	e := derniereEntree(t)
	if a := e["auteur"].(map[string]any); a["sujet"] != id || a["role"] != "invite" || e["origine"].(map[string]any)["canal"] != "distante" {
		t.Errorf("journal : %v", e)
	}
	for nom, faux := range map[string]string{"sans pass": "", "code": code, "jeton d'appareil": jetonOK} {
		if r := parPass(t, "POST", allumer, faux, `{"capacite":"marche","valeur":true}`); r.statut != http.StatusUnauthorized || r.json(t)["motif"] != "pass_termine" {
			t.Errorf("%s : %d %s", nom, r.statut, r.corps)
		}
	}
	appeler(t, "PUT", routeInvites+"/"+id+"/etat", map[string]any{"etat": "retire"}, jetonOK)
	if r := parPass(t, "GET", "/api/v1/maison", pass, ""); r.statut != http.StatusUnauthorized || r.json(t)["motif"] != "pass_termine" {
		t.Errorf("après le retrait : %d %s", r.statut, r.corps)
	}
}
