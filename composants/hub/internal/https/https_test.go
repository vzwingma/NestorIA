package https

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"log/slog"
	"math/big"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

func monter(t *testing.T, dir string, horloge *time.Time, sure *bool) *Autorite {
	t.Helper()
	a, err := Nouvelle(Options{
		Chemin: filepath.Join(dir, FichierAutorite), CheminPublic: filepath.Join(dir, FichierPublic),
		Cle: secrets.Cle(make([]byte, secrets.TailleCle)), Adresse: netip.MustParseAddr("192.168.1.83"),
		Synchronisee: func() (bool, error) { return *sure, nil }, Maintenant: func() time.Time { return *horloge },
		Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func verifier(a *Autorite, feuille *x509.Certificate, hote string, t time.Time) error {
	racines := x509.NewCertPool()
	racines.AddCert(a.cert)
	_, err := feuille.Verify(x509.VerifyOptions{Roots: racines, DNSName: hote, CurrentTime: t})
	return err
}

// E05-REQ-29 : un certificat accepté avec l'autorité, renouvelé à 30 jours de
// sa fin sans redémarrer, et l'autorité relue après un redémarrage.
func TestCertificatEtRenouvellement(t *testing.T) {
	dir, t0, sure := t.TempDir(), time.Now(), false
	horloge := t0
	a := monter(t, dir, &horloge, &sure)
	if _, err := a.Certificat(); err == nil {
		t.Fatal("autorité créée sans horloge à l'heure")
	}
	sure = true
	c, err := a.Certificat()
	if err != nil {
		t.Fatal(err)
	}
	if err := verifier(a, c.Leaf, "192.168.1.83", t0); err != nil {
		t.Fatal(err)
	}
	horloge = c.Leaf.NotAfter.Add(-31 * jour)
	if meme, _ := a.Certificat(); meme != c {
		t.Error("renouvelé trop tôt")
	}
	horloge = c.Leaf.NotAfter.Add(-29 * jour)
	neuf, err := a.Certificat()
	if err != nil || neuf == c || neuf.Leaf.NotAfter.Before(horloge.Add(dureeService-jour)) {
		t.Fatalf("non renouvelé : %v", err)
	}
	// Redémarrage, horloge pas encore à l'heure : la même autorité.
	sure = false
	b := monter(t, dir, &horloge, &sure)
	if _, err := b.Certificat(); err != nil || !b.cert.Equal(a.cert) {
		t.Fatalf("autorité non relue : %v", err)
	}
	if info, err := os.Stat(filepath.Join(dir, FichierAutorite)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("droits de la clé : %v", err)
	}
}

// AD-53 : volée, l'autorité ne permet d'imiter ni un site ni une adresse
// publique.
func TestAutoriteLimitee(t *testing.T) {
	horloge, sure := time.Now(), true
	a := monter(t, t.TempDir(), &horloge, &sure)
	if _, err := a.Certificat(); err != nil {
		t.Fatal(err)
	}
	for _, adresse := range []string{"8.8.8.8", "10.0.0.1"} {
		a.o.Adresse = netip.MustParseAddr(adresse)
		c, err := a.signerService(horloge)
		if err != nil {
			t.Fatal(err)
		}
		if verifier(a, c.Leaf, adresse, horloge) == nil {
			t.Errorf("certificat accepté pour %s", adresse)
		}
	}
	if nomAccepte(t, a, "banque.exemple", horloge) {
		t.Error("certificat accepté pour un nom de domaine")
	}
	if _, err := Nouvelle(Options{Adresse: netip.MustParseAddr("10.0.0.1")}); err == nil {
		t.Error("adresse hors réseau acceptée")
	}
}

// nomAccepte signe un certificat de site avec l'autorité et le vérifie.
func nomAccepte(t *testing.T, a *Autorite, nom string, le time.Time) bool {
	t.Helper()
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: le.Add(-time.Hour), NotAfter: le.Add(time.Hour), DNSNames: []string{nom},
	}, a.cert, &cle.PublicKey, a.cle)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return verifier(a, c, nom, le) == nil
}

func TestAutoriteIllisibleJamaisRemplacee(t *testing.T) {
	dir, horloge, sure := t.TempDir(), time.Now(), true
	if err := os.WriteFile(filepath.Join(dir, FichierAutorite), []byte("abîmé, pas chiffré du tout"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := monter(t, dir, &horloge, &sure).Certificat(); err == nil {
		t.Fatal("fichier illisible accepté")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, FichierAutorite)); string(data) != "abîmé, pas chiffré du tout" {
		t.Error("autorité remplacée")
	}
}
