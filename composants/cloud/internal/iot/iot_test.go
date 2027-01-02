package iot_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/iot"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// faux joue le plan de données d'IoT Core sur une seule adresse : WebSocket sur
// /mqtt, et SendDirectMessage en HTTP.
type faux struct {
	mu       sync.Mutex
	signe    url.Values
	envois   []string
	absent   bool
	muet     bool
	broker   *mochi.Server
	endpoint string
}

// attendre rend la main quand le courtier écoute : « Serve » l'ouvre en
// arrière-plan.
func attendre(t *testing.T, adresse string) {
	t.Helper()
	for fin := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		c, err := net.DialTimeout("tcp", adresse, time.Second)
		if err == nil {
			_ = c.Close()
			return
		}
		if time.Now().After(fin) {
			t.Fatal(err)
		}
	}
}

func demarrer(t *testing.T) *faux {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	adresse := l.Addr().String()
	_ = l.Close()
	f := &faux{broker: mochi.New(&mochi.Options{Logger: slog.New(slog.DiscardHandler), InlineClient: true})}
	_ = f.broker.AddHook(new(auth.AllowHook), nil)
	if err := f.broker.AddListener(listeners.NewWebsocket(listeners.Config{ID: "ws", Address: adresse})); err != nil {
		t.Fatal(err)
	}
	if err := f.broker.Serve(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.broker.Close() })
	attendre(t, adresse)
	ws := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: adresse})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mqtt" {
			f.mu.Lock()
			f.signe = r.URL.Query()
			f.mu.Unlock()
			ws.ServeHTTP(w, r)
			return
		}
		corps, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.envois = append(f.envois, r.URL.Path+" "+r.URL.Query().Get("topic"))
		absent, muet := f.absent, f.muet
		f.mu.Unlock()
		if absent {
			w.Header().Set("X-Amzn-Errortype", "ResourceNotFoundException")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"message":"client absent"}`)
			return
		}
		if !muet {
			id := strings.TrimPrefix(string(corps), "commande ")
			_ = f.broker.Publish("nestor-ia/hub/reponses/"+id, []byte("réponse "+id), false, 0)
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(s.Close)
	f.endpoint = s.URL
	return f
}

func (f *faux) canal() *iot.Canal {
	return iot.Nouveau(aws.Config{Region: "eu-west-3",
		Credentials: credentials.NewStaticCredentialsProvider("AKIDTEST", "secret", "jeton/session+1")}, f.endpoint, "hub")
}

func commander(t *testing.T, f *faux, delai time.Duration) ([]byte, error) {
	t.Helper()
	ctx, annuler := context.WithTimeout(context.Background(), delai)
	defer annuler()
	return f.canal().Commander(ctx, "c1", []byte("commande c1"))
}

func TestCommandeEtReponse(t *testing.T) { // AD-1, AD-2
	f := demarrer(t)
	r, err := commander(t, f, 3*time.Second)
	if err != nil || string(r) != "réponse c1" {
		t.Fatalf("%q %v", r, err)
	}
	if len(f.envois) != 1 || f.envois[0] != "/connections/hub/messages nestor-ia/hub/commandes" {
		t.Errorf("envois : %q", f.envois)
	}
	if f.signe.Get("X-Amz-Signature") == "" || f.signe.Get("X-Amz-Security-Token") != "jeton/session+1" ||
		!strings.Contains(f.signe.Get("X-Amz-Credential"), "/eu-west-3/iotdevicegateway/aws4_request") {
		t.Errorf("signature : %v", f.signe)
	}
}

func TestHubAbsent(t *testing.T) { // E05-REQ-07
	f := demarrer(t)
	f.absent = true
	if _, err := commander(t, f, 3*time.Second); !errors.Is(err, api.ErrHubAbsent) {
		t.Fatal(err)
	}
	if len(f.envois) != 1 {
		t.Errorf("envoi répété : %q", f.envois)
	}
}

func TestHubMuet(t *testing.T) {
	f := demarrer(t)
	f.muet = true
	if _, err := commander(t, f, time.Second); !errors.Is(err, api.ErrSansReponse) {
		t.Fatal(err)
	}
}

func TestIoTInjoignable(t *testing.T) {
	f := demarrer(t)
	f.endpoint = "http://127.0.0.1:1"
	if _, err := commander(t, f, time.Second); !errors.Is(err, api.ErrNonEnvoyee) {
		t.Fatal(err)
	}
}

func TestSujetDeLAssistant(t *testing.T) { // E09 AD-21
	f := demarrer(t)
	c := f.canal()
	c.Sujet = messages.SujetAssistant("hub")
	ctx, annuler := context.WithTimeout(context.Background(), 3*time.Second)
	defer annuler()
	if _, err := c.Commander(ctx, "c1", []byte("commande c1")); err != nil {
		t.Fatal(err)
	}
	if len(f.envois) != 1 || f.envois[0] != "/connections/hub/messages nestor-ia/hub/assistant" {
		t.Errorf("envois : %q", f.envois)
	}
}
