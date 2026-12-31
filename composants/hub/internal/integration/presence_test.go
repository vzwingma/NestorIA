package integration

// Story 7 d'E05 : la présence par les téléphones appairés, et l'adresse Google
// affichée à la place de l'alias.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// reconnaitreLesAdultes appaire un téléphone par adulte, que la fausse Freebox
// connaît à l'adresse d'où partent les tests : sans eux, jamais « absents ».
// Il est refait à chaque lancement, hub démarré à part compris.
func reconnaitreLesAdultes() error {
	u, err := url.Parse(urlHTTPS)
	if err != nil {
		return err
	}
	c, err := net.Dial("udp", u.Host)
	if err != nil {
		return err
	}
	ip := c.LocalAddr().(*net.UDPAddr).IP.String()
	_ = c.Close()

	envoyer := func(client *http.Client, methode, adresse, j string, corps any, statut int, reponse any) error {
		ctx, annuler := context.WithTimeout(context.Background(), 5*time.Second)
		defer annuler()
		data, err := json.Marshal(corps)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, methode, adresse, bytes.NewReader(data))
		if err != nil {
			return err
		}
		if corps == nil {
			req.Body, req.ContentLength = http.NoBody, 0
		}
		if j != "" {
			req.Header.Set("Authorization", "Bearer "+j)
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != statut {
			return fmt.Errorf("%s %s : %d", methode, req.URL.Path, res.StatusCode)
		}
		if reponse == nil {
			return nil
		}
		return json.NewDecoder(res.Body).Decode(reponse)
	}
	if err := envoyer(http.DefaultClient, "POST", urlFreebox+"/controle", "", map[string]any{"adresses": map[string]string{ip: telephone}}, 200, nil); err != nil {
		return err
	}
	var profils struct{ Profils []struct{ ID, Alias string } }
	if err := envoyer(http.DefaultClient, "GET", baseURL+"/api/v1/profils", jetonOK, nil, 200, &profils); err != nil {
		return err
	}
	for _, p := range profils.Profils {
		if p.Alias == "tablette" {
			continue
		}
		var cree, echange struct{ Code string }
		if err := envoyer(http.DefaultClient, "POST", baseURL+"/api/v1/appareils", jetonOK, map[string]any{"profilId": p.ID}, 201, &cree); err != nil {
			return err
		}
		if err := envoyer(clientHTTPS, "POST", urlHTTPS+"/api/v1/appareils/echange", "", map[string]any{"code": cree.Code}, 200, &echange); err != nil {
			return err
		}
	}
	return nil
}

// E05-REQ-80, 81 : les téléphones appairés comptent, sans liste ; aucune
// adresse ne sort.
func TestPresenceParLesTelephones(t *testing.T) {
	m := attendre(t, "/api/v1/statuts", func(m map[string]any) bool {
		tel := m["statuts"].([]any)[0].(map[string]any)["telephones"].(map[string]any)
		return tel["declares"].(float64) >= 1 && tel["connectes"].(float64) >= 1
	})
	if !presenceVaut("presents")(m) {
		t.Errorf("présence : %v", m)
	}
	for _, chemin := range []string{"/api/v1/statuts", "/api/v1/appareils", "/api/v1/journal?limite=500"} {
		if r := appeler(t, "GET", chemin, nil, jetonOK); strings.Contains(strings.ToLower(string(r.corps)), telephone) {
			t.Errorf("%s contient une adresse : %s", chemin, r.corps)
		}
	}
}

// E05-REQ-83 : chaque personne déclare son adresse Google, en local ou à
// distance ; seul l'administrateur la lit.
func TestCourriel(t *testing.T) {
	const chemin, admin, soi = "/api/v1/profil/courriel", "admin@exemple.test", "utilisateur@exemple.test"
	demande := func(sujet, role string) string {
		j, err := emetteur.Emettre(jeton.Demande{Sujet: sujet, Role: role, Appareil: "tests-integration"})
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	utilisateur := demande("utilisateur-test", jeton.RoleAdmin)
	exiger(t, appeler(t, "PUT", chemin, map[string]any{"courriel": admin}, jetonOK), 204, "")
	exiger(t, appeler(t, "PUT", chemin, map[string]any{"courriel": admin}, jetonOK), 204, "")
	exiger(t, appeler(t, "PUT", chemin, map[string]any{"courriel": soi}, utilisateur), 204, "")
	exiger(t, appeler(t, "PUT", chemin, map[string]any{"courriel": soi}, demande("invite-e2e", jeton.RoleAdmin)), 403, "role_insuffisant")
	for _, mauvais := range []string{"", "pas-une-adresse", "Nom <a@exemple.test>", strings.Repeat("a", 250) + "@b.fr"} {
		exiger(t, appeler(t, "PUT", chemin, map[string]any{"courriel": mauvais}, utilisateur), 400, "requete_invalide")
	}

	lus := func(corps []byte) {
		t.Helper()
		if s := string(corps); !strings.Contains(s, admin) || !strings.Contains(s, soi) {
			t.Errorf("courriels attendus : %s", s)
		}
	}
	for _, liste := range []string{"/api/v1/profils", "/api/v1/appareils"} {
		lus(appeler(t, "GET", liste, nil, jetonOK).corps)
		exiger(t, appeler(t, "GET", liste, nil, utilisateur), 403, "role_insuffisant")
	}
	// Ni dans la réponse à une création de code, ni au journal.
	cree := appeler(t, "POST", "/api/v1/appareils", map[string]any{}, utilisateur)
	if strings.Contains(string(cree.corps), soi) {
		t.Errorf("courriel rendu à un utilisateur : %s", cree.corps)
	}
	if s := string(appeler(t, "GET", "/api/v1/journal?limite=500", nil, jetonOK).corps); strings.Contains(s, "@exemple.test") {
		t.Errorf("courriel au journal : %s", s)
	}

	if interne == nil {
		return // hub démarré à part : pas de canal AWS à piloter
	}
	const distant = "distant@exemple.test"
	exiger(t, compte(t, "utilisateur-test", "PUT", chemin, map[string]any{"courriel": distant}), 204, "")
	if r := compte(t, "admin-test", "GET", "/api/v1/profils", nil); !strings.Contains(string(r.corps), distant) {
		t.Errorf("courriel à distance : %d %s", r.statut, r.corps)
	}
}
