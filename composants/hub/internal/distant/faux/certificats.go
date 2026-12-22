package faux

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"time"
)

// Autorite joue l'autorité d'Amazon pour les tests : clés créées à chaque
// lancement, jamais versionnées.
type Autorite struct {
	cert *x509.Certificate
	cle  *ecdsa.PrivateKey
	PEM  []byte
}

// NouvelleAutorite crée une autorité valable un jour.
func NouvelleAutorite() (*Autorite, error) {
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	m := modele("faux AWS")
	m.IsCA, m.BasicConstraintsValid, m.KeyUsage = true, true, x509.KeyUsageCertSign
	der, err := x509.CreateCertificate(rand.Reader, m, m, &cle.PublicKey, cle)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &Autorite{cert: cert, cle: cle, PEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}, nil
}

func modele(nom string) *x509.Certificate {
	serie, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		serie = big.NewInt(time.Now().UnixNano())
	}
	return &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: nom},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
	}
}

// Serveur crée le certificat présenté par le faux AWS pour ces noms.
func (a *Autorite) Serveur(noms ...string) (tls.Certificate, error) {
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	m := modele(noms[0])
	m.DNSNames, m.ExtKeyUsage, m.KeyUsage = noms, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, x509.KeyUsageDigitalSignature
	der, err := x509.CreateCertificate(rand.Reader, m, a.cert, &cle.PublicKey, a.cle)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: cle}, nil
}

// Signer signe la demande de certificat d'un hub, comme AWS.
func (a *Autorite) Signer(demande []byte) ([]byte, error) {
	bloc, _ := pem.Decode(demande)
	if bloc == nil {
		return nil, errors.New("demande de certificat PEM attendue")
	}
	csr, err := x509.ParseCertificateRequest(bloc.Bytes)
	if err != nil {
		return nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, err
	}
	m := modele(csr.Subject.CommonName)
	m.ExtKeyUsage, m.KeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, x509.KeyUsageDigitalSignature
	der, err := x509.CreateCertificate(rand.Reader, m, a.cert, csr.PublicKey, a.cle)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}

// Cle renvoie la clé privée de l'autorité en PEM, pour la pile de tests.
func (a *Autorite) Cle() ([]byte, error) {
	der, err := x509.MarshalECPrivateKey(a.cle)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil
}

// ChargerAutorite reprend une autorité de test écrite sur le disque.
func ChargerAutorite(certificat, cle []byte) (*Autorite, error) {
	paire, err := tls.X509KeyPair(certificat, cle)
	if err != nil {
		return nil, err
	}
	privee, ok := paire.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("clé ECDSA attendue")
	}
	cert, err := x509.ParseCertificate(paire.Certificate[0])
	if err != nil {
		return nil, err
	}
	return &Autorite{cert: cert, cle: privee, PEM: certificat}, nil
}
