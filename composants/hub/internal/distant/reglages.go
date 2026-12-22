package distant

import (
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
)

// amazon : autorités racines d'Amazon (RSA et ECC), pour vérifier AWS (AD-7).
//
//go:embed amazon.pem
var amazon []byte

// Reglages de la liaison, lus dans les variables NESTOR_IA_DISTANT_*.
type Reglages struct {
	URL        string
	Serveur    string // nom attendu dans le certificat d'AWS
	Certificat []byte // DER du certificat du hub
	Autorites  *x509.CertPool
}

// LireReglages renvoie nil si l'adresse est vide : accès distant inactif
// (AD-8). Une valeur présente mais illisible est refusée. autorite remplace
// les racines d'Amazon, pour les tests seulement.
func LireReglages(adresse, certificat, autorite string) (*Reglages, error) {
	if adresse == "" {
		return nil, nil
	}
	u, err := url.Parse(adresse)
	if err != nil || (u.Scheme != "ssl" && u.Scheme != "tls") || u.Hostname() == "" || u.Port() == "" {
		return nil, errors.New("NESTOR_IA_DISTANT_URL : adresse attendue sous la forme ssl://hôte:8883")
	}
	r := &Reglages{URL: adresse, Serveur: u.Hostname(), Autorites: x509.NewCertPool()}
	if r.Certificat, err = lireCertificat(certificat); err != nil {
		return nil, fmt.Errorf("NESTOR_IA_DISTANT_CERTIFICAT : %w", err)
	}
	racines := amazon
	if autorite != "" {
		if racines, err = base64.StdEncoding.DecodeString(autorite); err != nil {
			return nil, fmt.Errorf("NESTOR_IA_DISTANT_AUTORITE : %w", err)
		}
	}
	if !r.Autorites.AppendCertsFromPEM(racines) {
		return nil, errors.New("NESTOR_IA_DISTANT_AUTORITE : aucun certificat lisible")
	}
	return r, nil
}

func lireCertificat(b64 string) ([]byte, error) {
	if b64 == "" {
		return nil, errors.New("absent ; certificat PEM en base64 attendu")
	}
	brut, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, errors.New("base64 illisible")
	}
	bloc, _ := pem.Decode(brut)
	if bloc == nil || bloc.Type != "CERTIFICATE" {
		return nil, errors.New("certificat PEM attendu")
	}
	if _, err := x509.ParseCertificate(bloc.Bytes); err != nil {
		return nil, errors.New("certificat illisible")
	}
	return bloc.Bytes, nil
}
