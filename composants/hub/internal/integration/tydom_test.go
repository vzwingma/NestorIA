//go:debug rsa1024min=0

package integration

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom/faux"
)

// Tests de la story 2.1 sur la fausse box Tydom (internal/tydom/faux), en
// mémoire ou dans la pile e2e, à travers le vrai relais de chiffrement.
//
// Seul fichier du paquet à importer tydom (E02 AD-1,
// internal/tydom/isolation_test.go). Le réglage rsa1024min ci-dessus sert à la
// fausse box, dans ce programme de test ; le hub livré ne l'a pas (E02-REQ-26).

// Volets et groupes de tests/config/.
const (
	voletSalon       = "01a29b0c-9000-7000-8000-000000000001"
	voletChambre     = "01a29b0c-9000-7000-8000-000000000002"
	adrVoletSalon    = "1001/1001"
	adrVoletChambre  = "1002/1001"
	thermostat       = "01a29b0c-9000-7000-8000-000000000003"
	commandesTous    = "/api/v1/groupes/01a29b0c-9000-7000-8000-000000000012/commandes"
	groupeTousVolets = "/api/v1/groupes/01a29b0c-9000-7000-8000-000000000012"
)

// tydomURL : canal de contrôle de la fausse box.
var tydomURL string

func init() {
	config.EnregistrerProtocole(config.Protocole{Nom: tydom.Protocole, CleAdresse: tydom.CleAdresse, Valider: tydom.ValiderAdresse, Types: tydom.Types()})
	capacitesAttendues[voletSalon] = "ouvert,position"
	capacitesAttendues[voletChambre] = "ouvert,position"
	capacitesAttendues[thermostat] = "consigne,temperature,regime"
	passerelles = append(passerelles, passerelleTransitoire{
		protocole: tydom.Protocole,
		interne:   demarrerTydom,
		externe: func() error {
			if tydomURL = os.Getenv("NESTOR_IA_SIM_TYDOM_URL"); tydomURL == "" {
				return errors.New("NESTOR_IA_SIM_TYDOM_URL (fausse box Tydom) attendue en mode externe")
			}
			return nil
		},
		verifier: func() error {
			appels, err := lireJournalTydom()
			if err != nil {
				return err
			}
			if len(appels) == 0 {
				return errors.New("journal de la fausse box vide : le hub ne l'a pas interrogée")
			}
			for _, a := range appels {
				if !a.Permis() {
					return fmt.Errorf("appel interdit vers la box (E02-REQ-19) : %+v", a)
				}
			}
			return nil
		},
	})
}

// demarrerTydom : fausse box en TLS, relais construit pour l'occasion et
// adaptateur tydom du hub.
func demarrerTydom(equipements []modele.Equipement, log *slog.Logger) (pilotage.Passerelle, func(), error) {
	dir, err := os.MkdirTemp("", "nestor-ia-tydom")
	if err != nil {
		return nil, nil, err
	}
	relais := filepath.Join(dir, "nestor-ia-tydom-tls")
	if s, err := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", relais, "../../cmd/nestor-ia-tydom-tls").CombinedOutput(); err != nil {
		return nil, nil, fmt.Errorf("construction du relais : %w\n%s", err, s)
	}
	box, err := faux.Nouvelle(300 * time.Millisecond)
	if err != nil {
		return nil, nil, err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	s := &http.Server{Handler: box, TLSConfig: box.TLS(), ReadHeaderTimeout: 5 * time.Second, ErrorLog: slog.NewLogLogger(slog.DiscardHandler, 0)}
	go func() { _ = s.ServeTLS(l, "", "") }()
	ctl := httptest.NewServer(box.Controle())
	tydomURL = ctl.URL
	cle := secrets.Cle(bytes.Repeat([]byte{3}, secrets.TailleCle))
	acces := filepath.Join(dir, tydom.FichierAcces)
	if err := (tydom.Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: box.Empreinte()}).Ecrire(cle, acces); err != nil {
		return nil, nil, err
	}
	a := tydom.Nouveau(tydom.Options{Hote: l.Addr().(*net.TCPAddr).AddrPort(), Cle: cle, CheminAcces: acces, Relais: relais}, equipements, log)
	return a, func() {
		a.Fermer()
		ctl.Close()
		_ = s.Close()
		_ = os.RemoveAll(dir)
	}, nil
}

func lireJournalTydom() ([]faux.Appel, error) {
	res, err := clientControle.Get(tydomURL + "/controle/journal")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var j struct {
		Appels []faux.Appel `json:"appels"`
	}
	err = json.NewDecoder(res.Body).Decode(&j)
	return j.Appels, err
}

var clientControle = &http.Client{Timeout: 3 * time.Second}

func controlerTydom(t *testing.T, chemin string, ordre any) {
	t.Helper()
	b, _ := json.Marshal(ordre)
	res, err := clientControle.Post(tydomURL+"/controle"+chemin, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		corps, _ := io.ReadAll(res.Body)
		t.Fatalf("contrôle de la fausse box : %d %s", res.StatusCode, corps)
	}
}

