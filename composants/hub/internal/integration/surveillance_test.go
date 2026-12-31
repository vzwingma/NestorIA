package integration

// Story 3 : présence, mesures techniques et alertes contre la fausse Freebox.

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/presence"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// telephone : en Wi-Fi sur la fausse Freebox de la pile de tests
// (docker-compose.e2e.yml) ; chaque adulte appairé par les tests porte son
// adresse.
const telephone = "aa:bb:cc:00:00:01"

var urlFreebox string

// demarrerSurveillance : mode interne, avec une fausse Freebox autorisée et
// des cadences courtes.
func demarrerSurveillance(cfg *config.Config, dir string, log *slog.Logger) (*presence.Moniteur, *appareils.Registre, *alertes.Registre, func(), error) {
	f := faux.Nouvelle()
	f.Modifier(func(e *faux.Etat) { e.Stations[telephone] = "telephone-simule" })
	srv := httptest.NewServer(f)
	urlFreebox = srv.URL
	client, err := freebox.Nouveau(srv.URL)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	b64, err := secrets.Generer()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	cle, err := secrets.Lire(b64)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	ctx, annuler := context.WithCancel(context.Background())
	jeton, _, err := client.DemanderAutorisation(ctx, "test", "integration")
	if err != nil {
		annuler()
		return nil, nil, nil, nil, err
	}
	chemin := filepath.Join(dir, freebox.FichierJeton)
	if err := cle.Ecrire(chemin, []byte(jeton)); err != nil {
		annuler()
		return nil, nil, nil, nil, err
	}
	registre := alertes.Nouveau(nil)
	acces := &freebox.Acces{Client: client, Cle: cle, Chemin: chemin}
	telephones := appareils.Ouvrir(appareils.Options{
		Chemin: filepath.Join(dir, appareils.Fichier), CheminHeure: filepath.Join(dir, appareils.FichierHeure),
		CheminComptes: filepath.Join(dir, appareils.FichierComptes), Jetons: emetteur, Log: log,
		Synchronisee: func() (bool, error) { return true, nil },
		Adresses:     acces.AdresseMAC, CleEmpreinte: appareils.CleEmpreinte(cle),
	})
	var adultes []string
	for _, p := range cfg.Profils {
		if p.Sujet != appareils.SujetTablette {
			adultes = append(adultes, p.Sujet)
		}
	}
	m := presence.Nouveau(presence.Options{
		Source: acces, Empreinte: telephones.Empreinte,
		Telephones: func() presence.Comptes {
			empreintes, complet := telephones.Telephones(adultes)
			return presence.Comptes{Empreintes: empreintes, Complet: complet}
		},
		Mesures: cfg.Mesures, Alertes: registre,
		Depot: etats.Ouvrir("", log), Log: log, Invite: lesInvites.UnPresent, Periode: 50 * time.Millisecond, Silence: 300 * time.Millisecond, DelaiPlayer: 300 * time.Millisecond,
	})
	fini := make(chan struct{})
	go func() { defer close(fini); m.Surveiller(ctx) }()
	return m, telephones, registre, func() { annuler(); <-fini; telephones.Fermer(); srv.Close() }, nil
}

func simulerFreebox(t *testing.T, champs map[string]any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(champs)
	methode := http.MethodPost
	if champs == nil {
		methode = http.MethodGet
	}
	req, _ := http.NewRequest(methode, urlFreebox+"/controle", bytes.NewReader(b))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var m map[string]any
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("contrôle de la fausse Freebox : %d %v", res.StatusCode, err)
	}
	return m
}

