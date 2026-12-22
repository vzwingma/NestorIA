package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz"
	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
)

// Tests de la story 1.5 sur le faux deCONZ (internal/deconz/faux), en mémoire
// ou dans la pile e2e : matrice E01-REQ-35, 36, 38, 39, 51, 52.
//
// Seul fichier du paquet à importer deconz (AD-10, internal/deconz/isolation_test.go) :
// câblage du faux deCONZ dans le harnais, assertions propres à deCONZ. Le
// retirer suffit à ôter deCONZ des tests d'intégration.

// cleDeconz : clé acceptée par le faux deCONZ en mode interne.
const cleDeconz = "cle-deconz-tests"

// Équipements deconz de tests/config/, servis par le faux deCONZ.
const (
	lumiereDeconz   = "01a29939-7590-79cd-85d3-3df55c013a10"
	priseDeconz     = "01a29939-75d9-71cc-863c-bf24d0419ef3"
	climatDeconz    = "01a29939-761d-75c7-a18f-a6a37fdc401f"
	ouvertureDeconz = "01a29939-765e-7abe-8cb3-ada53d70f694"
)

// deconzURL : faux deCONZ (API et canal de contrôle).
var deconzURL string

var clientControleDeconz = &http.Client{Timeout: 3 * time.Second}

// init inscrit deCONZ dans le harnais : protocole, faux en mode interne,
// NESTOR_IA_DECONZ_URL en mode externe, contrôle final du journal du faux.
func init() {
	config.EnregistrerProtocole(config.Protocole{Nom: deconz.Protocole, CleAdresse: deconz.CleAdresse, Valider: deconz.ValiderAdresse})
	capacitesAttendues[lumiereDeconz] = "marche,niveau"
	capacitesAttendues[priseDeconz] = "marche"
	capacitesAttendues[climatDeconz] = "temperature,humidite"
	capacitesAttendues[ouvertureDeconz] = "ouvert"
	passerelles = append(passerelles, passerelleTransitoire{
		protocole: deconz.Protocole,
		interne:   demarrerDeconz,
		externe: func() error {
			deconzURL = strings.TrimSuffix(os.Getenv("NESTOR_IA_DECONZ_URL"), "/")
			if deconzURL == "" {
				return errors.New("NESTOR_IA_DECONZ_URL (faux deCONZ) attendue en mode externe")
			}
			return nil
		},
		verifier: func() error {
			interdites, err := requetesDeconzInterdites()
			if err != nil || len(interdites) > 0 {
				return fmt.Errorf("requêtes interdites vers deCONZ (E01-REQ-38) : %v %v", interdites, err)
			}
			return nil
		},
	})
}

// demarrerDeconz : faux deCONZ en mémoire (AD-9), REST et WebSocket sur le
// même port, et adaptateur deconz du hub.
func demarrerDeconz(equipements []modele.Equipement, log *slog.Logger) (pilotage.Passerelle, func(), error) {
	fd := faux.Nouveau(cleDeconz, log)
	tsd := httptest.NewServer(fd)
	fd.DefinirPortWebSocket(tsd.Listener.Addr().(*net.TCPAddr).Port)
	deconzURL = tsd.URL
	pd, err := deconz.Nouveau(deconz.Options{URL: tsd.URL, Cle: cleDeconz, DelaiAccuse: 2 * time.Second}, equipements, log)
	if err != nil {
		tsd.Close()
		return nil, nil, err
	}
	return pd, func() { pd.Fermer(); tsd.Close() }, nil
}

// requetesDeconzInterdites lit le journal du faux deCONZ : seuls les GET et
// les PUT /api/<clé>/lights/<id>/state sont permis (E01-REQ-38, AD-5).
func requetesDeconzInterdites() ([]faux.Requete, error) {
	requetes, err := lireJournalDeconz()
	if err != nil {
		return nil, err
	}
	if len(requetes) == 0 {
		return nil, errors.New("journal du faux deCONZ vide : le hub ne l'a pas interrogé")
	}
	var interdites []faux.Requete
	for _, r := range requetes {
		parties := strings.Split(r.Chemin, "/")
		etat := len(parties) == 6 && parties[1] == "api" && parties[3] == "lights" && parties[5] == "state"
		if r.Methode != http.MethodGet && !(r.Methode == http.MethodPut && etat) {
			interdites = append(interdites, r)
		}
	}
	return interdites, nil
}

