// Package faux joue Firebase pour les tests : il donne un jeton d'accès et
// garde les messages reçus. L'adresse « inconnue » est déclarée
// désinscrite, « refusee » est refusée.
package faux

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Jeton d'accès rendu et exigé par le faux.
const jetonAcces = "jeton-de-test"

// Message reçu par le faux.
type Message struct {
	Token        string            `json:"token"`
	Notification map[string]string `json:"notification"`
	Data         map[string]string `json:"data"`
	Android      struct {
		Priority     string            `json:"priority"`
		TTL          string            `json:"ttl"`
		Notification map[string]string `json:"notification"`
	} `json:"android"`
}

// Faux Firebase.
type Faux struct {
	mu     sync.Mutex
	recus  []Message
	refuse bool
}

// Refuser fait refuser la clé et les envois, ou les accepte de nouveau.
func (f *Faux) Refuser(oui bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuse = oui
}

// Recus renvoie les messages acceptés.
func (f *Faux) Recus() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message{}, f.recus...)
}

// ServeHTTP sert /jeton, l'envoi et /recus.
func (f *Faux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	refuse := f.refuse
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/recus":
		_ = json.NewEncoder(w).Encode(map[string]any{"messages": f.Recus()})
	case refuse:
		http.Error(w, `{"error":{"status":"UNAVAILABLE"}}`, http.StatusServiceUnavailable)
	case r.Method == http.MethodPost && r.URL.Path == "/jeton":
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": jetonAcces, "expires_in": 3600})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/messages:send"):
		f.envoyer(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (f *Faux) envoyer(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+jetonAcces {
		http.Error(w, `{"error":{"status":"UNAUTHENTICATED"}}`, http.StatusUnauthorized)
		return
	}
	var d struct {
		Message Message `json:"message"`
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil || json.Unmarshal(data, &d) != nil {
		http.Error(w, `{"error":{"status":"INVALID_ARGUMENT"}}`, http.StatusBadRequest)
		return
	}
	switch d.Message.Token {
	case "inconnue":
		http.Error(w, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`, http.StatusNotFound)
	case "refusee":
		http.Error(w, `{"error":{"status":"INVALID_ARGUMENT"}}`, http.StatusBadRequest)
	default:
		f.mu.Lock()
		f.recus = append(f.recus, d.Message)
		f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]string{"name": "projects/test/messages/1"})
	}
}

// Cle fabrique la valeur de NESTOR_IA_NOTIFICATIONS_CLE d'un compte de test,
// avec une clé tirée à chaque appel ; jetonURL est l'adresse /jeton du faux.
func Cle(jetonURL string) (string, error) {
	cle, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", err
	}
	der, err := x509.MarshalPKCS8PrivateKey(cle)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(map[string]string{
		"project_id": "nestor-ia-test", "client_email": "hub@nestor-ia-test.iam.gserviceaccount.com",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri":   jetonURL,
	})
	return base64.StdEncoding.EncodeToString(data), err
}
