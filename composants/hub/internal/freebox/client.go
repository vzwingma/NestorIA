// Package freebox lit l'API locale de la Freebox (AD-23, AD-29, AD-31). Hors
// autorisation et session, il n'envoie que des lectures. Aucune erreur ne
// contient de jeton ni d'en-tête de session (AD-26).
package freebox

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- algorithme imposé par l'API Freebox
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// URL par défaut et version d'API fixée (AD-31).
const (
	URLDefaut  = "https://mafreebox.freebox.fr"
	VersionAPI = 16
	appID      = "fr.nestor-ia.hub"
	appNom     = "NestorIA"
	delai      = 5 * time.Second
	entete     = "X-Fbx-App-Auth"
)

// Certificats racines publiés par Free (dev.freebox.fr/sdk/os).
//
//go:embed racines.pem
var racines []byte

// Erreur renvoyée par l'API : seul son code est gardé.
type Erreur struct{ Code string }

func (e *Erreur) Error() string { return "Freebox : " + e.Code }

func code(err error) string {
	var e *Erreur
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Client de l'API d'une Freebox.
type Client struct {
	base string
	http *http.Client

	mu      sync.Mutex
	jeton   string
	session string
}

// ValiderURL vérifie l'adresse de la Freebox.
func ValiderURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("adresse http(s) attendue")
	}
	return nil
}

// Nouveau prépare un client ; en https, le certificat est vérifié contre les
// autorités de Free (AD-29).
func Nouveau(base string) (*Client, error) {
	if err := ValiderURL(base); err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(racines) {
		return nil, errors.New("certificats de la Freebox illisibles")
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil // la Freebox est sur le réseau local
	t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool}
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Transport: t, Timeout: delai}}, nil
}

// appel envoie une requête et décode l'enveloppe {success, result, error_code}.
func (c *Client) appel(ctx context.Context, methode, chemin, session string, corps, resultat any) error {
	var lecteur io.Reader
	if corps != nil {
		data, err := json.Marshal(corps)
		if err != nil {
			return err
		}
		lecteur = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, methode, c.base+"/api/v"+strconv.Itoa(VersionAPI)+"/"+chemin, lecteur)
	if err != nil {
		return err
	}
	if session != "" {
		req.Header.Set(entete, session)
	}
	rep, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = rep.Body.Close() }()
	var env struct {
		Success   bool            `json:"success"`
		ErrorCode string          `json:"error_code"`
		Result    json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(rep.Body, 1<<20)).Decode(&env); err != nil {
		return fmt.Errorf("Freebox : réponse illisible (statut %d)", rep.StatusCode)
	}
	if !env.Success {
		if env.ErrorCode == "" {
			env.ErrorCode = "erreur_" + strconv.Itoa(rep.StatusCode)
		}
		return &Erreur{Code: env.ErrorCode}
	}
	// Une liste vide est renvoyée sans champ result.
	if resultat == nil || len(env.Result) == 0 {
		return nil
	}
	if err := json.Unmarshal(env.Result, resultat); err != nil {
		return fmt.Errorf("Freebox : résultat illisible")
	}
	return nil
}

// Version renvoie la version d'API annoncée par la Freebox (« 16.1 »).
func (c *Client) Version(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api_version", nil)
	if err != nil {
		return "", err
	}
	rep, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = rep.Body.Close() }()
	var v struct {
		APIVersion string `json:"api_version"`
	}
	if err := json.NewDecoder(io.LimitReader(rep.Body, 1<<16)).Decode(&v); err != nil || v.APIVersion == "" {
		return "", errors.New("Freebox : version d'API illisible")
	}
	return v.APIVersion, nil
}

// DemanderAutorisation enregistre NestorIA ; la demande se valide sur l'écran
// de la Freebox.
func (c *Client) DemanderAutorisation(ctx context.Context, appVersion, appareil string) (jeton string, suivi int, err error) {
	var r struct {
		AppToken string `json:"app_token"`
		TrackID  int    `json:"track_id"`
	}
	err = c.appel(ctx, http.MethodPost, "login/authorize/", "", map[string]string{
		"app_id": appID, "app_name": appNom, "app_version": appVersion, "device_name": appareil,
	}, &r)
	if err == nil && r.AppToken == "" {
		err = errors.New("Freebox : aucun jeton reçu")
	}
	return r.AppToken, r.TrackID, err
}

// StatutAutorisation : unknown, pending, timeout, granted ou denied.
func (c *Client) StatutAutorisation(ctx context.Context, suivi int) (string, error) {
	var r struct {
		Status string `json:"status"`
	}
	err := c.appel(ctx, http.MethodGet, "login/authorize/"+strconv.Itoa(suivi), "", nil, &r)
	return r.Status, err
}

// Definir fixe le jeton de l'application ; un autre jeton ferme la session.
func (c *Client) Definir(jeton string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if jeton != c.jeton {
		c.jeton, c.session = jeton, ""
	}
}

