// Package https tient l'autorité de certification propre à la maison et le
// certificat de service de l'API (E05 AD-53).
package https

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math/big"
	"net"
	"net/netip"
	"os"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const (
	// FichierAutorite : clé et certificat de l'autorité, chiffrés ; sauvegardé.
	FichierAutorite = "autorite.cle"
	// FichierPublic : certificat de l'autorité, public, à embarquer dans l'APK.
	FichierPublic = "autorite.pem"

	dureeAutorite = 3650 * jour
	dureeService  = 365 * jour
	// renouveler le certificat de service à ce reste.
	renouveler = 30 * jour
	jour       = 24 * time.Hour
)

// Reseau : seules adresses pour lesquelles l'autorité peut signer. Volée, elle
// ne permet pas d'imiter un site d'internet.
var Reseau = netip.MustParsePrefix("192.168.0.0/16")

// domaineReserve : sans contrainte de nom de domaine, une autorité limitée en
// adresses signerait n'importe quel site. Ce domaine n'existe pas (RFC 2606).
const domaineReserve = "nestor-ia.invalid"

// Options de l'autorité.
type Options struct {
	// Chemin chiffré et CheminPublic du certificat.
	Chemin, CheminPublic string
	Cle                  secrets.Cle
	// Adresse du hub sur le Wi-Fi.
	Adresse      netip.Addr
	Synchronisee func() (bool, error)
	Maintenant   func() time.Time // time.Now par défaut
	Log          *slog.Logger
}

// Autorite de la maison et son certificat de service, gardé en mémoire.
type Autorite struct {
	o       Options
	mu      sync.Mutex
	cert    *x509.Certificate
	cle     *ecdsa.PrivateKey
	service *tls.Certificate
}

// Nouvelle autorité : elle est lue ou créée au premier besoin.
func Nouvelle(o Options) (*Autorite, error) {
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	if !Reseau.Contains(o.Adresse) {
		return nil, fmt.Errorf("adresse %s hors de %s", o.Adresse, Reseau)
	}
	return &Autorite{o: o}, nil
}

// Configuration TLS du serveur.
func (a *Autorite) Configuration() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return a.Certificat()
		},
	}
}

// Certificat de service en cours, refait à 30 jours de sa fin.
func (a *Autorite) Certificat() (*tls.Certificate, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.charger(); err != nil {
		return nil, err
	}
	t := a.o.Maintenant()
	if s := a.service; s != nil && !t.Before(s.Leaf.NotBefore) && s.Leaf.NotAfter.Sub(t) > renouveler {
		return s, nil
	}
	s, err := a.signerService(t)
	if err != nil {
		return nil, err
	}
	a.service = s
	a.o.Log.Info("certificat HTTPS émis", "adresse", a.o.Adresse.String(), "fin", s.Leaf.NotAfter.Format(time.DateOnly))
	return s, nil
}

// charger lit l'autorité, ou la crée quand l'horloge est à l'heure. Un fichier
// illisible n'est jamais remplacé : l'APK ne reconnaîtrait plus le hub.
func (a *Autorite) charger() error {
	if a.cert != nil {
		return nil
	}
	clair, err := a.o.Cle.Dechiffrer(a.o.Chemin)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return a.creer()
	case err != nil:
		return fmt.Errorf("%s : %w", a.o.Chemin, err)
	}
	bCle, reste := pem.Decode(clair)
	bCert, _ := pem.Decode(reste)
	if bCle == nil || bCert == nil {
		return fmt.Errorf("%s : clé et certificat attendus", a.o.Chemin)
	}
	cle, err := x509.ParseECPrivateKey(bCle.Bytes)
	if err != nil {
		return err
	}
	cert, err := x509.ParseCertificate(bCert.Bytes)
	if err != nil {
		return err
	}
	a.cert, a.cle = cert, cle
	a.publier(false)
	return nil
}

func (a *Autorite) creer() error {
	if ok, err := a.o.Synchronisee(); err != nil || !ok {
		return errors.New("horloge non synchronisée : autorité pas encore créée")
	}
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serie, err := numeroDeSerie()
	if err != nil {
		return err
	}
	t := a.o.Maintenant()
	modele := &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: "Autorité NestorIA"},
		NotBefore: t.Add(-jour), NotAfter: t.Add(dureeAutorite),
		IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true,
		KeyUsage:                    x509.KeyUsageCertSign,
		PermittedDNSDomainsCritical: true,
		PermittedDNSDomains:         []string{domaineReserve},
		PermittedIPRanges:           []*net.IPNet{{IP: Reseau.Addr().AsSlice(), Mask: net.CIDRMask(Reseau.Bits(), 32)}},
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, modele, &cle.PublicKey, cle)
	if err != nil {
		return err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return err
	}
	derCle, err := x509.MarshalECPrivateKey(cle)
	if err != nil {
		return err
	}
	clair := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: derCle})
	clair = append(clair, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	if err := a.o.Cle.Ecrire(a.o.Chemin, clair); err != nil {
		return err
	}
	a.cert, a.cle = cert, cle
	a.publier(true)
	return nil
}

// publier écrit le certificat public ; à la création, il va aussi dans les logs,
// d'où il se copie vers la variable GitHub NESTOR_IA_AUTORITE.
func (a *Autorite) publier(creee bool) {
	public := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: a.cert.Raw})
	if err := secrets.EcrireAtomique(a.o.CheminPublic, public); err != nil {
		a.o.Log.Error("certificat de l'autorité non écrit", "erreur", err)
	} else if err := os.Chmod(a.o.CheminPublic, 0o644); err != nil {
		a.o.Log.Warn("droits du certificat de l'autorité", "erreur", err)
	}
	if creee {
		a.o.Log.Info("autorité HTTPS créée ; certificat public à copier dans NESTOR_IA_AUTORITE :\n" + string(public))
	}
}

func (a *Autorite) signerService(t time.Time) (*tls.Certificate, error) {
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serie, err := numeroDeSerie()
	if err != nil {
		return nil, err
	}
	fin := t.Add(dureeService)
	if fin.After(a.cert.NotAfter) {
		fin = a.cert.NotAfter
	}
	modele := &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: "Hub NestorIA"},
		NotBefore: t.Add(-jour), NotAfter: fin,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{a.o.Adresse.AsSlice()},
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, a.cert, &cle.PublicKey, a.cle)
	if err != nil {
		return nil, err
	}
	feuille, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: cle, Leaf: feuille}, nil
}

func numeroDeSerie() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}

// Surveiller prépare le certificat dès que possible, puis le renouvelle à temps,
// jusqu'à l'annulation de ctx.
func (a *Autorite) Surveiller(ctx context.Context, periode time.Duration) {
	tic := time.NewTicker(periode)
	defer tic.Stop()
	signale := ""
	for {
		// Une seule ligne par cause : l'attente de l'heure peut durer.
		if _, err := a.Certificat(); err != nil && err.Error() != signale {
			signale = err.Error()
			a.o.Log.Warn("HTTPS pas encore prêt", "erreur", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tic.C:
		}
	}
}