// attendre interroge un chemin jusqu'à ce que la condition soit vraie ; au
// rythme du hub réel (10 s, 1 s dans la pile de tests), un changement prend
// jusqu'à 30 s.
func attendre(t *testing.T, chemin string, condition func(map[string]any) bool) map[string]any {
	t.Helper()
	var dernier map[string]any
	for fin := time.Now().Add(45 * time.Second); time.Now().Before(fin); time.Sleep(100 * time.Millisecond) {
		r := appeler(t, "GET", chemin, nil, jetonOK)
		if r.statut != http.StatusOK {
			t.Fatalf("%s : %d %s", chemin, r.statut, r.corps)
		}
		if dernier = r.json(t); condition(dernier) {
			return dernier
		}
	}
	t.Fatalf("%s : condition jamais atteinte : %v", chemin, dernier)
	return nil
}

func presenceVaut(valeur string) func(map[string]any) bool {
	return func(m map[string]any) bool { return m["statuts"].([]any)[0].(map[string]any)["valeur"] == valeur }
}

func mesureVaut(cle, etat string) func(map[string]any) bool {
	return func(m map[string]any) bool {
		for _, v := range m["mesures"].([]any) {
			if v := v.(map[string]any); v["cle"] == cle {
				return v["etat"] == etat
			}
		}
		return false
	}
}

func alerte(typ, etat string) func(map[string]any) bool {
	return func(m map[string]any) bool {
		liste := m["alertes"].([]any)
		for _, v := range liste {
			if v := v.(map[string]any); v["type"] == typ {
				return v["etat"] == etat // la plus récente de ce type
			}
		}
		return false
	}
}

// E01-REQ-17 à 22, 24, 49.
func TestPresenceMesuresEtAlertes(t *testing.T) {
	present := map[string]any{"stations": map[string]string{strings.ToUpper(telephone): "telephone-simule"},
		"connexion": "up", "appareils": map[string]bool{"Freebox Player POP": true, "NAS-CS-VZ": true}}
	t.Cleanup(func() { simulerFreebox(t, present) })
	simulerFreebox(t, present)
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("freebox", presence.Normale))
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("player", presence.Normale))

	simulerFreebox(t, map[string]any{"stations": map[string]string{}, "connexion": "down", "appareils": map[string]bool{"Freebox Player POP": false}})
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Absents))
	// AD-30 : le hub déjà démarré (mode externe) garde son délai de 15 min, donc
	// le Player reste normal ; le mode interne a un délai court.
	etatPlayer := presence.Injoignable
	if os.Getenv("NESTOR_IA_URL") != "" {
		etatPlayer = presence.Normale
	}
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("player", etatPlayer))
	attendre(t, "/api/v1/alertes?etat=ouverte", alerte(alertes.InternetCoupe, alertes.Ouverte))

	simulerFreebox(t, present)
	attendre(t, "/api/v1/alertes?limite=200", alerte(alertes.InternetCoupe, alertes.Resolue))
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))

	// AD-25 : aucune adresse de téléphone ne sort de l'API.
	for _, chemin := range []string{"/api/v1/statuts", "/api/v1/mesures-techniques", "/api/v1/alertes", "/api/v1/journal?limite=500"} {
		if r := appeler(t, "GET", chemin, nil, jetonOK); strings.Contains(strings.ToLower(string(r.corps)), telephone) {
			t.Errorf("%s contient une adresse : %s", chemin, r.corps)
		}
	}
	// Lecture seule : aucune écriture hors connexion.
	if e := simulerFreebox(t, nil)["ecrituresRefusees"].([]any); len(e) != 0 {
		t.Errorf("écritures sur la Freebox : %v", e)
	}
}

func TestAlertesRefus(t *testing.T) {
	for _, chemin := range []string{"/api/v1/alertes?etat=acquittee", "/api/v1/alertes?limite=0", "/api/v1/alertes?limite=201"} {
		if r := appeler(t, "GET", chemin, nil, jetonOK); r.statut != http.StatusBadRequest {
			t.Errorf("%s : %d", chemin, r.statut)
		}
	}
	for _, chemin := range []string{"/api/v1/statuts", "/api/v1/mesures-techniques", "/api/v1/alertes"} {
		if r := appeler(t, "GET", chemin, nil, ""); r.statut != http.StatusUnauthorized {
			t.Errorf("%s sans jeton : %d", chemin, r.statut)
		}
	}
}

