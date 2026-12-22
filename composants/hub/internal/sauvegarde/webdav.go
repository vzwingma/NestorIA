package sauvegarde

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// delaiRequete borne chaque échange avec le NAS.
const delaiRequete = 5 * time.Minute

// errAbsent : le fichier demandé n'est pas sur le NAS.
var errAbsent = errors.New("absent du NAS")

// NAS : client WebDAV minimal (PUT, GET, HEAD, MOVE) d'un dossier en HTTPS.
type NAS struct {
	dossier                 *url.URL
	utilisateur, motDePasse string
	http                    *http.Client
}

// Acces au dossier WebDAV.
type Acces struct {
	URL, Utilisateur, MotDePasse string
	// Empreinte SHA-256 du certificat auto-signé ; vide : vérification normale.
	Empreinte string
}

// lireEmpreinte accepte 64 chiffres hexadécimaux, avec ou sans « : ».
func lireEmpreinte(s string) ([]byte, error) {
	b, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(s), ":", ""))
	if err != nil || (len(b) != sha256.Size && len(b) != 0) {
		return nil, errors.New("empreinte SHA-256 attendue (64 chiffres hexadécimaux)")
	}
	return b, nil
}

func empreinte(cert *x509.Certificate) string {
	s := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(s[:])
}

// Nouveau contrôle l'adresse et l'empreinte, sans joindre le NAS.
func Nouveau(a Acces) (*NAS, error) {
	u, err := url.Parse(a.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		// L'adresse n'est pas citée : elle peut porter un mot de passe.
		return nil, errors.New("NESTOR_IA_SAUVEGARDE_URL : adresse https://hôte:port/dossier attendue, sans identifiants")
	}
	pin, err := lireEmpreinte(a.Empreinte)
	if err != nil {
		return nil, fmt.Errorf("NESTOR_IA_SAUVEGARDE_EMPREINTE : %w", err)
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if len(pin) > 0 {
		// Certificat auto-signé : seul celui de l'empreinte est accepté.
		cfg.InsecureSkipVerify = true
		cfg.VerifyConnection = func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("aucun certificat présenté")
			}
			if vue := sha256.Sum256(cs.PeerCertificates[0].Raw); !bytes.Equal(vue[:], pin) {
				return fmt.Errorf("certificat inattendu, empreinte %s", empreinte(cs.PeerCertificates[0]))
			}
			return nil
		}
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = cfg
	u.Path = strings.TrimSuffix(u.Path, "/")
	return &NAS{dossier: u, utilisateur: a.Utilisateur, motDePasse: a.MotDePasse, http: &http.Client{
		Transport: transport, Timeout: delaiRequete,
		// Une redirection pourrait envoyer le mot de passe ailleurs.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (n *NAS) adresse(nom string) string { return n.dossier.JoinPath(nom).String() }

// masquer retire le mot de passe d'une erreur (AD-6).
func (n *NAS) masquer(err error) error {
	if err == nil || n.motDePasse == "" || !strings.Contains(err.Error(), n.motDePasse) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), n.motDePasse, "***"))
}

func (n *NAS) appeler(ctx context.Context, methode, nom string, corps []byte, entetes map[string]string, admis ...int) (*http.Response, error) {
	var lecteur io.Reader
	if corps != nil {
		lecteur = bytes.NewReader(corps)
	}
	r, err := http.NewRequestWithContext(ctx, methode, n.adresse(nom), lecteur)
	if err != nil {
		return nil, n.masquer(err)
	}
	r.SetBasicAuth(n.utilisateur, n.motDePasse)
	for k, v := range entetes {
		r.Header.Set(k, v)
	}
	rep, err := n.http.Do(r)
	if err != nil {
		var cert *tls.CertificateVerificationError
		if errors.As(err, &cert) && len(cert.UnverifiedCertificates) > 0 {
			return nil, fmt.Errorf("certificat du NAS non reconnu ; s'il est auto-signé, déclarez NESTOR_IA_SAUVEGARDE_EMPREINTE=%s", empreinte(cert.UnverifiedCertificates[0]))
		}
		return nil, n.masquer(err)
	}
	for _, s := range admis {
		if rep.StatusCode == s {
			return rep, nil
		}
	}
	fermer(rep)
	if rep.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%s %s : %w", methode, nom, errAbsent)
	}
	return nil, fmt.Errorf("%s %s : le NAS répond %s", methode, nom, rep.Status)
}

func fermer(r *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<16))
	_ = r.Body.Close()
}

func (n *NAS) ecrire(ctx context.Context, nom string, data []byte) error {
	r, err := n.appeler(ctx, http.MethodPut, nom, data, nil, http.StatusOK, http.StatusCreated, http.StatusNoContent)
	if err == nil {
		fermer(r)
	}
	return err
}

// lire renvoie au plus limite octets ; un fichier plus grand est une erreur.
func (n *NAS) lire(ctx context.Context, nom string, limite int64) ([]byte, error) {
	r, err := n.appeler(ctx, http.MethodGet, nom, nil, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	defer fermer(r)
	data, err := io.ReadAll(io.LimitReader(r.Body, limite+1))
	if err != nil {
		return nil, n.masquer(err)
	}
	if int64(len(data)) > limite {
		return nil, fmt.Errorf("%s : fichier de plus de %d octets", nom, limite)
	}
	return data, nil
}

func (n *NAS) renommer(ctx context.Context, de, vers string) error {
	r, err := n.appeler(ctx, "MOVE", de, nil, map[string]string{"Destination": n.adresse(vers), "Overwrite": "T"},
		http.StatusCreated, http.StatusNoContent, http.StatusOK)
	if err == nil {
		fermer(r)
	}
	return err
}

// modifieLe donne la date de dernière écriture d'un fichier.
func (n *NAS) modifieLe(ctx context.Context, nom string) (time.Time, error) {
	r, err := n.appeler(ctx, http.MethodHead, nom, nil, nil, http.StatusOK)
	if err != nil {
		return time.Time{}, err
	}
	fermer(r)
	return http.ParseTime(r.Header.Get("Last-Modified"))
}