// ouvrir ouvre une session (appelé sous c.mu).
func (c *Client) ouvrir(ctx context.Context) error {
	var login struct {
		Challenge string `json:"challenge"`
	}
	if err := c.appel(ctx, http.MethodGet, "login/", "", nil, &login); err != nil {
		return err
	}
	h := hmac.New(sha1.New, []byte(c.jeton))
	_, _ = h.Write([]byte(login.Challenge))
	var s struct {
		SessionToken string `json:"session_token"`
	}
	err := c.appel(ctx, http.MethodPost, "login/session/", "", map[string]string{
		"app_id": appID, "password": hex.EncodeToString(h.Sum(nil)),
	}, &s)
	if err != nil {
		return err
	}
	c.session = s.SessionToken
	return nil
}

// lire envoie un GET avec la session, rouverte une fois si elle est refusée.
func (c *Client) lire(ctx context.Context, chemin string, resultat any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for essai := 0; ; essai++ {
		if c.session == "" {
			if err := c.ouvrir(ctx); err != nil {
				return err
			}
		}
		err := c.appel(ctx, http.MethodGet, chemin, c.session, nil, resultat)
		if k := code(err); essai == 0 && (k == "auth_required" || k == "invalid_session") {
			c.session = ""
			continue
		}
		return err
	}
}

// Fermer ferme la session ouverte.
func (c *Client) Fermer(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != "" {
		_ = c.appel(ctx, http.MethodPost, "login/logout/", c.session, nil, nil)
		c.session = ""
	}
}

// Station : appareil associé en Wi-Fi.
type Station struct {
	MAC string `json:"mac"`
	Nom string `json:"hostname"`
}

const cheminHotes = "lan/browser/pub/"

// hote : appareil connu du réseau local, avec ses adresses.
type hote struct {
	Nom     string `json:"primary_name"`
	Active  bool   `json:"active"`
	L2Ident struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	} `json:"l2ident"`
	L3 []struct {
		Adresse string `json:"addr"`
		Famille string `json:"af"`
		Active  bool   `json:"active"`
	} `json:"l3connectivities"`
}

// ErrAdresseInconnue : aucun appareil actif du réseau ne porte cette adresse.
var ErrAdresseInconnue = errors.New("Freebox : adresse inconnue du réseau local")

// AdresseMAC de l'appareil actif qui porte l'adresse IP. La Freebox garde les
// anciens appareils avec leurs adresses : un inactif ne compte pas, et une
// adresse encore en service passe avant une adresse passée.
func (c *Client) AdresseMAC(ctx context.Context, ip netip.Addr) (net.HardwareAddr, error) {
	var hotes []hote
	if err := c.lire(ctx, cheminHotes, &hotes); err != nil {
		return nil, err
	}
	var passee net.HardwareAddr
	for _, h := range hotes {
		if !h.Active || h.L2Ident.Type != "mac_address" {
			continue
		}
		mac, err := net.ParseMAC(h.L2Ident.ID)
		if err != nil {
			continue
		}
		for _, l := range h.L3 {
			if a, err := netip.ParseAddr(l.Adresse); err != nil || a.Unmap().WithZone("") != ip {
				continue
			}
			if l.Active {
				return mac, nil
			}
			passee = mac
		}
	}
	if passee == nil {
		return nil, ErrAdresseInconnue
	}
	return passee, nil
}

// Releve : une lecture complète de la Freebox.
type Releve struct {
	Stations  []Station
	Connexion string          // up, going_up, going_down ou down
	Appareils map[string]bool // nom sur le réseau local → actif
}

// Lire fait un relevé complet ; une seule lecture en échec le fait échouer.
func (c *Client) Lire(ctx context.Context) (Releve, error) {
	r := Releve{Appareils: map[string]bool{}}
	var points []struct {
		ID int `json:"id"`
	}
	if err := c.lire(ctx, "wifi/ap/", &points); err != nil {
		return r, err
	}
	if len(points) == 0 {
		return r, errors.New("Freebox : aucun point d'accès Wi-Fi annoncé")
	}
	for _, p := range points {
		var s []Station
		if err := c.lire(ctx, "wifi/ap/"+strconv.Itoa(p.ID)+"/stations/", &s); err != nil {
			return r, err
		}
		r.Stations = append(r.Stations, s...)
	}
	var cnx struct {
		State string `json:"state"`
	}
	if err := c.lire(ctx, "connection/", &cnx); err != nil {
		return r, err
	}
	r.Connexion = cnx.State
	var hotes []hote
	if err := c.lire(ctx, cheminHotes, &hotes); err != nil {
		return r, err
	}
	for _, h := range hotes {
		r.Appareils[h.Nom] = r.Appareils[h.Nom] || h.Active
	}
	return r, nil
}
