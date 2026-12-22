package distant

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"os"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// FichierCle : clé privée de la liaison, chiffrée, dans le volume (AD-7).
const FichierCle = "distant.cle"

// Preparer crée la clé P-256 de la liaison si elle n'existe pas, puis renvoie
// la demande de certificat (CSR, PEM), qui n'est pas secrète. La relancer
// reprend la même clé : un certificat déjà signé reste valable.
func Preparer(cle secrets.Cle, chemin, hubID string) ([]byte, error) {
	privee, err := lireCle(cle, chemin)
	if errors.Is(err, os.ErrNotExist) {
		if privee, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader); err != nil {
			return nil, err
		}
		der, err := x509.MarshalECPrivateKey(privee)
		if err != nil {
			return nil, err
		}
		if err := cle.Ecrire(chemin, der); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: hubID}}, privee)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}), nil
}

func lireCle(cle secrets.Cle, chemin string) (*ecdsa.PrivateKey, error) {
	der, err := cle.Dechiffrer(chemin)
	if err != nil {
		return nil, err
	}
	privee, err := x509.ParseECPrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("clé de la liaison illisible : %w", err)
	}
	return privee, nil
}
