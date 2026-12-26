package api_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
)

type annuaire struct {
	admis []string
	err   error
}

func (a *annuaire) Admettre(_ context.Context, utilisateur string) error {
	a.admis = append(a.admis, utilisateur)
	return a.err
}

// E05 AD-55 : sans groupe, un compte ne peut que présenter un ticket ; il n'est
// admis que si le hub l'a associé.
func TestAssociation(t *testing.T) {
	const chemin, ticket = "/api/v1/comptes/association", `{"ticket":"t"}`
	for _, c := range []struct {
		nom, methode, chemin string
		hub                  int
		panne                error
		statut, admis        int
	}{
		{"associé", http.MethodPost, chemin, 201, nil, 201, 1},
		{"ticket refusé", http.MethodPost, chemin, 401, nil, 401, 0},
		{"annuaire en panne", http.MethodPost, chemin, 201, errors.New("panne"), 500, 1},
		{"autre route", http.MethodPost, "/api/v1/appareils", 201, nil, 403, 0},
		{"autre méthode", http.MethodGet, chemin, 200, nil, 403, 0},
	} {
		a := &annuaire{err: c.panne}
		corps := "{}"
		if c.hub >= http.StatusBadRequest {
			corps = `{"title":"Unauthorized","status":401,"motif":"code_invalide"}`
		}
		canal := &canal{reponse: relayer(c.hub, corps)}
		h := &api.Handler{Canal: canal, Groupe: "administrateurs", Annuaire: a, Log: slog.New(slog.DiscardHandler)}
		req := requete("", c.methode, c.chemin, ticket)
		req.RequestContext.Authorizer.JWT.Claims["username"] = "google_1"
		res, err := h.Traiter(context.Background(), req)
		if err != nil || res.StatusCode != c.statut || len(a.admis) != c.admis {
			t.Errorf("%s : %d %s, admis %v", c.nom, res.StatusCode, res.Body, a.admis)
		}
		conforme(t, req, res)
		if c.admis == 1 && (a.admis[0] != "google_1" || canal.recu.Auteur.Sujet != "sujet-cognito") {
			t.Errorf("%s : %v, auteur %+v", c.nom, a.admis, canal.recu.Auteur)
		}
		if c.statut == 403 && (canal.recu != nil || !strings.Contains(res.Body, "role_insuffisant")) {
			t.Errorf("%s : parti au hub", c.nom)
		}
	}
}
