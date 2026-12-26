package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E06 AD-63 : la table du hub et le contrat donnent le même rôle minimal, et
// une route sans rôle est une erreur.
func TestRoleMinimalDuContrat(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range (&api.Serveur{}).Routes() {
		op := doc.Paths.Value(r.Chemin).GetOperation(r.Methode)
		if r.Role == "" || op.Extensions["x-role-minimal"] != string(r.Role) {
			t.Errorf("%s %s : %v dans openapi.yaml, « %s » dans le code", r.Methode, r.Chemin, op.Extensions["x-role-minimal"], r.Role)
		}
		// Les routes d'un téléphone refusent aussi le HTTP (E05 AD-51), et celle
		// d'un compte, le Wi-Fi (AD-55).
		https := r.Chemin == "/api/v1/appareils/echange" || r.Chemin == "/api/v1/appareils/moi/jeton" ||
			r.Chemin == "/api/v1/comptes/association"
		if refus := op.Responses.Value("403") != nil; refus != (r.Role != modele.Invite || https) {
			t.Errorf("%s %s : réponse 403 documentée : %v", r.Methode, r.Chemin, refus)
		}
	}
}

// E06 AD-62 : le plus bas du jeton et du profil ; sans profil, invité.
func TestRoleApplique(t *testing.T) {
	s, _ := monter(t)
	for _, c := range []struct{ sujet, role, attendu string }{
		{"sujet-cognito", jeton.RoleAdmin, jeton.RoleAdmin},
		{"sujet-cognito", jeton.RoleUtilisateur, jeton.RoleUtilisateur},
		{"sujet-cognito", jeton.RoleInvite, jeton.RoleInvite},
		{"sujet-utilisateur", jeton.RoleAdmin, jeton.RoleUtilisateur},
		{"sujet-invite", jeton.RoleAdmin, jeton.RoleInvite},
		{"inconnu", jeton.RoleAdmin, jeton.RoleInvite},
		{"sujet-cognito", "enfant", jeton.RoleInvite},
	} {
		if r := s.RoleApplique(c.sujet, c.role); r != c.attendu {
			t.Errorf("%s avec un jeton %s : %s, %s attendu", c.sujet, c.role, r, c.attendu)
		}
	}
}

// E06-REQ-87 à 94 : chaque route refuse les rôles plus bas, sur le Wi-Fi comme
// à distance ; une écriture refusée va au journal, une lecture non.
func TestChaqueRouteRefuseLesRolesPlusBas(t *testing.T) {
	s, _ := monter(t)
	s.TechniqueADistance = true
	cle, err := jeton.Generer(filepath.Join(t.TempDir(), "cle.pem"))
	if err != nil {
		t.Fatal(err)
	}
	s.Jetons = &jeton.Emetteur{HubID: "essai", Cle: cle}
	h := httptest.NewServer(s.Handler())
	defer h.Close()
	refusees := 0
	for sujet, role := range map[string]modele.Role{"sujet-utilisateur": modele.Utilisateur, "sujet-invite": modele.Invite, "inconnu": modele.Invite} {
		j, err := s.Jetons.Emettre(jeton.Demande{Sujet: sujet, Role: jeton.RoleAdmin, Appareil: "essai"})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range s.Routes() {
			if role.Suffit(r.Role) {
				continue
			}
			refusees++
			chemin := strings.ReplaceAll(r.Chemin, "{id}", lampe)
			lignes := 0
			if r.Methode != http.MethodGet {
				lignes = 1
			}
			verifier := func(canal string, statut, avant int) {
				t.Helper()
				// Un compte sans profil n'a même pas le rôle invité à distance (E05 AD-55).
				motif := "role_insuffisant"
				if canal == "distante" && sujet == "inconnu" {
					motif = "compte_sans_profil"
				}
				if statut != http.StatusForbidden || len(s.Journal.Dernieres(100)) != avant+lignes {
					t.Errorf("%s %s, %s, %s : %d, %d lignes de journal", r.Methode, chemin, sujet, canal, statut, len(s.Journal.Dernieres(100))-avant)
				}
				if lignes == 1 {
					if l := s.Journal.Dernieres(1)[0]; l.Auteur.Role != string(role) || l.Motif != motif || l.Origine.Canal != canal {
						t.Errorf("journal : %+v", l)
					}
				}
			}
			avant := len(s.Journal.Dernieres(100))
			req, _ := http.NewRequest(r.Methode, h.URL+chemin, nil)
			req.Header.Set("Authorization", "Bearer "+j)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			verifier("locale", res.StatusCode, avant)
			if r.Distante == api.Fermee {
				continue
			}
			avant = len(s.Journal.Dernieres(100))
			d := distante(r.Methode, chemin, "")
			d.Sujet = sujet
			statut, _ := s.ServirDistante(context.Background(), d)
			verifier("distante", statut, avant)
		}
	}
	if refusees == 0 {
		t.Fatal("aucune route réservée")
	}
}
