package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"

	"github.com/vzwingma/NestorIA/composants/hub/internal/deconz/faux"
)

const (
	piece = "01a28e1d-9f65-79de-990e-9a89139f2dbb"
	lampe = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"
)

func TestMain(m *testing.M) {
	if os.Getenv("NESTOR_IA_TEST_PROCESSUS_HUB") == "1" {
		main()
		os.Exit(0)
	}
	enregistrerProtocoles()
	os.Exit(m.Run())
}

func adresseLibre(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func configuration(t *testing.T) string {
	t.Helper()
	return ecrireConfiguration(t, "zigbee2mqtt, adresse: { nom: lampe }")
}

func ecrireConfiguration(t *testing.T, protocoleEtAdresse string) string {
	t.Helper()
	dir := t.TempDir()
	for nom, contenu := range map[string]string{
		"pieces.yaml": "pieces:\n  - { id: " + piece + ", nom: Salon }\n",
		"equipements.yaml": "equipements:\n  - { id: " + lampe + ", nom: Lampe, pieceId: " + piece +
			", type: lumiere_switch, protocole: " + protocoleEtAdresse + " }\n",
		"groupes.yaml":   "groupes: []\n",
		"mesures.yaml":   "mesures: []\n",
		"energie.yaml":   "tarifs: []\n",
		"phases.yaml":    phasesTest(t),
		"scenarios.yaml": "scenarios: []\n",
		"profils.yaml":   "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: essai, couleur: bleu, role: administrateur}\n",
		"supervision.yaml": "zigbee: { pileFaiblePct: 20, lienFaibleLqi: 100, silenceClimatHeures: 24, silenceOuvertureHeures: 168, lumiereHorsReseauHeures: 24 }\n" +
			"raspberryPi: { memoirePct: 90, processeurPct: 90, temperatureC: 75, disquePct: 85 }\nsauvegarde: { heureUtc: \"03:00\" }\nouvertures: []\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, nom), []byte(contenu), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func phasesTest(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../../../config/phases.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// E03-REQ-12 : une position illisible ou hors de la métropole fait refuser le
// démarrage, en nommant la variable et sans citer la valeur.
func TestPositionInvalide(t *testing.T) {
	for _, v := range []string{"ailleurs", "47.7", "2.3;48.9", "2.3,NaN", "2.3,52.0", "12.5,48.9", "48.9,2.3"} {
		t.Setenv("NESTOR_IA_POS_LONG_LAT", v)
		err := executer([]string{"serve", "--config", configuration(t), "--donnees", t.TempDir()}, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "NESTOR_IA_POS_LONG_LAT") || strings.Contains(err.Error(), v) {
			t.Errorf("%q : %v", v, err)
		}
	}
}

func TestDemarrageDeconzSansMQTT(t *testing.T) {
	const cle = "cle-demarrage-test"
	fd := faux.Nouveau(cle, nil)
	gw := httptest.NewServer(fd)
	t.Cleanup(gw.Close)
	fd.DefinirPortWebSocket(gw.Listener.Addr().(*net.TCPAddr).Port)
	config := ecrireConfiguration(t, `deconz, adresse: { uniqueid: "00:17:88:01:00:00:00:01-0b" }`)
	attendreLampe(t, config, "deconz", "disponible", []string{"NESTOR_IA_DECONZ_CLE=" + cle}, "--broker", "://invalide", "--deconz-url", gw.URL)
}

// E04-REQ-04 : broker absent, le hub démarre et répond ; seuls les équipements
// Zigbee2MQTT sont injoignables.
func TestDemarrageSansBroker(t *testing.T) {
	attendreLampe(t, configuration(t), "zigbee2mqtt", "injoignable", nil, "--broker", "tcp://"+adresseLibre(t))
}

// attendreLampe démarre le hub dans un processus et attend que l'API donne la
// lampe avec ce protocole et cette disponibilité.
func attendreLampe(t *testing.T, config, protocole, disponibilite string, environnement []string, options ...string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("permissions POSIX de la clé des jetons nécessaires ; le hub tourne sous Linux")
	}
	donnees, ecoute := t.TempDir(), adresseLibre(t)
	var jeton bytes.Buffer
	if err := executer([]string{"cle", "generer", "--donnees", donnees}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := executer([]string{"jeton", "emettre", "--donnees", donnees, "--sujet", "s", "--appareil", "a"}, &jeton, io.Discard); err != nil {
		t.Fatal(err)
	}
	ctx, annuler := context.WithTimeout(t.Context(), 10*time.Second)
	defer annuler()
	cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"serve", "--config", config, "--donnees", donnees, "--ecoute", ecoute}, options...)...)
	cmd.Env = append(append(os.Environ(), "NESTOR_IA_TEST_PROCESSUS_HUB=1"), environnement...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	arret := make(chan struct{})
	var erreurProcessus error
	go func() {
		erreurProcessus = cmd.Wait()
		close(arret)
	}()
	t.Cleanup(func() {
		annuler()
		<-arret
	})
	client := &http.Client{Timeout: time.Second}
	for {
		select {
		case <-arret:
			t.Fatalf("démarrage du hub : %v\n%s", erreurProcessus, stderr.String())
		case <-ctx.Done():
			t.Fatal("lampe jamais dans l'état attendu")
		case <-time.After(25 * time.Millisecond):
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ecoute+"/api/v1/equipements/"+lampe, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(jeton.String()))
		r, err := client.Do(req)
		if err != nil {
			continue
		}
		var e struct {
			ID, Protocole, Disponibilite string
		}
		err = json.NewDecoder(r.Body).Decode(&e)
		r.Body.Close()
		if r.StatusCode == http.StatusOK && err == nil && e.ID == lampe && e.Protocole == protocole && e.Disponibilite == disponibilite {
			return
		}
	}
}

// E01-REQ-57, AD-11 : SIGTERM pendant une commande. Elle aboutit, son résultat
// est au journal et le hub sort sans erreur.
func TestArretPendantUneCommande(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows ne sait pas envoyer SIGTERM ; le hub tourne sous Linux")
	}
	broker := adresseLibre(t)
	b := mochi.New(&mochi.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	_ = b.AddHook(new(auth.AllowHook), nil)
	if err := b.AddListener(listeners.NewTCP(listeners.Config{ID: "t", Address: broker})); err != nil {
		t.Fatal(err)
	}
	go func() { _ = b.Serve() }()
	defer b.Close()
	c := mqtt.NewClient(mqtt.NewClientOptions().AddBroker("tcp://" + broker).SetClientID("lampe"))
	if tok := c.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		t.Fatal(tok.Error())
	}
	defer c.Disconnect(50)
	recue := make(chan struct{}, 1)
	c.Subscribe("zigbee2mqtt/lampe/set", 0, func(mqtt.Client, mqtt.Message) { recue <- struct{}{} }).Wait()
	c.Publish("zigbee2mqtt/lampe/availability", 0, true, "online").Wait()

	donnees, ecoute := t.TempDir(), adresseLibre(t)
	args := []string{"--config", configuration(t), "--donnees", donnees, "--broker", "tcp://" + broker, "--ecoute", ecoute, "--delai-accuse", "5s"}
	arret := make(chan error, 1)
	go func() { arret <- executer(append([]string{"serve"}, args...), io.Discard, io.Discard) }()

	var jeton bytes.Buffer
	appeler := func(methode, chemin, corps string) (int, string) {
		req, _ := http.NewRequest(methode, "http://"+ecoute+chemin, strings.NewReader(corps))
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(jeton.String()))
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err.Error()
		}
		defer r.Body.Close()
		texte, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(texte)
	}
	pret := false
	for fin := time.Now().Add(10 * time.Second); !pret && time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		if jeton.Len() == 0 {
			_ = executer([]string{"jeton", "emettre", "--donnees", donnees, "--sujet", "s", "--appareil", "a"}, &jeton, io.Discard)
			continue
		}
		_, corps := appeler("GET", "/api/v1/equipements/"+lampe, "")
		pret = strings.Contains(corps, `"disponible"`)
	}
	if !pret {
		t.Fatal("hub non démarré")
	}

	type resultat struct {
		statut int
		corps  string
	}
	reponse := make(chan resultat, 1)
	go func() {
		s, corps := appeler("POST", "/api/v1/equipements/"+lampe+"/commandes", `{"capacite":"marche","valeur":true}`)
		reponse <- resultat{s, corps}
	}()
	select {
	case <-recue:
	case <-time.After(5 * time.Second):
		t.Fatal("commande non publiée")
	}
	moi, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := moi.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-arret:
		t.Fatalf("hub arrêté avant la fin de la commande : %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	c.Publish("zigbee2mqtt/lampe", 0, false, `{"state":"ON"}`)
	if r := <-reponse; r.statut != 200 {
		t.Fatalf("réponse %d %s", r.statut, r.corps)
	}
	select {
	case err := <-arret:
		if err != nil {
			t.Fatalf("arrêt : %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le hub ne s'arrête pas")
	}
	texte, _ := os.ReadFile(filepath.Join(donnees, fichierJournal))
	if !strings.Contains(string(texte), lampe) || !strings.Contains(string(texte), `"resultat":"succes"`) {
		t.Fatalf("résultat absent du journal : %s", texte)
	}
}

// E01-REQ-67 : le démarrage est refusé et la variable nommée.
func TestDelaiAccuseInvalide(t *testing.T) {
	for _, v := range []string{"2", "0s", "-1s", "15s", "20s"} {
		t.Setenv("NESTOR_IA_DELAI_ACCUSE", v)
		err := executer([]string{"serve", "--config", t.TempDir()}, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "NESTOR_IA_DELAI_ACCUSE") {
			t.Errorf("%q : %v", v, err)
		}
	}
	for _, v := range []string{"2s", "14.9s"} {
		t.Setenv("NESTOR_IA_DELAI_ACCUSE", v)
		if _, o := drapeaux("serve", io.Discard); o.verifierDelai() != nil {
			t.Errorf("%q refusé : %v", v, o.verifierDelai())
		}
	}
}

// E01-REQ-76 : l'aide de chaque sous-commande s'affiche sans erreur.
func TestAide(t *testing.T) {
	for sc, attendu := range map[string]string{
		"serve": "-donnees", "config verifier": "-donnees", "cle generer": "-donnees", "jeton emettre": "-donnees",
		"id": "Usage of id", "version": "Usage of version",
	} {
		var aide bytes.Buffer
		if err := executer(append(strings.Fields(sc), "-h"), io.Discard, &aide); err != nil || !strings.Contains(aide.String(), attendu) {
			t.Errorf("%s -h : %v, %q", sc, err, aide.String())
		}
	}
}

// Revue de la story 1.1 : sous-commandes, dont E01-REQ-68 (validité négative).
func TestSousCommandes(t *testing.T) {
	donnees := t.TempDir()
	jeton := []string{"jeton", "emettre", "--donnees", donnees, "--sujet", "s", "--appareil", "a"}
	for _, c := range []struct {
		nom     string
		args    []string
		sortie  string
		reussit bool
	}{
		{"sans argument", nil, "", false},
		{"inconnue", []string{"danser"}, "", false},
		{"version", []string{"version"}, version, true},
		{"id", []string{"id"}, "-7", true},
		{"config valide", []string{"config", "verifier", "--config", configuration(t)}, "1 pièces, 1 équipements", true},
		{"config absente", []string{"config", "verifier", "--config", donnees}, "", false},
		{"jeton sans clé", jeton, "", false},
		{"clé", []string{"cle", "generer", "--donnees", donnees}, "kid", true},
		{"clé existante", []string{"cle", "generer", "--donnees", donnees}, "", false},
		{"jeton", jeton, ".", true},
		{"jeton négatif", append(jeton, "--validite", "-1h"), "", false},
	} {
		var sortie bytes.Buffer
		err := executer(c.args, &sortie, io.Discard)
		if (err == nil) != c.reussit || !strings.Contains(sortie.String(), c.sortie) {
			t.Errorf("%s : %v, sortie %q", c.nom, err, sortie.String())
		}
	}
}
