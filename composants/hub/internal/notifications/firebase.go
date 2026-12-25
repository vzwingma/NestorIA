package notifications

// Envoi par l'API HTTP v1 de Firebase (E06 AD-41).

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// URLFirebase est l'adresse de Firebase ; les tests la remplacent.
	URLFirebase = "https://fcm.googleapis.com"
	porteeFCM   = "https://www.googleapis.com/auth/firebase.messaging"
	delaiEnvoi  = 10 * time.Second
	reponseMax  = 64 << 10
)

// errInconnu : Firebase ne connaît plus cette adresse (UNREGISTERED).
var errInconnu = errors.New("adresse inconnue de Firebase")

// Compte est la clé du compte de service Firebase.
type Compte struct {
	projet   string
	courriel string
	cle      *rsa.PrivateKey
	jetonURL string
}

// LireCompte décode la clé en base64 ; une valeur vide donne nil, sans erreur.
// L'erreur ne cite jamais la valeur.
func LireCompte(s string) (*Compte, error) {
	if s == "" {
		return nil, nil
	}
	invalide := errors.New("clé Firebase invalide : le fichier JSON du compte de service, en base64, est attendu")
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, invalide
	}
	var f struct {
		Projet   string `json:"project_id"`
		Courriel string `json:"client_email"`
		Cle      string `json:"private_key"`
		JetonURL string `json:"token_uri"`
	}
	if err := json.Unmarshal(data, &f); err != nil || f.Projet == "" || f.Courriel == "" || f.JetonURL == "" {
		return nil, invalide
	}
	cle, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(f.Cle))
	if err != nil {
		return nil, invalide
	}
	return &Compte{projet: f.Projet, courriel: f.Courriel, cle: cle, jetonURL: f.JetonURL}, nil
}

type firebase struct {
	compte *Compte
	base   string
	client *http.Client

	mu     sync.Mutex
	jeton  string
	expire time.Time
}

// message est un envoi à un téléphone.
type message struct {
	Adresse, Titre, Corps, AlerteID, Canal, Etiquette string
	Silencieux                                        bool
}

// acces renvoie un jeton d'accès Google, gardé jusqu'à son expiration ;
// forcer en redemande un, pour vérifier la clé.
func (f *firebase) acces(ctx context.Context, forcer bool) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !forcer && f.jeton != "" && time.Now().Before(f.expire) {
		return f.jeton, nil
	}
	maintenant := time.Now()
	assertion, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": f.compte.courriel, "scope": porteeFCM, "aud": f.compte.jetonURL,
		"iat": maintenant.Unix(), "exp": maintenant.Add(time.Hour).Unix(),
	}).SignedString(f.compte.cle)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	var r struct {
		Jeton string `json:"access_token"`
		Duree int    `json:"expires_in"`
	}
	statut, corps, err := f.poster(ctx, f.compte.jetonURL, "application/x-www-form-urlencoded", "", []byte(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("connexion à Google : %w", err)
	}
	if statut != http.StatusOK || json.Unmarshal(corps, &r) != nil || r.Jeton == "" {
		return "", fmt.Errorf("Google refuse la clé (statut %d)", statut)
	}
	f.jeton, f.expire = r.Jeton, maintenant.Add(time.Duration(r.Duree)*time.Second-time.Minute)
	return f.jeton, nil
}

// envoyer remet un message à Firebase.
func (f *firebase) envoyer(ctx context.Context, m message) error {
	jetonAcces, err := f.acces(ctx, false)
	if err != nil {
		return err
	}
	priorite := "high"
	if m.Silencieux {
		priorite = "normal"
	}
	corps, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        m.Adresse,
		"notification": map[string]string{"title": m.Titre, "body": m.Corps},
		"data":         map[string]string{"alerteId": m.AlerteID},
		"android": map[string]any{
			"priority": priorite, "ttl": "86400s",
			"notification": map[string]string{"channel_id": m.Canal, "tag": m.Etiquette, "visibility": "PRIVATE"},
		},
	}})
	if err != nil {
		return err
	}
	cible := f.base + "/v1/projects/" + url.PathEscape(f.compte.projet) + "/messages:send"
	statut, reponse, err := f.poster(ctx, cible, "application/json", jetonAcces, corps)
	switch {
	case err != nil:
		return fmt.Errorf("Firebase ne répond pas : %w", err)
	case statut == http.StatusOK:
		return nil
	case statut == http.StatusNotFound || bytes.Contains(reponse, []byte(`"UNREGISTERED"`)):
		return errInconnu
	}
	return fmt.Errorf("Firebase refuse l'envoi (statut %d)", statut)
}

func (f *firebase) poster(ctx context.Context, cible, typ, jetonAcces string, corps []byte) (int, []byte, error) {
	ctx, fin := context.WithTimeout(ctx, delaiEnvoi)
	defer fin()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cible, bytes.NewReader(corps))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", typ)
	if jetonAcces != "" {
		req.Header.Set("Authorization", "Bearer "+jetonAcces)
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, reponseMax))
	return resp.StatusCode, data, err
}
