package tydom

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// tailleMax d'un message de la box (AD-11).
const tailleMax = 4 << 20

// liaison est une connexion acceptée par la box : des requêtes et des réponses
// HTTP dans les messages d'un WebSocket, reliées par « transac-id ».
type liaison struct {
	conn *websocket.Conn

	mu       sync.Mutex
	numero   int64
	attendus map[string]func(statut int, corps []byte)
}

// connecter ouvre la liaison : défi Digest, puis WebSocket authentifié. Le mot
// de passe reste dans ce processus (AD-11).
func connecter(ctx context.Context, relais string, hote netip.AddrPort, acces Acces) (*liaison, error) {
	transport := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return joindre(ctx, relais, hote, acces.Empreinte)
		},
	}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	chemin := "/mediation/client?mac=" + url.QueryEscape(acces.Identifiant) + "&appli=1"
	adresse := "ws://" + hote.String() + chemin // chiffré par le relais
	ouvrir := func(autorisation string) (*websocket.Conn, *http.Response, error) {
		entetes := http.Header{}
		if autorisation != "" {
			entetes.Set("Authorization", autorisation)
		}
		return websocket.Dial(ctx, adresse, &websocket.DialOptions{HTTPClient: client, HTTPHeader: entetes})
	}
	// Le défi se demande par une ouverture de WebSocket : depuis la fin 2026, la
	// box ne répond plus à un simple GET (tydom-client 0.16.3).
	conn, r, err := ouvrir("")
	if err == nil {
		conn.CloseNow()
		return nil, errors.New("la box n'a pas demandé d'authentification")
	}
	if r == nil || r.StatusCode != http.StatusUnauthorized {
		return nil, err
	}
	autorisation, err := repondreDefi(r.Header.Get("WWW-Authenticate"), chemin, acces, hex.EncodeToString(aleatoire()))
	if err != nil {
		return nil, err
	}
	conn, r, err = ouvrir(autorisation)
	if err != nil {
		if r != nil && (r.StatusCode == http.StatusUnauthorized || r.StatusCode == http.StatusForbidden) {
			return nil, fmt.Errorf("%w : identifiant ou mot de passe refusé par la box", modele.ErrNonAutorisee)
		}
		return nil, err
	}
	conn.SetReadLimit(tailleMax)
	return &liaison{conn: conn, attendus: map[string]func(int, []byte){}}, nil
}

func aleatoire() []byte {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // ne renvoie jamais d'erreur
	return b
}

var reDefi = regexp.MustCompile(`(\w+)\s*=\s*(?:"([^"]*)"|([^",\s]+))`)

// repondreDefi calcule l'en-tête Digest (RFC 7616). La box n'accepte que MD5.
func repondreDefi(defi, uri string, acces Acces, cnonce string) (string, error) {
	schema, champs, _ := strings.Cut(strings.TrimSpace(defi), " ")
	lus := map[string]string{}
	for _, m := range reDefi.FindAllStringSubmatch(champs, -1) {
		lus[strings.ToLower(m[1])] = m[2] + m[3]
	}
	realm, nonce := lus["realm"], lus["nonce"]
	algorithme := lus["algorithm"]
	if !strings.EqualFold(schema, "Digest") || realm == "" || nonce == "" || (algorithme != "" && !strings.EqualFold(algorithme, "MD5")) {
		return "", errors.New("demande d'authentification de la box non reconnue")
	}
	h := func(s string) string {
		somme := md5.Sum([]byte(s)) // imposé par le protocole de la box
		return hex.EncodeToString(somme[:])
	}
	const nc = "00000001"
	reponse := h(strings.Join([]string{h(acces.Identifiant + ":" + realm + ":" + acces.MotDePasse), nonce, nc, cnonce, "auth", h("GET:" + uri)}, ":"))
	entete := fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s", qop=auth, nc=%s, cnonce="%s"`,
		acces.Identifiant, realm, nonce, uri, reponse, nc, cnonce)
	if o, ok := lus["opaque"]; ok {
		entete += `, opaque="` + o + `"`
	}
	return entete, nil
}