// E03-REQ-31 à 34, 71, 72, 75 et 76. tests/config/supervision.yaml surveille la
// porte-fenêtre deCONZ : alerte à 3 s, rappels à 6 et 30 s.
func TestOuvertureOubliee(t *testing.T) {
	const capteur = "01a29939-765e-7abe-8cb3-ada53d70f694"
	ouvrir := func(ouvert bool) {
		controlerDeconz(t, "/sensors/4", map[string]any{"state": map[string]any{"open": ouvert}})
	}
	// La plus récente alerte d'ouverture oubliée de ce capteur.
	oubli := func(condition func(map[string]any) bool) func(map[string]any) bool {
		return func(m map[string]any) bool {
			for _, v := range m["alertes"].([]any) {
				v := v.(map[string]any)
				if c, ok := v["cible"].(map[string]any); ok && v["type"] == alertes.OuvertureOubliee && c["id"] == capteur {
					return condition(v)
				}
			}
			return false
		}
	}
	derniere := func(m map[string]any) map[string]any {
		var a map[string]any
		oubli(func(v map[string]any) bool { a = v; return true })(m)
		return a
	}
	etat := func(voulu string, rappels float64) func(map[string]any) bool {
		return oubli(func(a map[string]any) bool {
			return a["etat"] == voulu && a["rappels"].(map[string]any)["nombre"].(float64) >= rappels
		})
	}
	t.Cleanup(func() { ouvrir(false) })
	ouvrir(false)
	ouvrir(true)
	a := derniere(attendre(t, "/api/v1/alertes?etat=ouverte", etat(alertes.Ouverte, 0)))
	if a["gravite"] != alertes.Alarme || a["depuis"] == nil {
		t.Fatalf("%v", a)
	}
	chemin := "/api/v1/alertes/" + a["id"].(string) + "/rappels"
	arret := map[string]any{"valeur": "arretes"}
	attendre(t, "/api/v1/alertes?etat=ouverte", etat(alertes.Ouverte, 1))
	// /maison rend la même alerte.
	if r := appeler(t, "GET", "/api/v1/maison", nil, jetonOK); !strings.Contains(string(r.corps), a["id"].(string)) {
		t.Errorf("/maison : %s", r.corps)
	}

	refus := func(chemin string, corps any, j string, statut int, motif string) {
		t.Helper()
		r := appeler(t, "PUT", chemin, corps, j)
		if r.statut != statut || (motif != "" && r.json(t)["motif"] != motif) {
			t.Errorf("%s %v : %d %s, %d %s attendu", chemin, corps, r.statut, r.corps, statut, motif)
		}
	}
	invite, err := emetteur.Emettre(jeton.Demande{Sujet: "invite-test", Role: jeton.RoleAdmin, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	refus(chemin, arret, "", http.StatusUnauthorized, "")
	refus(chemin, arret, invite, http.StatusForbidden, "role_insuffisant")
	refus(chemin, map[string]any{"valeur": "actifs"}, jetonOK, http.StatusUnprocessableEntity, "valeur_invalide")
	refus(chemin, "arretes", jetonOK, http.StatusBadRequest, "requete_invalide")
	refus(chemin, map[string]any{"valeur": strings.Repeat("a", 5000)}, jetonOK, http.StatusRequestEntityTooLarge, "corps_trop_grand")
	refus("/api/v1/alertes/01a29939-0000-7000-8000-000000000000/rappels", arret, jetonOK, http.StatusNotFound, "introuvable")

	premier := appeler(t, "PUT", chemin, arret, jetonOK)
	second := appeler(t, "PUT", chemin, arret, jetonOK)
	if premier.statut != http.StatusOK || second.statut != http.StatusOK {
		t.Fatalf("%d %s / %d %s", premier.statut, premier.corps, second.statut, second.corps)
	}
	le := premier.json(t)["rappels"].(map[string]any)["arretesLe"]
	if le == nil || second.json(t)["rappels"].(map[string]any)["arretesLe"] != le {
		t.Errorf("arretesLe : %s puis %s", premier.corps, second.corps)
	}
	if r := appeler(t, "GET", "/api/v1/journal?limite=500", nil, jetonOK); !strings.Contains(string(r.corps), "laisser_ouvert") {
		t.Errorf("journal sans « laisser_ouvert » : %s", r.corps)
	}

	ouvrir(false)
	attendre(t, "/api/v1/alertes?limite=200", oubli(func(v map[string]any) bool { return v["etat"] == alertes.Resolue }))
	refus(chemin, arret, jetonOK, http.StatusConflict, "alerte_resolue")
}

// E07-REQ-11 : le dernier téléphone parti, un invité présent garde la maison
// en Présents ; son retrait la fait passer en Absents.
func TestPresenceDUnInvite(t *testing.T) {
	id, code := creerInvite(t, true)
	passDe(t, code)
	t.Cleanup(func() {
		simulerFreebox(t, map[string]any{"stations": map[string]string{strings.ToUpper(telephone): "telephone-simule"}})
		attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))
	})
	simulerFreebox(t, map[string]any{"stations": map[string]string{}})
	// Plusieurs relevés : un toutes les 50 ms ici, un par seconde dans la pile.
	duree := 500 * time.Millisecond
	if interne == nil {
		duree = 4 * time.Second
	}
	time.Sleep(duree)
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))
	appeler(t, "PUT", routeInvites+"/"+id+"/etat", map[string]any{"etat": "retire"}, jetonOK)
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Absents))
}

