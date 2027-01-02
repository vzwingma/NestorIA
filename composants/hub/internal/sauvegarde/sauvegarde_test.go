package sauvegarde

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/sauvegarde/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

var muet = slog.New(slog.NewTextHandler(io.Discard, nil))

type banc struct {
	nas       *faux.NAS
	adresse   string
	empreinte string
	cle       secrets.Cle
	donnees   string
	registre  *alertes.Registre
	depot     *etats.Depot
}

func nouveauBanc(t *testing.T) *banc {
	t.Helper()
	b := &banc{nas: faux.Nouveau(), donnees: t.TempDir(), registre: alertes.Nouveau(nil)}
	cert, empreinte, err := faux.Certificat()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(b.nas)
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.Config.ErrorLog = slog.NewLogLogger(muet.Handler(), slog.LevelError)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	b.adresse, b.empreinte = srv.URL+"/nestor-ia", empreinte
	b64, err := secrets.Generer()
	if err != nil {
		t.Fatal(err)
	}
	if b.cle, err = secrets.Lire(b64); err != nil {
		t.Fatal(err)
	}
	b.depot = etats.Ouvrir("", muet)
	for nom, contenu := range map[string]string{"etats.json": `{"mode":{}}`, "journal.jsonl": "{}\n", "freebox.jeton": "chiffre", "tydom.acces": "chiffre", "cle-jetons.pem": "SECRET"} {
		if err := os.WriteFile(filepath.Join(b.donnees, nom), []byte(contenu), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func (b *banc) client(t *testing.T, a Acces) *NAS {
	t.Helper()
	n, err := Nouveau(a)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (b *banc) acces() Acces {
	return Acces{URL: b.adresse, Utilisateur: faux.Utilisateur, MotDePasse: faux.MotDePasse, Empreinte: b.empreinte}
}

func (b *banc) sauvegarde(t *testing.T) *Sauvegarde {
	t.Helper()
	return Creer(b.options(t))
}

func (b *banc) options(t *testing.T) Options {
	t.Helper()
	return Options{NAS: b.client(t, b.acces()), Cle: b.cle, Donnees: b.donnees, Config: map[string]string{"pieces.yaml": "pieces: []\n"},
		Heure: time.Hour, Alertes: b.registre, Depot: b.depot, Log: muet}
}

func (b *banc) noms() []string {
	out := []string{}
	for n := range b.nas.Fichiers() {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

func (b *banc) enAlerte() bool { return len(b.registre.Lister(alertes.Ouverte, 10)) == 1 }

// Mardi 22/12/2026.
var t0 = time.Date(2026, 12, 22, 0, 30, 0, 0, time.UTC)

// E01-REQ-55 : archive du jour et du mois, chiffrée, sans la clé des jetons ;
// rien de neuf avant l'échéance suivante.
func TestSauvegardeQuotidienne(t *testing.T) {
	b := nouveauBanc(t)
	s := b.sauvegarde(t)
	s.Controler(context.Background(), t0)
	if got, want := b.noms(), []string{"nestor-ia-mardi.sauvegarde", "nestor-ia-mois-12.sauvegarde"}; !slices.Equal(got, want) {
		t.Fatalf("%v", got)
	}
	data := b.nas.Fichiers()["nestor-ia-mardi.sauvegarde"]
	if strings.Contains(string(data), "pieces") {
		t.Fatal("archive en clair")
	}
	f, err := extraire(b.cle, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 5 || string(f["tydom.acces"]) != "chiffre" || string(f["config/pieces.yaml"]) != "pieces: []\n" || string(f["freebox.jeton"]) != "chiffre" || f["cle-jetons.pem"] != nil {
		t.Fatalf("contenu %v", f)
	}
	b.nas.Refuser(http.StatusInsufficientStorage)
	s.Controler(context.Background(), t0.Add(20*time.Minute))
	if !s.Derniere().Equal(t0) {
		t.Fatalf("dernière %v", s.Derniere())
	}
	b.nas.Refuser(0)
	// Après l'échéance de 1 h : une nouvelle archive ; la date survit au redémarrage.
	s.Controler(context.Background(), t0.Add(2*time.Hour))
	if !b.sauvegarde(t).Derniere().Equal(t0.Add(2 * time.Hour)) {
		t.Fatal("réussite non conservée")
	}
}

// E01-REQ-77 : écriture refusée 48 h, alerte ; résolue à la réussite ; un
// essai par heure au plus.
func TestSauvegardeEnEchec(t *testing.T) {
	b := nouveauBanc(t)
	b.nas.Refuser(http.StatusForbidden)
	s := b.sauvegarde(t)
	s.Controler(context.Background(), t0)
	s.Controler(context.Background(), t0.Add(48*time.Hour-time.Minute))
	if b.enAlerte() {
		t.Fatal("alerte avant 48 h")
	}
	s.Controler(context.Background(), t0.Add(48*time.Hour))
	if !b.enAlerte() {
		t.Fatal("aucune alerte à 48 h")
	}
	b.nas.Refuser(0)
	s.Controler(context.Background(), t0.Add(48*time.Hour+30*time.Minute))
	if len(b.noms()) != 0 {
		t.Fatalf("nouvel essai avant une heure : %v", b.noms())
	}
	s.Controler(context.Background(), t0.Add(50*time.Hour))
	if b.enAlerte() || len(b.noms()) == 0 {
		t.Fatalf("alerte non résolue, %v", b.noms())
	}
}

// E04-REQ-16 : l'archive de Zigbee2MQTT est sauvegardée et restaurée. Sans
// elle, le reste est déposé et l'alerte s'ouvre, jusqu'à une archive complète.
func TestSauvegardeZigbee(t *testing.T) {
	b := nouveauBanc(t)
	erreur := errors.New("muet")
	opts := b.options(t)
	opts.Zigbee = func(context.Context) ([]byte, error) { return []byte("zip"), erreur }
	// Reste d'une restauration : jamais repris du volume.
	if err := os.WriteFile(filepath.Join(b.donnees, fichierZigbee), []byte("ancien"), 0o600); err != nil {
		t.Fatal(err)
	}
	contenu := func() map[string][]byte {
		f, err := extraire(b.cle, b.nas.Fichiers()["nestor-ia-mardi.sauvegarde"])
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	s := Creer(opts)
	s.Controler(context.Background(), t0)
	if f := contenu(); !b.enAlerte() || f[fichierZigbee] != nil || f["etats.json"] == nil {
		t.Fatalf("alerte %v, contenu %v", b.enAlerte(), f)
	}
	if !slices.Equal(b.noms(), []string{"nestor-ia-mardi.sauvegarde"}) {
		t.Fatalf("archive du mois sans réseau Zigbee : %v", b.noms())
	}
	erreur = nil
	s.Controler(context.Background(), t0.Add(30*time.Minute))
	// Hub redémarré, puis essai refusé par le NAS : l'alerte reste ouverte.
	s = Creer(opts)
	b.nas.Refuser(http.StatusForbidden)
	s.Controler(context.Background(), t0.Add(time.Hour))
	b.nas.Refuser(0)
	if !b.enAlerte() {
		t.Fatal("alerte résolue sans archive complète")
	}
	s.Controler(context.Background(), t0.Add(2*time.Hour))
	if f := contenu(); b.enAlerte() || string(f[fichierZigbee]) != "zip" {
		t.Fatalf("alerte %v, contenu %v", b.enAlerte(), f)
	}
	vide := t.TempDir()
	if _, err := Restaurer(context.Background(), opts.NAS, b.cle, vide, opts.Config, false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(vide, fichierZigbee)); err != nil || string(data) != "zip" {
		t.Fatal(string(data), err)
	}
	// Le lendemain, sauvegarde incomplète : le réseau vient de la veille.
	erreur = errors.New("muet")
	b.nas.Dater(func() time.Time { return time.Now().Add(24 * time.Hour) })
	s.Controler(context.Background(), t0.Add(26*time.Hour))
	bilan, err := Restaurer(context.Background(), opts.NAS, b.cle, t.TempDir(), opts.Config, false)
	if err != nil || bilan.Archive != "nestor-ia-mercredi.sauvegarde" || bilan.Anciens[fichierZigbee] == "" || !slices.Contains(bilan.Fichiers, fichierZigbee) {
		t.Fatalf("%+v, %v", bilan, err)
	}
}

// E01-REQ-90, 91 : la base de deCONZ est sauvegardée et restaurée. Illisible,
// le reste est déposé et l'alerte le dit ; à la restauration, elle vient alors
// de la dernière archive qui l'a.
func TestSauvegardeDeconz(t *testing.T) {
	b := nouveauBanc(t)
	var erreur error
	opts := b.options(t)
	opts.Deconz = func(context.Context) ([]byte, error) { return []byte("base"), erreur }
	b.nas.Dater(func() time.Time { return t0 })
	s := Creer(opts)
	s.Controler(context.Background(), t0)
	if b.enAlerte() || len(b.noms()) != 2 {
		t.Fatalf("alerte %v, %v", b.enAlerte(), b.noms())
	}
	erreur = errors.New("occupée")
	b.nas.Dater(func() time.Time { return t0.Add(24 * time.Hour) })
	s.Controler(context.Background(), t0.Add(24*time.Hour))
	if a := b.registre.Lister(alertes.Ouverte, 10); len(a) != 1 || !strings.Contains(a[0].Message, "deCONZ") {
		t.Fatalf("alertes %+v", a)
	}
	vide := t.TempDir()
	bilan, err := Restaurer(context.Background(), opts.NAS, b.cle, vide, opts.Config, false)
	if err != nil || bilan.Archive != "nestor-ia-mercredi.sauvegarde" || !strings.HasPrefix(bilan.Anciens[fichierDeconz], "nestor-ia-m") {
		t.Fatalf("%+v, %v", bilan, err)
	}
	if data, err := os.ReadFile(filepath.Join(vide, fichierDeconz)); err != nil || string(data) != "base" {
		t.Fatal(string(data), err)
	}
	erreur = nil
	s.Controler(context.Background(), t0.Add(26*time.Hour))
	if b.enAlerte() {
		t.Fatal("alerte non résolue par une sauvegarde complète")
	}
}

// Sans réglages, rien n'est envoyé et l'alerte s'ouvre après 48 h.
func TestSauvegardeSansReglages(t *testing.T) {
	r := alertes.Nouveau(nil)
	s := Creer(Options{Alertes: r, Depot: etats.Ouvrir("", muet), Log: muet})
	s.Controler(context.Background(), t0)
	s.Controler(context.Background(), t0.Add(49*time.Hour))
	if len(r.Lister(alertes.Ouverte, 2)) != 1 || s.Envoyer(context.Background(), t0) == nil {
		t.Fatal("alerte et erreur attendues")
	}
}

func TestRestauration(t *testing.T) {
	b := nouveauBanc(t)
	n := b.client(t, b.acces())
	if _, err := Restaurer(context.Background(), n, b.cle, t.TempDir(), nil, false); err == nil || !strings.Contains(err.Error(), "aucune archive") {
		t.Fatal(err)
	}
	s := b.sauvegarde(t)
	b.nas.Dater(func() time.Time { return t0 })
	s.Controler(context.Background(), t0)
	if err := os.WriteFile(filepath.Join(b.donnees, "etats.json"), []byte("plus récent"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.nas.Dater(func() time.Time { return t0.Add(24 * time.Hour) })
	s.Controler(context.Background(), t0.Add(24*time.Hour))

	if _, err := Restaurer(context.Background(), n, b.cle, b.donnees, nil, false); err == nil || !strings.Contains(err.Error(), "--remplacer") {
		t.Fatalf("volume rempli écrasé : %v", err)
	}
	vide := t.TempDir()
	bilan, err := Restaurer(context.Background(), n, b.cle, vide, map[string]string{"pieces.yaml": "autre"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if bilan.Archive != "nestor-ia-mercredi.sauvegarde" || len(bilan.Fichiers) != 4 || !slices.Equal(bilan.Ecarts, []string{"pieces.yaml"}) {
		t.Fatalf("%+v", bilan)
	}
	if data, err := os.ReadFile(filepath.Join(vide, "etats.json")); err != nil || string(data) != "plus récent" {
		t.Fatal(string(data), err)
	}
	if _, err := os.Stat(filepath.Join(vide, "cle-jetons.pem")); err == nil {
		t.Fatal("clé des jetons restaurée")
	}
	autre, err := secrets.Lire("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Restaurer(context.Background(), n, autre, t.TempDir(), nil, false); err == nil {
		t.Fatal("archive lue avec une autre clé")
	}
}

// Certificat auto-signé : refusé sans empreinte (qui est alors affichée) ou
// avec une autre ; le mot de passe n'apparaît dans aucune erreur.
func TestCertificatEtReglages(t *testing.T) {
	b := nouveauBanc(t)
	for _, pin := range []string{"", strings.Repeat("00", 32)} {
		a := b.acces()
		a.Empreinte = pin
		err := b.client(t, a).ecrire(context.Background(), "x", []byte("x"))
		if err == nil || !strings.Contains(err.Error(), b.empreinte) || strings.Contains(err.Error(), faux.MotDePasse) {
			t.Errorf("empreinte %q : %v", pin, err)
		}
	}
	if len(b.noms()) != 0 {
		t.Fatalf("écrit sans certificat reconnu : %v", b.noms())
	}
	for _, a := range []Acces{{URL: "http://nas/dossier"}, {URL: "https://u:secret@nas/d"}, {URL: "https://nas/d", Empreinte: "abc"}} {
		if _, err := Nouveau(a); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%+v : %v", a, err)
		}
	}
}