// attendreVolet attend le volet arrêté à une position.
func attendreVolet(t *testing.T, id string, position int) {
	t.Helper()
	attendre(t, "/api/v1/equipements/"+id, func(e map[string]any) bool {
		etat := e["etat"].(map[string]any)
		return e["disponibilite"] == "disponible" && e["mouvement"] == nil && etat["position"] == float64(position) && etat["ouvert"] == (position > 0)
	})
}

// placer met le volet à une position, quel que soit l'état laissé avant.
func placer(t *testing.T, id string, position int) {
	t.Helper()
	attendreDispo(t, id, "disponible")
	if r := commander(t, id, "position", position); r.statut != http.StatusOK && r.statut != http.StatusAccepted {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreVolet(t, id, position)
}

// E02-REQ-01 à 05 et INV-6 : réponse 202 avec la cible, arrivée, 200 si le
// volet y est déjà, fermer puis ouvrir rend la position. Parité dzVents :
// Devices_Volets.lua et getLevelFromState (global_data.lua).
func TestTydomCommanderVolet(t *testing.T) {
	placer(t, voletSalon, 80)
	r := commander(t, voletSalon, "position", 40)
	if r.statut != http.StatusAccepted {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	e := r.json(t)["equipement"].(map[string]any)
	if m, _ := e["mouvement"].(map[string]any); m["cible"] != 40.0 || m["depuis"] == nil || e["etat"].(map[string]any)["position"] != 80.0 {
		t.Fatalf("volet en route : %v", e)
	}
	if j := derniereEntree(t); j["equipementId"] != voletSalon || j["capacite"] != "position" || j["resultat"] != "succes" {
		t.Fatalf("journal : %v", j)
	}
	attendreVolet(t, voletSalon, 40)
	if r := commander(t, voletSalon, "position", 40); r.statut != http.StatusOK {
		t.Fatalf("déjà en place : %d %s", r.statut, r.corps)
	}
	for _, c := range []struct {
		ouvert   bool
		position int
	}{{false, 0}, {true, 40}} {
		if r := commander(t, voletSalon, "ouvert", c.ouvert); r.statut != http.StatusAccepted {
			t.Fatalf("%d %s", r.statut, r.corps)
		}
		attendreVolet(t, voletSalon, c.position)
	}
	if r := commander(t, voletSalon, "position", 101); r.statut != http.StatusUnprocessableEntity {
		t.Fatalf("%d", r.statut)
	}
}

// E02-REQ-06 : la télécommande déplace le volet, le hub suit sans commander.
func TestTydomTelecommande(t *testing.T) {
	placer(t, voletSalon, 40)
	avant, err := lireJournalTydom()
	if err != nil {
		t.Fatal(err)
	}
	controlerTydom(t, "/volets/"+adrVoletSalon, map[string]any{"position": 70})
	attendreVolet(t, voletSalon, 70)
	apres, _ := lireJournalTydom()
	for _, a := range apres[len(avant):] {
		if a.Methode == http.MethodPut {
			t.Fatalf("commande inattendue : %+v", a)
		}
	}
}

// E02-REQ-10, 11 : le groupe ferme chaque volet et rend à chacun sa position ;
// un volet en erreur donne 207 sans bloquer l'autre.
func TestTydomGroupe(t *testing.T) {
	placer(t, voletSalon, 40)
	placer(t, voletChambre, 60)
	g := appeler(t, "GET", groupeTousVolets, nil, jetonOK).json(t)
	if p := g["etat"].(map[string]any)["position"].(map[string]any); p["mixte"] != true || p["min"] != 40.0 || p["max"] != 60.0 {
		t.Fatalf("état du groupe : %v", g["etat"])
	}
	ordre := func(valeur bool) reponse {
		return appeler(t, "POST", commandesTous, map[string]any{"capacite": "ouvert", "valeur": valeur}, jetonOK)
	}
	r := ordre(false)
	if r.statut != http.StatusAccepted {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	for id, m := range resultats(t, r) {
		if v, _ := m["mouvement"].(map[string]any); m["resultat"] != "succes" || v["cible"] != 0.0 {
			t.Errorf("%s : %v", id, m)
		}
	}
	attendreVolet(t, voletSalon, 0)
	attendreVolet(t, voletChambre, 0)
	if r := ordre(false); r.statut != http.StatusOK {
		t.Fatalf("déjà fermés : %d %s", r.statut, r.corps)
	}
	if r := ordre(true); r.statut != http.StatusAccepted {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreVolet(t, voletSalon, 40)
	attendreVolet(t, voletChambre, 60)

	controlerTydom(t, "/volets/"+adrVoletChambre, map[string]any{"erreur": 1})
	t.Cleanup(func() {
		controlerTydom(t, "/volets/"+adrVoletChambre, map[string]any{"erreur": 0})
		attendreDispo(t, voletChambre, "disponible")
	})
	attendreDispo(t, voletChambre, "injoignable")
	r = ordre(false)
	if res := resultats(t, r); r.statut != http.StatusMultiStatus || res[voletChambre]["motif"] != "injoignable" || res[voletSalon]["resultat"] != "succes" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreVolet(t, voletSalon, 0)
}

// E02-REQ-08, 14, 16 : box qui refuse, box coupée puis revenue.
func TestTydomPannes(t *testing.T) {
	placer(t, voletSalon, 40)
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("tydom", "normale"))
	t.Cleanup(func() {
		controlerTydom(t, "", map[string]any{"refuserCommandes": false, "refuserConnexions": false})
		attendreRetour(t, voletSalon)
	})
	controlerTydom(t, "", map[string]any{"refuserCommandes": true})
	if r := commander(t, voletSalon, "position", 90); r.statut != http.StatusServiceUnavailable || r.json(t)["motif"] != "injoignable" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	controlerTydom(t, "", map[string]any{"refuserCommandes": false, "refuserConnexions": true, "couper": true})
	attendreDispo(t, voletSalon, "injoignable")
	if r := commander(t, voletSalon, "position", 90); r.statut != http.StatusServiceUnavailable {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
}

// attendreRetour laisse à la reconnexion le temps de ses attentes (E02 AD-8).
func attendreRetour(t *testing.T, id string) {
	t.Helper()
	attendre(t, "/api/v1/equipements/"+id, func(e map[string]any) bool { return e["disponibilite"] == "disponible" })
}

// E02-REQ-18, 13 : l'équipement non déclaré est listé, l'accès n'apparaît
// nulle part.
func TestTydomHorsInventaire(t *testing.T) {
	attendreDispo(t, voletSalon, "disponible")
	trouve := false
	for _, x := range appeler(t, "GET", "/api/v1/equipements/hors-inventaire", nil, jetonOK).json(t)["elements"].([]any) {
		e := x.(map[string]any)
		trouve = trouve || e["protocole"] == tydom.Protocole && e["uniqueid"] == faux.AdresseInconnue
	}
	if !trouve {
		t.Fatal("équipement non déclaré absent du hors inventaire")
	}
	for _, chemin := range []string{"/api/v1/equipements", "/api/v1/alertes", "/api/v1/mesures-techniques", "/api/v1/journal?limite=500"} {
		if c := string(appeler(t, "GET", chemin, nil, jetonOK).corps); strings.Contains(c, faux.MotDePasse) || strings.Contains(c, faux.Identifiant) {
			t.Errorf("accès de la box visible dans %s", chemin)
		}
	}
}

// E02-REQ-23, 24, 31 : le thermostat est lu et suivi ; il ne se commande pas
// encore (AD-12). Parité dzVents : Tydom_heat_getTemp.lua.
func TestTydomThermostatHeatGetTempLua(t *testing.T) {
	chemin := "/api/v1/equipements/" + thermostat
	lire := func(temperature, consigne float64, regime string) {
		attendre(t, chemin, func(e map[string]any) bool {
			etat, _ := e["etat"].(map[string]any)
			return etat["temperature"] == temperature && etat["consigne"] == consigne && etat["regime"] == regime
		})
	}
	lire(19.5, 21, "normal")
	// Limites publiées aux écrans (E06 AD-54).
	attendre(t, chemin, func(e map[string]any) bool {
		return reflect.DeepEqual(e["limites"], map[string]any{
			"consigne": map[string]any{"min": 10.0, "max": 30.0, "pas": 0.5, "horsGel": 10.0},
		})
	})
	controlerTydom(t, "/thermostat", map[string]any{"temperature": 18.4, "consigne": 17, "hvacMode": "STOP"})
	lire(18.4, 17, "arret")
	controlerTydom(t, "/thermostat", map[string]any{"temperature": 19.5, "consigne": 21, "hvacMode": "NORMAL"})
	lire(19.5, 21, "normal")
	// Tydom_heat_setPoint.lua : 202 avec la demande, puis la confirmation.
	r := commander(t, thermostat, "consigne", 19.5)
	if r.statut != http.StatusAccepted || !strings.Contains(string(r.corps), `"valeur":19.5`) {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendre(t, chemin, func(e map[string]any) bool {
		etat, _ := e["etat"].(map[string]any)
		return etat["consigne"] == 19.5 && e["demande"] == nil
	})
	if r := commander(t, thermostat, "consigne", 19.5); r.statut != http.StatusOK {
		t.Errorf("déjà en place : %d %s", r.statut, r.corps)
	}
	for _, c := range []struct {
		capacite string
		valeur   any
	}{{"consigne", 9}, {"consigne", 19.3}, {"regime", "hors_gel"}, {"temperature", 20}} {
		if r := commander(t, thermostat, c.capacite, c.valeur); r.statut != http.StatusUnprocessableEntity {
			t.Errorf("%s : %d %s", c.capacite, r.statut, r.corps)
		}
	}
	if r := appeler(t, "GET", chemin, nil, ""); r.statut != http.StatusUnauthorized {
		t.Errorf("sans jeton : %d", r.statut)
	}
}