// E03-REQ-79, 81 et 84 : la porte-fenêtre deCONZ ne signale son passage que
// maison vide, et la fermeture résout l'alerte.
func TestOuvertureMaisonVide(t *testing.T) {
	const capteur = "01a29939-765e-7abe-8cb3-ada53d70f694"
	ouvrir := func(ouvert bool) {
		controlerDeconz(t, "/sensors/4", map[string]any{"state": map[string]any{"open": ouvert}})
	}
	etatCapteur := func(ouvert bool) {
		attendre(t, "/api/v1/equipements/"+capteur, func(m map[string]any) bool {
			e, ok := m["etat"].(map[string]any)
			return ok && e["ouvert"] == ouvert
		})
		time.Sleep(1200 * time.Millisecond) // une lecture du paquet ouvertures
	}
	passages := func(etat string, n int) func(map[string]any) bool {
		return func(m map[string]any) bool {
			vus := 0
			for _, v := range m["alertes"].([]any) {
				v := v.(map[string]any)
				if v["type"] == alertes.OuvertureMaisonVide && (etat == "" || v["etat"] == etat && v["depuis"] != nil && v["gravite"] == alertes.Alarme) {
					vus++
				}
			}
			return vus == n
		}
	}
	present := map[string]any{"stations": map[string]string{strings.ToUpper(telephone): "telephone-simule"}}
	t.Cleanup(func() {
		ouvrir(false)
		simulerFreebox(t, present)
		attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))
	})
	simulerFreebox(t, present)
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Presents))
	ouvrir(false)
	etatCapteur(false)
	avant := 0
	attendre(t, "/api/v1/alertes?limite=200", func(m map[string]any) bool {
		for !passages("", avant)(m) {
			avant++
		}
		return true
	})
	ouvrir(true)
	etatCapteur(true)
	ouvrir(false)
	etatCapteur(false)
	attendre(t, "/api/v1/alertes?limite=200", passages("", avant))

	simulerFreebox(t, map[string]any{"stations": map[string]string{}})
	attendre(t, "/api/v1/statuts", presenceVaut(presence.Absents))
	ouvrir(true)
	attendre(t, "/api/v1/alertes?etat=ouverte", passages(alertes.Ouverte, 1))
	ouvrir(false)
	attendre(t, "/api/v1/alertes?etat=ouverte", passages("", 0))
}
