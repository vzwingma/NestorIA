package freebox_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// E01-REQ-16 et E01-REQ-50 : contrat contre la Freebox simulée.
func TestAutorisationEtReleve(t *testing.T) {
	ctx := context.Background()
	f := faux.Nouvelle()
	f.Modifier(func(e *faux.Etat) { e.Stations["AA:BB:CC:00:00:01"] = "tel" })
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, err := freebox.Nouveau(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := c.Version(ctx); err != nil || v != "16.1" {
		t.Fatal(v, err)
	}
	b64, _ := secrets.Generer()
	cle, _ := secrets.Lire(b64)
	a := &freebox.Acces{Client: c, Cle: cle, Chemin: filepath.Join(t.TempDir(), freebox.FichierJeton)}
	if _, err := a.Lire(ctx); !errors.Is(err, freebox.ErrNonAutorisee) {
		t.Fatal("sans jeton :", err)
	}
	jeton, suivi, err := c.DemanderAutorisation(ctx, "test", "banc")
	if err != nil {
		t.Fatal(err)
	}
	if s, err := c.StatutAutorisation(ctx, suivi); err != nil || s != "granted" {
		t.Fatal(s, err)
	}
	if err := cle.Ecrire(a.Chemin, []byte(jeton)); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(a.Chemin); bytes.Contains(data, []byte(jeton)) {
		t.Fatal("jeton en clair")
	}
	r, err := a.Lire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Stations) != 1 || r.Connexion != "up" || !r.Appareils["Freebox Player POP"] {
		t.Fatalf("%+v", r)
	}
	f.Modifier(func(e *faux.Etat) { e.Revoque = true })
	_, err = a.Lire(ctx)
	if !errors.Is(err, freebox.ErrNonAutorisee) || strings.Contains(err.Error(), jeton) {
		t.Fatal("révoqué :", err)
	}
	c.Fermer(ctx)
	if e := f.Ecritures(); len(e) != 0 {
		t.Fatal("écritures :", e)
	}
}

func TestCertificats(t *testing.T) {
	if _, err := freebox.Nouveau(freebox.URLDefaut); err != nil {
		t.Fatal(err)
	}
	if _, err := freebox.Nouveau("mafreebox"); err == nil {
		t.Fatal("adresse acceptée")
	}
}

// E05-REQ-81 : l'adresse MAC de l'appareil actif qui porte l'adresse IP.
func TestAdresseMAC(t *testing.T) {
	reponse := `{"success":true,"result":[
		{"active":false,"l2ident":{"id":"AA:00:00:00:00:01","type":"mac_address"},"l3connectivities":[{"addr":"192.168.1.20","af":"ipv4","active":true}]},
		{"active":true,"l2ident":{"id":"AA:00:00:00:00:02","type":"mac_address"},"l3connectivities":[{"addr":"192.168.1.20","af":"ipv4","active":false}]},
		{"active":true,"l2ident":{"id":"AA:00:00:00:00:03","type":"mac_address"},"l3connectivities":[{"addr":"192.168.1.20","af":"ipv4","active":true}]},
		{"active":true,"l2ident":{"id":"AA:00:00:00:00:04","type":"mac_address"},"l3connectivities":[{"addr":"192.168.1.21","af":"ipv4","active":false}]},
		{"active":true,"l2ident":{"id":"x","type":"dhcp"},"l3connectivities":[{"addr":"192.168.1.22","af":"ipv4","active":true}]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "lan/browser/pub/") {
			_, _ = w.Write([]byte(reponse))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"result":{"challenge":"defi","session_token":"s"}}`))
	}))
	defer srv.Close()
	c, err := freebox.Nouveau(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	for ip, attendu := range map[string]string{"192.168.1.20": "aa:00:00:00:00:03", "192.168.1.21": "aa:00:00:00:00:04", "192.168.1.22": "", "192.168.1.23": ""} {
		mac, err := c.AdresseMAC(context.Background(), netip.MustParseAddr(ip))
		if mac.String() != attendu || (attendu == "") != errors.Is(err, freebox.ErrAdresseInconnue) {
			t.Errorf("%s : %v %v", ip, mac, err)
		}
	}
}