// Appels permis vers la box (AD-3) : aucun autre n'existe dans ce paquet.
const (
	cheminPing       = "/ping"
	cheminNoms       = "/configs/file"
	cheminEtats      = "/devices/data"
	cheminRafraichir = "/refresh/all"
)

// commander envoie la position d'un volet ou la consigne du thermostat, seules
// écritures permises.
func (l *liaison) commander(ctx context.Context, endpoint, nom string, valeur float64, repondu func(statut int)) error {
	appareil, ep, _ := strings.Cut(endpoint, "/")
	return l.envoyer(ctx, http.MethodPut, "/devices/"+appareil+"/endpoints/"+ep+"/data",
		`[{"name":"`+nom+`","value":`+strconv.FormatFloat(valeur, 'f', -1, 64)+`}]`, func(statut int, _ []byte) { repondu(statut) })
}

// demander envoie une requête sans corps et attend sa réponse, au plus delai.
func (l *liaison) demander(ctx context.Context, delai time.Duration, methode, chemin string) ([]byte, error) {
	ctx, annuler := context.WithTimeout(ctx, delai)
	defer annuler()
	type reponse struct {
		statut int
		corps  []byte
	}
	recue := make(chan reponse, 1)
	if err := l.envoyer(ctx, methode, chemin, "", func(statut int, corps []byte) { recue <- reponse{statut, corps} }); err != nil {
		return nil, err
	}
	select {
	case r := <-recue:
		if r.statut < 200 || r.statut > 299 {
			return nil, fmt.Errorf("%s %s : la box répond %d", methode, chemin, r.statut)
		}
		return r.corps, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("%s %s : pas de réponse de la box", methode, chemin)
	}
}

func (l *liaison) envoyer(ctx context.Context, methode, chemin, corps string, repondu func(int, []byte)) error {
	// Écrire avec un contexte déjà annulé fermerait la liaison, partagée par tous.
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	l.numero = max(l.numero+1, time.Now().UnixMilli())
	numero := strconv.FormatInt(l.numero, 10)
	l.attendus[numero] = repondu
	l.mu.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nContent-Length: %d\r\nContent-Type: application/json; charset=utf-8\r\nTransac-Id: %s\r\n\r\n", methode, chemin, len(corps), numero)
	if corps != "" {
		b.WriteString(corps + "\r\n\r\n") // fin attendue par la box après un corps
	}
	if err := l.conn.Write(ctx, websocket.MessageBinary, []byte(b.String())); err != nil {
		l.mu.Lock()
		delete(l.attendus, numero)
		l.mu.Unlock()
		return err
	}
	return nil
}

// lire traite les messages jusqu'à la coupure. etats reçoit les positions
// poussées ; tout autre message est ignoré (AD-11).
func (l *liaison) lire(ctx context.Context, etats func([]byte)) error {
	for {
		_, data, err := l.conn.Read(ctx)
		if err != nil {
			return err
		}
		l.traiter(data, etats)
	}
}

func (l *liaison) traiter(data []byte, etats func([]byte)) {
	lecteur := bufio.NewReader(bytes.NewReader(data))
	if !bytes.HasPrefix(data, []byte("HTTP/")) {
		r, err := http.ReadRequest(lecteur)
		if err != nil || r.Method != http.MethodPut || r.URL.Path != cheminEtats {
			return
		}
		if corps, err := lireCorps(r.Body); err == nil {
			etats(corps)
		}
		return
	}
	r, err := http.ReadResponse(lecteur, nil)
	if err != nil {
		return
	}
	corps, err := lireCorps(r.Body)
	statut := r.StatusCode
	if err != nil || bytes.HasPrefix(bytes.ToLower(corps), []byte("<!doctype html")) {
		statut = http.StatusBadGateway // page d'erreur de la box, parfois annoncée 200
	}
	numero := r.Header.Get("Transac-Id")
	l.mu.Lock()
	repondu := l.attendus[numero]
	delete(l.attendus, numero)
	l.mu.Unlock()
	if repondu != nil {
		repondu(statut, corps)
	}
}

