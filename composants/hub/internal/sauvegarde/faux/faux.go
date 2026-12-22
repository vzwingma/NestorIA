// Package faux simule le dossier WebDAV du NAS pour les tests (AD-9) : PUT,
// GET, HEAD, MOVE, authentification de base, en mémoire.
package faux

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Identifiants acceptés par défaut.
const (
	Utilisateur = "nestor-ia"
	MotDePasse  = "essai"
)

type fichier struct {
	data []byte
	le   time.Time
}

// NAS simulé.
type NAS struct {
	mu       sync.Mutex
	fichiers map[string]fichier
	refus    int // statut renvoyé aux écritures ; 0 : acceptées
	horloge  func() time.Time
}

// Nouveau dossier vide.
func Nouveau() *NAS { return &NAS{fichiers: map[string]fichier{}, horloge: time.Now} }

// Refuser fait échouer les écritures avec ce statut ; 0 les rétablit.
func (n *NAS) Refuser(statut int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.refus = statut
}

// Dater fixe l'horloge des écritures.
func (n *NAS) Dater(f func() time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.horloge = f
}

// Fichiers présents, par nom (dernier élément du chemin).
func (n *NAS) Fichiers() map[string][]byte {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := map[string][]byte{}
	for k, f := range n.fichiers {
		out[k[strings.LastIndex(k, "/")+1:]] = append([]byte(nil), f.data...)
	}
	return out
}

// ServeHTTP répond comme un dossier WebDAV.
func (n *NAS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u, m, ok := r.BasicAuth()
	if !ok || u != Utilisateur || m != MotDePasse {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	chemin := r.URL.Path
	ecriture := r.Method == http.MethodPut || r.Method == "MOVE"
	if ecriture && n.refus != 0 {
		w.WriteHeader(n.refus)
		return
	}
	f, existe := n.fichiers[chemin]
	switch r.Method {
	case http.MethodPut:
		data, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		n.fichiers[chemin] = fichier{data, n.horloge()}
		w.WriteHeader(http.StatusCreated)
	case http.MethodGet, http.MethodHead:
		if !existe {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Last-Modified", f.le.UTC().Format(http.TimeFormat))
		if r.Method == http.MethodGet {
			_, _ = w.Write(f.data)
		}
	case "MOVE":
		dest, err := url.Parse(r.Header.Get("Destination"))
		if err != nil || dest.Path == "" || !existe {
			w.WriteHeader(http.StatusConflict)
			return
		}
		delete(n.fichiers, chemin)
		n.fichiers[dest.Path] = f
		w.WriteHeader(http.StatusCreated)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// Certificat auto-signé, neuf à chaque appel, et son empreinte SHA-256.
func Certificat() (tls.Certificate, string, error) {
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	modele := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "faux NAS"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames: []string{"nas", "localhost"}, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, modele, &cle.PublicKey, cle)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	s := sha256.Sum256(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: cle}, hex.EncodeToString(s[:]), nil
}
