package main

import (
	"bytes"
	"crypto/tls"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"

	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/simulateur"
)

// reglerNAS démarre un faux NAS en HTTPS et pose les variables qui y mènent.
func reglerNAS(t *testing.T) *faux.NAS {
	t.Helper()
	nas := faux.Nouveau()
	cert, empreinte, err := faux.Certificat()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(nas)
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	cle, err := secrets.Generer()
	if err != nil {
		t.Fatal(err)
	}
	for nom, valeur := range map[string]string{
		"NESTOR_IA_SAUVEGARDE_URL":          srv.URL + "/nestor-ia",
		"NESTOR_IA_SAUVEGARDE_UTILISATEUR":  faux.Utilisateur,
		"NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE": faux.MotDePasse,
		"NESTOR_IA_SAUVEGARDE_EMPREINTE":    empreinte,
		"NESTOR_IA_CHIFFREMENT_CLE":         cle,
	} {
		t.Setenv(nom, valeur)
	}
	return nas
}

// volume : un dossier de données portant des états, et sa configuration sans
// Zigbee2MQTT.
func volume(t *testing.T) (config, donnees string) {
	t.Helper()
	donnees = t.TempDir()
	if err := os.WriteFile(filepath.Join(donnees, "etats.json"), []byte(`{"mode":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return ecrireConfiguration(t, `deconz, adresse: { uniqueid: "00:17:88:01:00:00:00:01-0b" }`), donnees
}

// E01-REQ-55 : « sauvegarde tester » puis « sauvegarde restaurer », qui
// n'écrase un volume rempli que sur demande.
func TestCommandesSauvegarde(t *testing.T) {
	reglerNAS(t)
	config, donnees := volume(t)
	var sortie bytes.Buffer
	if err := executer([]string{"sauvegarde", "tester", "--config", config, "--donnees", donnees}, &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sortie.String(), "sauvegarde envoyée et relue") {
		t.Errorf("tester : %q", sortie.String())
	}
	cible := t.TempDir()
	restaurer := []string{"sauvegarde", "restaurer", "--config", config, "--donnees", cible}
	sortie.Reset()
	if err := executer(restaurer, &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(cible, "etats.json")); err != nil || string(got) != `{"mode":{}}` {
		t.Errorf("états restaurés : %q, %v", got, err)
	}
	if !strings.Contains(sortie.String(), "réémettez les jetons") || strings.Contains(sortie.String(), "configuration différente") {
		t.Errorf("restaurer : %q", sortie.String())
	}
	if err := executer(restaurer, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "--remplacer") {
		t.Errorf("volume rempli : %v", err)
	}
	// Une configuration qui n'est plus celle de l'archive est signalée.
	restaurer[3] = configuration(t)
	sortie.Reset()
	if err := executer(append(restaurer, "--remplacer"), &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sortie.String(), "configuration différente de celle de l'image pour equipements.yaml") {
		t.Errorf("écart de configuration : %q", sortie.String())
	}
}

// E04-REQ-16 : avec des équipements Zigbee2MQTT, l'essai emporte son archive.
func TestSauvegarderLeReseauZigbee(t *testing.T) {
	reglerNAS(t)
	broker := adresseLibre(t)
	b := mochi.New(&mochi.Options{Logger: slog.New(slog.DiscardHandler)})
	_ = b.AddHook(new(auth.AllowHook), nil)
	if err := b.AddListener(listeners.NewTCP(listeners.Config{ID: "t", Address: broker})); err != nil {
		t.Fatal(err)
	}
	go func() { _ = b.Serve() }()
	t.Cleanup(func() { _ = b.Close() })
	sim, err := simulateur.Demarrer("tcp://"+broker, nil, time.Hour, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sim.Arreter)
	config, donnees := configuration(t), t.TempDir()
	if err := executer([]string{"sauvegarde", "tester", "--config", config, "--donnees", donnees, "--broker", "tcp://" + broker}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	var sortie bytes.Buffer
	if err := executer([]string{"sauvegarde", "restaurer", "--config", config, "--donnees", t.TempDir()}, &sortie, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sortie.String(), "zigbee2mqtt") {
		t.Errorf("archive Zigbee absente : %q", sortie.String())
	}
}

// E01-REQ-90, 91 : avec le dossier de deCONZ, l'essai emporte sa base ; sans
// base lisible, il dépose le reste et le dit.
func TestSauvegarderLaBaseDeconz(t *testing.T) {
	reglerNAS(t)
	config, donnees := volume(t)
	dossier, cible := t.TempDir(), t.TempDir()
	tester := []string{"sauvegarde", "tester", "--config", config, "--donnees", donnees, "--deconz-dossier", dossier}
	if err := executer(tester, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "deCONZ") {
		t.Errorf("base absente : %v", err)
	}
	base := make([]byte, 4096)
	copy(base, "SQLite format 3\x00")
	if err := os.WriteFile(filepath.Join(dossier, "zll.db"), base, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := executer(tester, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := executer([]string{"sauvegarde", "restaurer", "--config", config, "--donnees", cible}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(cible, "deconz-zll.db")); err != nil || !bytes.Equal(got, base) {
		t.Errorf("%d octets, %v", len(got), err)
	}
}

// Chaque réglage manquant ou refusé arrête la commande en le disant.
func TestCommandesSauvegardeRefusees(t *testing.T) {
	nas := reglerNAS(t)
	config, donnees := volume(t)
	args := []string{"sauvegarde", "tester", "--config", config, "--donnees", donnees}
	refuse := func(nom, attendu string, args []string) {
		t.Helper()
		if err := executer(args, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("%s : %v", nom, err)
		}
	}
	refuse("configuration absente", "yaml", []string{"sauvegarde", "tester", "--config", t.TempDir()})
	refuse("drapeau inconnu", "inconnu", []string{"sauvegarde", "restaurer", "--inconnu"})
	nas.Refuser(http.StatusForbidden)
	refuse("écriture refusée", "403", args)
	for _, c := range []struct{ variable, valeur, attendu string }{
		{"NESTOR_IA_CHIFFREMENT_CLE", "", "absente"},
		{"NESTOR_IA_CHIFFREMENT_CLE", "trop-courte", "NESTOR_IA_CHIFFREMENT_CLE"},
		{"NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE", "", "réglages du NAS absents"},
		{"NESTOR_IA_SAUVEGARDE_URL", "", "réglages du NAS absents"},
		{"NESTOR_IA_SAUVEGARDE_URL", "http://nas", "NESTOR_IA_SAUVEGARDE_URL"},
	} {
		avant := os.Getenv(c.variable)
		t.Setenv(c.variable, c.valeur)
		refuse(c.variable+"="+c.valeur, c.attendu, args)
		t.Setenv(c.variable, avant)
	}
}