func lireCorps(r io.ReadCloser) ([]byte, error) {
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, tailleMax))
}

// Messages de la box.

type nomEndpoint struct {
	Nom   string
	Usage string
}

// borner limite un texte de la box à ce que l'API publie.
func borner(s string) string {
	if r := []rune(s); len(r) > 64 {
		return string(r[:64])
	}
	return s
}

func lireNoms(corps []byte) (map[string]nomEndpoint, error) {
	var f struct {
		Endpoints []struct {
			Appareil json.Number `json:"id_device"`
			Endpoint json.Number `json:"id_endpoint"`
			Nom      string      `json:"name"`
			Usage    string      `json:"last_usage"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(corps, &f); err != nil {
		return nil, err
	}
	noms := map[string]nomEndpoint{}
	for _, e := range f.Endpoints {
		noms[e.Appareil.String()+"/"+e.Endpoint.String()] = nomEndpoint{borner(e.Nom), borner(e.Usage)}
	}
	return noms, nil
}

// etatEndpoint : un champ nil si la box ne le donne pas, ne le dit pas à jour,
// ou si sa valeur n'est pas plausible (AD-11, AD-15).
type etatEndpoint struct {
	adresse     string
	erreur      bool
	position    *int
	consigne    *float64
	temperature *float64
	regime      string // vide : absent
	hvacInconnu string // « hvacMode » non reconnu, pour le log
}

// regimes traduit « hvacMode » (AD-13).
var regimes = map[string]string{"NORMAL": modele.RegimeNormal, "ANTI_FROST": modele.RegimeHorsGel, "STOP": modele.RegimeArret}

// nombre rend une valeur numérique comprise entre lo et hi.
func nombre(v any, lo, hi float64) *float64 {
	if f, ok := v.(float64); ok && f >= lo && f <= hi {
		return &f
	}
	return nil
}

func (e *etatEndpoint) lire(nom string, valeur any) {
	switch nom {
	case "position":
		if f := nombre(valeur, 0, 100); f != nil && *f == float64(int(*f)) {
			p := int(*f)
			e.position = &p
		}
	case "setpoint":
		e.consigne = nombre(valeur, 10, 30)
	case "temperature":
		e.temperature = nombre(valeur, -20, 60)
	case "hvacMode":
		if s, ok := valeur.(string); ok {
			if r, connu := regimes[s]; connu {
				e.regime = r
			} else {
				e.hvacInconnu = borner(s)
			}
		}
	}
}

func lireEtats(corps []byte) ([]etatEndpoint, error) {
	var appareils []struct {
		ID        json.Number `json:"id"`
		Endpoints []struct {
			ID      json.Number `json:"id"`
			Erreur  json.Number `json:"error"`
			Donnees []struct {
				Nom      string `json:"name"`
				Validite string `json:"validity"`
				Valeur   any    `json:"value"`
			} `json:"data"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(corps, &appareils); err != nil {
		return nil, err
	}
	var out []etatEndpoint
	for _, d := range appareils {
		for _, e := range d.Endpoints {
			lu := etatEndpoint{adresse: d.ID.String() + "/" + e.ID.String(), erreur: e.Erreur != "" && e.Erreur != "0"}
			if ValiderAdresse(lu.adresse) != nil {
				continue
			}
			for _, x := range e.Donnees {
				if x.Validite == "upToDate" {
					lu.lire(x.Nom, x.Valeur)
				}
			}
			out = append(out, lu)
		}
	}
	return out, nil
}
