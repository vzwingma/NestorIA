package appareils

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const adresseTel = "aa:bb:cc:00:00:01"

// freeboxFausse : une adresse par IP, et le nombre de lectures.
type freeboxFausse struct {
	adresses map[netip.Addr]string
	lectures int
}

func (f *freeboxFausse) lire(_ context.Context, ip netip.Addr) (net.HardwareAddr, error) {
	f.lectures++
	a, ok := f.adresses[ip]
	if !ok {
		return nil, errors.New("adresse inconnue")
	}
	return net.ParseMAC(a)
}

func (b *banc) relever(id string, ip netip.Addr) {
	b.r.Relever(id, ip)
	b.r.releves.Wait()
}

// E05-REQ-80, 81 : l'empreinte seule est gardée, relue au plus une fois par
// jour ; tant qu'il n'y en a pas, au plus un essai par minute.
func TestEmpreinte(t *testing.T) {
	b := monter(t)
	ip := netip.MustParseAddr("192.168.1.20")
	f := &freeboxFausse{adresses: map[netip.Addr]string{}}
	var logs bytes.Buffer
	brancher := func() {
		b.r.o.Adresses, b.r.o.CleEmpreinte = f.lire, CleEmpreinte(secrets.Cle(make([]byte, secrets.TailleCle)))
		b.r.o.Log = slog.New(slog.NewTextHandler(&logs, nil))
	}
	brancher()
	a, _ := b.appairer()

	b.relever(a.ID, ip) // inconnue de la Freebox
	b.relever(a.ID, ip) // moins d'une minute après : aucun essai
	if f.lectures != 1 {
		t.Fatalf("lectures : %d", f.lectures)
	}
	if e, tous := b.r.Telephones([]string{"adulte"}); len(e) != 0 || tous {
		t.Fatal(e, tous)
	}
	f.adresses[ip] = strings.ToUpper(adresseTel)
	b.horloge = b.horloge.Add(time.Minute)
	b.relever(a.ID, ip)
	e, tous := b.r.Telephones([]string{"adulte"})
	if len(e) != 1 || !tous || e[0] != b.r.Empreinte(adresseTel) {
		t.Fatal(e, tous)
	}
	if _, tous := b.r.Telephones([]string{"adulte", "autre"}); tous {
		t.Error("un adulte sans téléphone")
	}
	if e, _ := b.r.Telephones([]string{"autre"}); len(e) != 0 {
		t.Error("personne sans profil comptée")
	}

	f.adresses[ip] = "aa:bb:cc:00:00:02"
	b.horloge = b.horloge.Add(jour - time.Second)
	b.relever(a.ID, ip)
	if f.lectures != 2 {
		t.Fatalf("relue avant un jour : %d", f.lectures)
	}
	b.horloge = b.horloge.Add(time.Second)
	b.relever(a.ID, ip)
	if e, _ := b.r.Telephones([]string{"adulte"}); e[0] != b.r.Empreinte("aa:bb:cc:00:00:02") {
		t.Error("adresse changée non remplacée")
	}

	data, err := os.ReadFile(filepath.Join(b.dir, Fichier))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{string(data), logs.String()} {
		if strings.Contains(strings.ToLower(s), "aa:bb:cc") || strings.Contains(strings.ToLower(s), "aabbcc") {
			t.Errorf("adresse écrite : %s", s)
		}
	}
	// Relu du disque ; expiré ou révoqué : non compté.
	cle := b.r.o.CleEmpreinte
	b.ouvrir()
	b.r.o.CleEmpreinte = []byte("autre cle")
	if e, tous := b.r.Telephones([]string{"adulte"}); len(e) != 0 || tous {
		t.Error("empreinte d'une ancienne clé comptée")
	}
	b.r.o.CleEmpreinte = cle
	if e, _ := b.r.Telephones([]string{"adulte"}); len(e) != 1 {
		t.Error("empreinte perdue")
	}
	b.r.l[0].RevoqueLe = b.horloge
	if e, _ := b.r.Telephones([]string{"adulte"}); len(e) != 0 {
		t.Error("téléphone révoqué compté")
	}
	b.r.l[0].RevoqueLe = time.Time{}
	b.horloge = b.horloge.Add(Validite + jour)
	if e, _ := b.r.Telephones([]string{"adulte"}); len(e) != 0 {
		t.Error("téléphone expiré compté")
	}
}

// E05-REQ-80 : la tablette n'est ni relevée ni comptée.
func TestEmpreinteTablette(t *testing.T) {
	b := monter(t)
	ip := netip.MustParseAddr("192.168.1.21")
	f := &freeboxFausse{adresses: map[netip.Addr]string{ip: adresseTel}}
	b.r.o.Adresses, b.r.o.CleEmpreinte = f.lire, []byte("cle")
	_, code, err := b.r.Creer(SujetTablette, "adulte")
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := b.r.Echanger(code, "", connu)
	if err != nil {
		t.Fatal(err)
	}
	b.relever(a.ID, ip)
	if e, _ := b.r.Telephones([]string{SujetTablette}); f.lectures != 0 || len(e) != 0 {
		t.Error("tablette relevée ou comptée")
	}
	// Fermé : plus aucun relevé.
	tel, _ := b.appairer()
	b.r.Fermer()
	b.relever(tel.ID, ip)
	if f.lectures != 0 {
		t.Error("relevé après la fermeture")
	}
}

// E05-REQ-83 : un courriel par personne, gardé à côté des comptes associés.
func TestCourriel(t *testing.T) {
	b := monter(t)
	note := func(sujet, c string, change bool) {
		t.Helper()
		if ok, err := b.r.NoterCourriel(sujet, c); err != nil || ok != change {
			t.Fatal(ok, err)
		}
	}
	note("adulte", "a@exemple.test", true)
	note("adulte", "a@exemple.test", false)
	note("adulte", "b@exemple.test", true)
	ticket, _, err := b.r.Ticket("adulte", "tel")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.r.Associer(ticket, "compte-1", connu); err != nil {
		t.Fatal(err)
	}
	note("autre", "c@exemple.test", true)
	b.ouvrir()
	if b.r.Courriel("adulte") != "b@exemple.test" || b.r.Courriel("autre") != "c@exemple.test" || b.r.Courriel("x") != "" {
		t.Error("courriels perdus")
	}
	if s, ok := b.r.Personne("compte-1"); !ok || s != "adulte" {
		t.Error("association perdue")
	}
	if _, ok := b.r.Personne(""); ok {
		t.Error("compte vide associé")
	}
	if data, _ := os.ReadFile(filepath.Join(b.dir, FichierComptes)); !bytes.HasPrefix(data, []byte("[")) {
		t.Errorf("format des comptes : %s", data)
	}
}