// controlerDeconz envoie un ordre au canal de contrôle du faux deCONZ.
func controlerDeconz(t *testing.T, chemin string, ordre any) {
	t.Helper()
	b, _ := json.Marshal(ordre)
	res, err := clientControleDeconz.Post(deconzURL+"/controle"+chemin, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("contrôle du faux deCONZ : %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("contrôle du faux deCONZ %s : statut %d", chemin, res.StatusCode)
	}
}

// lireJournalDeconz : requêtes reçues par le faux deCONZ depuis son démarrage.
func lireJournalDeconz() ([]faux.Requete, error) {
	res, err := clientControleDeconz.Get(deconzURL + "/controle/journal")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var j struct {
		Requetes []faux.Requete `json:"requetes"`
	}
	err = json.NewDecoder(res.Body).Decode(&j)
	return j.Requetes, err
}

// E01-REQ-51 : la pièce du capteur climat deCONZ (salon) porte sa mesure.
func TestDeconzMesurePiece(t *testing.T) {
	attendreDispo(t, climatDeconz, "disponible")
	r := appeler(t, "GET", "/api/v1/pieces", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	if m := mesuresParPiece(r.json(t)["pieces"].([]any))[salon]; m == nil || m["equipementId"] != climatDeconz || m["temperature"] != 21.5 || m["humidite"] != 48.0 || m["misAJour"] == nil {
		t.Fatalf("mesure du salon : %v", m)
	}
}

// E01-REQ-35 : allumer la lumière deCONZ au niveau mémorisé 40 envoie
// PUT {on: true, bri: 102} et répond à l'événement du flux ; journal succes.
// Parité dzVents (E01-REQ-34) : règle du niveau mémorisé reprise de
// getLevelFromState (global_data.lua) : éteindre garde le niveau, allumer y revient.
func TestDeconzAllumerLumiere(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	etatDe(t, commander(t, lumiereDeconz, "niveau", 40))
	if e := etatDe(t, commander(t, lumiereDeconz, "marche", false)); e["marche"] != false || e["niveau"] != 40.0 {
		t.Fatalf("éteinte : %v", e)
	}
	r := commander(t, lumiereDeconz, "marche", true)
	if e := etatDe(t, r); e["marche"] != true || e["niveau"] != 40.0 {
		t.Fatalf("rallumée : %v", e)
	}
	if d := r.json(t)["delaiMs"].(float64); d <= 0 || d >= 500 {
		t.Fatalf("délai %v ms", d)
	}
	// Dernier PUT : la supervision lit la passerelle en parallèle.
	j := slices.DeleteFunc(journalDeconz(t), func(r faux.Requete) bool { return r.Methode != http.MethodPut })
	if der := j[len(j)-1]; der.Methode != "PUT" || !strings.HasSuffix(der.Chemin, "/lights/1/state") || der.Corps != `{"bri":102,"on":true}` {
		t.Fatalf("requête deCONZ %+v", der)
	}
	e := derniereEntree(t)
	verifierTraceDeconz(t, e, lumiereDeconz, "succes", "")
	etatDe(t, commander(t, lumiereDeconz, "marche", false))
	// Prise : marche seule.
	if etatDe(t, commander(t, priseDeconz, "marche", true))["marche"] != true || etatDe(t, commander(t, priseDeconz, "marche", false))["marche"] != false {
		t.Fatal("prise deCONZ non commandée")
	}
}

func TestDeconzDelaiInclutAccuse(t *testing.T) {
	attendreDispo(t, priseDeconz, "disponible")
	etatDe(t, commander(t, priseDeconz, "marche", false))
	const delai = 250
	controlerDeconz(t, "", map[string]any{"delaiMs": delai})
	t.Cleanup(func() {
		controlerDeconz(t, "", map[string]any{"delaiMs": 0})
		etatDe(t, commander(t, priseDeconz, "marche", false))
	})
	r := commander(t, priseDeconz, "marche", true)
	if etatDe(t, r)["marche"] != true {
		t.Fatalf("prise non allumée : %s", r.corps)
	}
	d := r.json(t)["delaiMs"].(float64)
	if d < delai {
		t.Fatalf("delaiMs=%v, retard injecté=%d ms", d, delai)
	}
	e := derniereEntree(t)
	verifierTraceDeconz(t, e, priseDeconz, "succes", "")
	if e["delaiMs"] != d {
		t.Fatalf("délai au journal %v, réponse %v", e["delaiMs"], d)
	}
}

// E01-REQ-35 : flux muet, 504 sans_accuse, journal echec.
func TestDeconzSansAccuse(t *testing.T) {
	attendreDispo(t, priseDeconz, "disponible")
	etatDe(t, commander(t, priseDeconz, "marche", false))
	controlerDeconz(t, "", map[string]any{"muet": true})
	t.Cleanup(func() {
		controlerDeconz(t, "", map[string]any{"muet": false})
		// Resynchronise : le faux a allumé la prise sans l'annoncer.
		etatDe(t, commander(t, priseDeconz, "marche", false))
	})
	r := commander(t, priseDeconz, "marche", true)
	if r.statut != 504 || r.json(t)["motif"] != "sans_accuse" {
		t.Fatalf("statut %d %s", r.statut, r.corps)
	}
	if e := derniereEntree(t); e["resultat"] != "echec" || e["motif"] != "sans_accuse" {
		t.Fatalf("journal %v", e)
	}
}

// E01-REQ-35 : ressource injoignable (reachable: false) ou erreur deCONZ, 503.
func TestDeconzInjoignable(t *testing.T) {
	controlerDeconz(t, "/lights/2", map[string]any{"state": map[string]any{"reachable": false}})
	t.Cleanup(func() {
		controlerDeconz(t, "/lights/2", map[string]any{"state": map[string]any{"reachable": true}})
		attendreDispo(t, priseDeconz, "disponible")
	})
	attendreDispo(t, priseDeconz, "injoignable")
	r := commander(t, priseDeconz, "marche", true)
	if r.statut != 503 || r.json(t)["motif"] != "injoignable" {
		t.Fatalf("reachable false : %d %s", r.statut, r.corps)
	}
	if e := derniereEntree(t); e["resultat"] != "echec" || e["motif"] != "injoignable" {
		t.Fatalf("journal %v", e)
	}

	attendreDispo(t, lumiereDeconz, "disponible")
	controlerDeconz(t, "", map[string]any{"erreurPut": true})
	t.Cleanup(func() { controlerDeconz(t, "", map[string]any{"erreurPut": false}) })
	r = commander(t, lumiereDeconz, "niveau", 55)
	if r.statut != 503 || r.json(t)["motif"] != "injoignable" {
		t.Fatalf("erreur deCONZ : %d %s", r.statut, r.corps)
	}
}

// E01-REQ-36 : un changement venu d'ailleurs (Domoticz) suit dans le hub sous 2 s.
func TestDeconzChangementExterne(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	etatDe(t, commander(t, lumiereDeconz, "marche", true))
	controlerDeconz(t, "/lights/1", map[string]any{"state": map[string]any{"on": false}})
	attendreEtat(t, lumiereDeconz, "marche", false, 2*time.Second)
	controlerDeconz(t, "/sensors/4", map[string]any{"state": map[string]any{"open": true}})
	t.Cleanup(func() { controlerDeconz(t, "/sensors/4", map[string]any{"state": map[string]any{"open": false}}) })
	attendreEtat(t, ouvertureDeconz, "ouvert", true, 2*time.Second)
}

// E01-REQ-36, AD-4 : flux coupé, équipements deconz injoignables et commande
// refusée ; reconnexion puis relecture de /lights et /sensors.
func TestDeconzFluxCoupe(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	i := appeler(t, "GET", "/api/v1/equipements/"+climatDeconz, nil, jetonOK).json(t)
	date, err := time.Parse(time.RFC3339Nano, i["misAJour"].(string))
	if err != nil {
		t.Fatal(err)
	}
	controlerDeconz(t, "", map[string]any{"refuserFlux": true, "couperFlux": true})
	t.Cleanup(func() { controlerDeconz(t, "", map[string]any{"refuserFlux": false}) })
	for _, id := range []string{lumiereDeconz, priseDeconz, climatDeconz, ouvertureDeconz} {
		attendreDispo(t, id, "injoignable")
	}
	attendreDispo(t, lumiereSalon, "disponible") // Zigbee2MQTT n'est pas touché
	if r := commander(t, lumiereDeconz, "marche", true); r.statut != 503 || r.json(t)["motif"] != "injoignable" {
		t.Fatalf("commande pendant la coupure : %d %s", r.statut, r.corps)
	}
	changerTemperature := func(centiemes int, date time.Time) {
		controlerDeconz(t, "/sensors/1", map[string]any{"state": map[string]any{
			"temperature": centiemes, "lastupdated": date.Format(time.RFC3339Nano),
		}})
	}
	changerTemperature(2334, date.Add(time.Second))
	t.Cleanup(func() {
		changerTemperature(2150, date.Add(2*time.Second))
		attendreEtat(t, climatDeconz, "temperature", 21.5, 5*time.Second)
	})
	avant := len(journalDeconz(t))
	controlerDeconz(t, "", map[string]any{"refuserFlux": false})
	for _, id := range []string{lumiereDeconz, priseDeconz, climatDeconz, ouvertureDeconz} {
		attendreDispo(t, id, "disponible")
	}
	r := appeler(t, "GET", "/api/v1/pieces", nil, jetonOK)
	if m := mesuresParPiece(r.json(t)["pieces"].([]any))[salon]; m == nil || m["temperature"] != 23.34 || m["humidite"] != 48.0 {
		t.Fatalf("nouvelle mesure non relue : %v", m)
	}
	lus := map[string]bool{}
	for _, r := range journalDeconz(t)[avant:] {
		lus[r.Methode+" "+r.Chemin[strings.LastIndex(r.Chemin, "/"):]] = true
	}
	if !lus["GET /lights"] || !lus["GET /sensors"] {
		t.Fatalf("relecture absente après reconnexion : %v", lus)
	}
}

// Une nouvelle commande sur la lumière deCONZ remplace celle qui attend son accusé.
func TestDeconzCommandeRemplacee(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	etatDe(t, commander(t, lumiereDeconz, "niveau", 40))
	t.Cleanup(func() {
		controlerDeconz(t, "", map[string]any{"muet": false})
		etatDe(t, commander(t, lumiereDeconz, "marche", false))
	})
	controlerDeconz(t, "", map[string]any{"muet": true})
	avant := len(journalDeconz(t))
	premiere := commanderDeconzEnFond(t, "niveau", 20)
	attendrePutDeconz(t, avant, `{"bri":51,"on":true}`)
	seconde := commanderDeconzEnFond(t, "niveau", 80)
	if r := premiere(); r.statut != 409 || r.json(t)["motif"] != "remplacee" {
		t.Fatalf("première commande : %d %s", r.statut, r.corps)
	}
	e := derniereEntree(t)
	verifierTraceDeconz(t, e, lumiereDeconz, "refus", "remplacee")
	if e["capacite"] != "niveau" || e["valeur"] != 20.0 {
		t.Fatalf("commande remplacée non journalisée : %v", e)
	}
	attendrePutDeconz(t, avant, `{"bri":203,"on":true}`)
	controlerDeconz(t, "", map[string]any{"muet": false})
	controlerDeconz(t, "/lights/1", map[string]any{"state": map[string]any{"on": true, "bri": 203}})
	if r := seconde(); etatDe(t, r)["niveau"] != 80.0 {
		t.Fatalf("seconde commande : %s", r.corps)
	}
	verifierTraceDeconz(t, derniereEntree(t), lumiereDeconz, "succes", "")
}

func TestDeconzExtinctionApresRemplacement(t *testing.T) {
	for _, avecEvenement := range []bool{false, true} {
		nom := "REST_seul"
		if avecEvenement {
			nom = "avec_evenement"
		}
		t.Run(nom, func(t *testing.T) {
			attendreDispo(t, lumiereDeconz, "disponible")
			etatDe(t, commander(t, lumiereDeconz, "niveau", 40))
			etatDe(t, commander(t, lumiereDeconz, "marche", false))
			controlerDeconz(t, "", map[string]any{"muet": true})
			t.Cleanup(func() {
				controlerDeconz(t, "", map[string]any{"muet": false})
				controlerDeconz(t, "/lights/1", map[string]any{"state": map[string]any{"on": false, "bri": 203}})
				attendreEtat(t, lumiereDeconz, "niveau", 80.0, 2*time.Second)
				etatDe(t, commander(t, lumiereDeconz, "niveau", 40))
				etatDe(t, commander(t, lumiereDeconz, "marche", false))
			})
			avant := len(journalDeconz(t))
			premiere := commanderDeconzEnFond(t, "marche", true)
			attendrePutDeconz(t, avant, `{"bri":102,"on":true}`)
			seconde := commanderDeconzEnFond(t, "marche", false)
			if r := premiere(); r.statut != 409 || r.json(t)["motif"] != "remplacee" {
				t.Fatalf("allumage : %d %s", r.statut, r.corps)
			}
			e := derniereEntree(t)
			verifierTraceDeconz(t, e, lumiereDeconz, "refus", "remplacee")
			if e["capacite"] != "marche" || e["valeur"] != true || e["delaiMs"] != nil {
				t.Fatalf("trace de l'allumage : %v", e)
			}
			attendrePutDeconz(t, avant, `{"on":false}`)
			if avecEvenement {
				controlerDeconz(t, "", map[string]any{"muet": false})
				controlerDeconz(t, "/lights/1", map[string]any{"state": map[string]any{"on": false, "bri": 102}})
			}
			r := seconde()
			e = derniereEntree(t)
			if avecEvenement {
				if etatDe(t, r)["marche"] != false {
					t.Fatalf("extinction non confirmée : %s", r.corps)
				}
				verifierTraceDeconz(t, e, lumiereDeconz, "succes", "")
				if d, ok := e["delaiMs"].(float64); !ok || d <= 0 || d != r.json(t)["delaiMs"] {
					t.Fatalf("délai au journal : %v ; réponse : %s", e, r.corps)
				}
			} else {
				if r.statut != 504 || r.json(t)["motif"] != "sans_accuse" {
					t.Fatalf("extinction sur le seul REST : %d %s", r.statut, r.corps)
				}
				verifierTraceDeconz(t, e, lumiereDeconz, "echec", "sans_accuse")
				if e["delaiMs"] != nil {
					t.Fatalf("délai d'accusé sans succès : %v", e)
				}
			}
			if e["capacite"] != "marche" || e["valeur"] != false {
				t.Fatalf("trace de l'extinction : %v", e)
			}
		})
	}
}

func TestDeconzCommandeSansJeton(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	avant := len(journalDeconz(t))
	chemin := "/api/v1/equipements/" + lumiereDeconz + "/commandes"
	r := appeler(t, "POST", chemin, map[string]any{"capacite": "marche", "valeur": true}, "")
	if r.statut != 401 || r.json(t)["motif"] != "non_authentifie" {
		t.Fatalf("commande sans jeton : %d %s", r.statut, r.corps)
	}
	if slices.ContainsFunc(journalDeconz(t)[avant:], func(r faux.Requete) bool { return r.Methode == http.MethodPut }) {
		t.Fatal("un PUT a été envoyé sans jeton")
	}
	e := derniereEntree(t)
	if e["type"] != "securite" || e["action"] != "requete_refusee POST "+chemin || e["nature"] != "humain" ||
		e["resultat"] != "refus" || e["motif"] != "jeton absent" || e["auteur"] != nil {
		t.Fatalf("trace du refus sans jeton : %v", e)
	}
}

func verifierTraceDeconz(t *testing.T, e map[string]any, id, resultat, motif string) {
	t.Helper()
	auteur, _ := e["auteur"].(map[string]any)
	origine, _ := e["origine"].(map[string]any)
	adresse, _ := origine["adresse"].(string)
	raison, _ := e["motif"].(string)
	if e["type"] != "commande" || e["action"] != "commande" || e["nature"] != "humain" || e["heure"] == nil ||
		e["equipementId"] != id || e["resultat"] != resultat || raison != motif ||
		auteur["sujet"] != "admin-test" || auteur["role"] != "admin" || origine["canal"] != "locale" ||
		origine["appareil"] != "tests-integration" || net.ParseIP(adresse) == nil {
		t.Fatalf("trace de commande incorrecte : %v", e)
	}
}

func commanderDeconzEnFond(t *testing.T, capacite string, valeur any) func() reponse {
	t.Helper()
	ctx, annuler := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(annuler)
	type resultat struct {
		req  *http.Request
		res  *http.Response
		data []byte
		err  error
	}
	reponses := make(chan resultat, 1)
	go func() {
		req, res, data, err := appelerBrut(ctx, "POST", "/api/v1/equipements/"+lumiereDeconz+"/commandes",
			map[string]any{"capacite": capacite, "valeur": valeur}, jetonOK)
		reponses <- resultat{req, res, data, err}
	}()
	return func() reponse {
		t.Helper()
		select {
		case <-ctx.Done():
			t.Fatalf("pas de réponse pour la commande %s=%v : %v", capacite, valeur, ctx.Err())
		case r := <-reponses:
			if r.err != nil {
				t.Fatal(r.err)
			}
			verifierContrat(t, r.req, r.res, r.data)
			return reponse{r.res.StatusCode, r.data, r.res.Header}
		}
		return reponse{}
	}
}

func attendrePutDeconz(t *testing.T, avant int, corps string) {
	t.Helper()
	for fin := time.Now().Add(2 * time.Second); time.Now().Before(fin); time.Sleep(10 * time.Millisecond) {
		for _, r := range journalDeconz(t)[avant:] {
			if r.Methode == http.MethodPut && r.Chemin == "/api/***/lights/1/state" && r.Corps == corps {
				return
			}
		}
	}
	t.Fatalf("PUT %s absent du journal du faux", corps)
}

// E01-REQ-51, E01-REQ-52 : le capteur climat deCONZ rassemble température et
// humidité (÷ 100) ; la pression n'apparaît pas. Parité dzVents (E01-REQ-34) :
// Devices_TempHumidity.lua fusionnait température et humidité d'un capteur
// Xiaomi en un dispositif par pièce.
func TestDeconzCapteurClimat(t *testing.T) {
	attendreDispo(t, climatDeconz, "disponible")
	e := appeler(t, "GET", "/api/v1/equipements/"+climatDeconz, nil, jetonOK).json(t)
	etat := e["etat"].(map[string]any)
	if e["protocole"] != "deconz" || etat["temperature"] != 21.5 || etat["humidite"] != 48.0 || len(etat) != 2 {
		t.Fatalf("capteur climat %v", e)
	}
}

// E01-REQ-39, E01-REQ-52 : ressources non déclarées listées hors inventaire,
// une fois par adresse ; pression seule et passerelle absentes.
func TestHorsInventaire(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	r := appeler(t, "GET", "/api/v1/equipements/hors-inventaire", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	var ids []string
	for _, x := range r.json(t)["elements"].([]any) {
		el := x.(map[string]any)
		if el["protocole"] != "deconz" {
			continue
		}
		if el["nomPasserelle"] == "" || el["vuLe"] == nil {
			t.Errorf("élément %v", el)
		}
		ids = append(ids, el["uniqueid"].(string))
	}
	if strings.Join(ids, ",") != "00:15:8d:00:00:00:00:05-01,00:17:88:01:00:00:00:06-0b" {
		t.Fatalf("hors inventaire %v", ids)
	}
}

func TestDeconzAjoutAChaud(t *testing.T) {
	attendreDispo(t, lumiereDeconz, "disponible")
	const id = "00:17:88:01:00:00:00:99-0b"
	chercher := func(present bool) {
		t.Helper()
		for fin := time.Now().Add(3 * time.Second); time.Now().Before(fin); time.Sleep(25 * time.Millisecond) {
			r := appeler(t, "GET", "/api/v1/equipements/hors-inventaire", nil, jetonOK)
			trouve := false
			for _, x := range r.json(t)["elements"].([]any) {
				el := x.(map[string]any)
				trouve = trouve || (el["uniqueid"] == id && el["protocole"] == "deconz")
			}
			if trouve == present {
				return
			}
		}
		t.Fatalf("hors inventaire : %s, présence attendue %v", id, present)
	}
	chercher(false)
	controlerDeconz(t, "/ajouter/lights/99", map[string]any{"uniqueid": id, "name": "Lampe ajoutée"})
	t.Cleanup(func() {
		controlerDeconz(t, "/retirer/lights/99", nil)
		chercher(false)
	})
	chercher(true)
}

func journalDeconz(t *testing.T) []faux.Requete {
	t.Helper()
	j, err := lireJournalDeconz()
	if err != nil {
		t.Fatal(err)
	}
	return j
}
