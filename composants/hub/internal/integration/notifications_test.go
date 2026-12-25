package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications/faux"
)

// urlFirebase : faux Firebase du mode externe, ou démarré par le harnais.
var urlFirebase string

// demarrerNotifications branche le hub du processus de test sur un faux
// Firebase.
func demarrerNotifications(profils modele.Profils, registre *alertes.Registre, dir string, log *slog.Logger) (*notifications.Service, func(), error) {
	srv := httptest.NewServer(&faux.Faux{})
	urlFirebase = srv.URL
	cle, err := faux.Cle(srv.URL + "/jeton")
	if err != nil {
		return nil, srv.Close, err
	}
	compte, err := notifications.LireCompte(cle)
	if err != nil {
		return nil, srv.Close, err
	}
	s := notifications.Nouveau(notifications.Options{
		Compte: compte, URL: srv.URL, Chemin: filepath.Join(dir, notifications.Fichier),
		Alertes: registre, Log: log, Periode: 100 * time.Millisecond,
		Admis: func(sujet string) bool { return profils.De(sujet).Role.Suffit(modele.Utilisateur) },
	})
	ctx, annuler := context.WithCancel(context.Background())
	fini := make(chan struct{})
	go func() { defer close(fini); s.Surveiller(ctx) }()
	return s, func() { annuler(); <-fini; srv.Close() }, nil
}

func recusFirebase(t *testing.T) []faux.Message {
	t.Helper()
	url := urlFirebase
	if url == "" {
		url = os.Getenv("NESTOR_IA_SIM_FIREBASE_URL")
	}
	res, err := http.Get(url + "/recus")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	var r struct{ Messages []faux.Message }
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return r.Messages
}

// E06-REQ-68, 74 : un administrateur inscrit son téléphone, l'essaie, le
// coupe ; l'adresse n'est ni relue ni journalisée.
func TestNotifications(t *testing.T) {
	const (
		liste   = "/api/v1/notifications"
		tel     = "/api/v1/notifications/appareils/01a2bb10-0000-7000-8000-00000000a001"
		adresse = "adresse-integration"
	)
	invite, err := emetteur.Emettre(jeton.Demande{Sujet: "invite-test", Role: jeton.RoleAdmin, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ methode, chemin string }{{"GET", liste}, {"PUT", tel}, {"POST", tel + "/essai"}} {
		if r := appeler(t, c.methode, c.chemin, nil, invite); r.statut != http.StatusForbidden {
			t.Errorf("%s %s par un invité : %d, 403 attendu", c.methode, c.chemin, r.statut)
		}
	}
	for _, corps := range []any{map[string]any{"adresse": adresse}, map[string]any{"adresse": "", "actives": true}} {
		if r := appeler(t, "PUT", tel, corps, jetonOK); r.statut != http.StatusBadRequest {
			t.Errorf("corps %v : %d, 400 attendu", corps, r.statut)
		}
	}
	if r := appeler(t, "POST", "/api/v1/notifications/appareils/01a2bb10-0000-7000-8000-00000000ffff/essai", nil, jetonOK); r.statut != http.StatusNotFound {
		t.Errorf("essai d'un téléphone non inscrit : %d", r.statut)
	}

	r := appeler(t, "PUT", tel, map[string]any{"adresse": adresse, "actives": true}, jetonOK)
	if r.statut != http.StatusOK || r.json(t)["actives"] != true {
		t.Fatalf("inscription : %d %s", r.statut, r.corps)
	}
	entree := derniereEntree(t)
	if entree["action"] != "notifications" || entree["resultat"] != "succes" {
		t.Errorf("journal : %v", entree)
	}
	lu := appeler(t, "GET", liste, nil, jetonOK)
	if lu.statut != http.StatusOK || lu.json(t)["reglees"] != true || len(lu.json(t)["appareils"].([]any)) == 0 {
		t.Fatalf("liste : %d %s", lu.statut, lu.corps)
	}
	journal := appeler(t, "GET", "/api/v1/journal?limite=50", nil, jetonOK)
	for _, corps := range [][]byte{lu.corps, journal.corps} {
		if bytes.Contains(corps, []byte(adresse)) {
			t.Errorf("l'adresse d'envoi est rendue : %s", corps)
		}
	}

	if r := appeler(t, "POST", tel+"/essai", nil, jetonOK); r.statut != http.StatusOK {
		t.Fatalf("essai : %d %s", r.statut, r.corps)
	}
	recus := recusFirebase(t)
	if len(recus) == 0 || recus[len(recus)-1].Token != adresse || recus[len(recus)-1].Android.Notification["channel_id"] != notifications.CanalPannes {
		t.Fatalf("message reçu par Firebase : %+v", recus)
	}

	mesures := appeler(t, "GET", "/api/v1/mesures-techniques", nil, jetonOK)
	if !bytes.Contains(mesures.corps, []byte(`"cle":"notifications"`)) {
		t.Errorf("mesure « notifications » absente : %s", mesures.corps)
	}

	// Refus de Firebase, puis adresse inconnue : le téléphone est oublié.
	appeler(t, "PUT", tel, map[string]any{"adresse": "refusee", "actives": false}, jetonOK)
	if r := appeler(t, "POST", tel+"/essai", nil, jetonOK); r.statut != http.StatusBadGateway {
		t.Errorf("envoi refusé : %d", r.statut)
	}
	appeler(t, "PUT", tel, map[string]any{"adresse": "inconnue", "actives": false}, jetonOK)
	if r := appeler(t, "POST", tel+"/essai", nil, jetonOK); r.statut != http.StatusBadGateway {
		t.Errorf("adresse inconnue : %d", r.statut)
	}
	if r := appeler(t, "POST", tel+"/essai", nil, jetonOK); r.statut != http.StatusNotFound {
		t.Errorf("téléphone oublié : %d, 404 attendu", r.statut)
	}
}
