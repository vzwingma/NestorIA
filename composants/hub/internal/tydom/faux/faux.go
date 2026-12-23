// Package faux sert une fausse box Tydom pour les tests : certificat RSA de
// 512 bits comme la vraie, authentification Digest, requêtes HTTP dans un
// WebSocket, volets qui mettent un temps réglable à se déplacer. Elle garde la
// trace de chaque appel reçu : un appel hors de ceux permis par E02 AD-3 fait
// échouer les tests.
//
// Le programme qui la sert doit porter « //go:debug rsa1024min=0 » : c'est le
// cas de nestor-ia-sim et des tests, jamais du hub.
//
// Canal de contrôle propre aux tests, en HTTP simple (Controle) :
//
//	POST /controle                   {"muette", "refuserCommandes", "refuserConnexions", "couper", "taireCommandes", "dureeMs"}
//	POST /controle/volets/<ap>/<ep>  {"position", "erreur", "bloquerA"} : télécommande, panne ou blocage
//	POST /controle/thermostat        {"temperature", "consigne", "hvacMode", "validite", "erreur"}
//	POST /controle/reinitialiser     volets et réglages d'origine
//	GET  /controle/journal           {"appels": [{"methode", "chemin", "corps"}]}
package faux

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Accès accepté par la fausse box.
const (
	Identifiant = "001A25FFFFFF"
	MotDePasse  = "mot-de-passe-simule"
)

const (
	realm = "ServiceMedia"
	nonce = "bm9uY2UtZGUtdGVzdA=="
)

// Appel reçu par la box.
type Appel struct {
	Methode string `json:"methode"`
	Chemin  string `json:"chemin"`
	Corps   string `json:"corps,omitempty"`
}

var rePosition = regexp.MustCompile(`^/devices/([0-9]+)/endpoints/([0-9]+)/data$`)

// Permis : les seuls appels du tableau « Échanges avec la box » (E02-REQ-19).
func (a Appel) Permis() bool {
	switch a.Methode + " " + a.Chemin {
	case "GET /ping", "GET /configs/file", "GET /devices/data", "POST /refresh/all":
		return a.Corps == ""
	}
	var donnees []map[string]any
	if a.Methode != http.MethodPut || !rePosition.MatchString(a.Chemin) || json.Unmarshal([]byte(a.Corps), &donnees) != nil {
		return false
	}
	if len(donnees) != 1 || len(donnees[0]) != 2 || donnees[0]["value"] == nil {
		return false
	}
	thermostat := strings.HasPrefix(a.Chemin, "/devices/2001/")
	return (donnees[0]["name"] == "position" && !thermostat) || (donnees[0]["name"] == "setpoint" && thermostat)
}

type volet struct {
	appareil, endpoint int64
	nom                string
	usage              string
	position           int
	erreur             int
	bloquerA           *int
	course             int // numéro de la course en cours
}

// Reglages de la box ; un champ absent garde sa valeur.
type Reglages struct {
	Muette            *bool `json:"muette,omitempty"`            // ne répond plus à rien, connexion ouverte
	RefuserCommandes  *bool `json:"refuserCommandes,omitempty"`  // répond 503 aux commandes
	TaireCommandes    *bool `json:"taireCommandes,omitempty"`    // ne répond pas aux commandes
	RefuserConnexions *bool `json:"refuserConnexions,omitempty"` // refuse toute nouvelle connexion
	Couper            bool  `json:"couper,omitempty"`            // coupe les connexions ouvertes
	DureeMs           *int  `json:"dureeMs,omitempty"`           // durée d'une course
}

// ReglagesVolet : ce qui arrive à un volet hors du hub.
type ReglagesVolet struct {
	Position *int `json:"position,omitempty"` // télécommande : la course part aussitôt
	Erreur   *int `json:"erreur,omitempty"`
	BloquerA *int `json:"bloquerA,omitempty"` // les courses s'arrêtent là ; -1 : débloqué
}

// ReglagesThermostat : ce qui arrive au thermostat hors du hub.
type ReglagesThermostat struct {
	Temperature *float64 `json:"temperature,omitempty"`
	Consigne    *float64 `json:"consigne,omitempty"`
	HvacMode    *string  `json:"hvacMode,omitempty"`
	Validite    *string  `json:"validite,omitempty"` // « upToDate », ou périmée
	Erreur      *int     `json:"erreur,omitempty"`
	Sourd       *bool    `json:"sourd,omitempty"` // la box accepte, le thermostat n'applique pas
}

type thermostat struct {
	temperature, consigne float64
	hvacMode, validite    string
	erreur                int
	sourd                 bool
}

// Thermostat simulé, à l'adresse AdresseThermostat ; AdresseInconnue reste
// hors de toute configuration.
const (
	AdresseThermostat = "2001/2001"
	AdresseInconnue   = "3001/3001"
)

// Box simulée.
type Box struct {
	th thermostat

	Certificat tls.Certificate

	mu                sync.Mutex
	motDePasse        string
	volets            []*volet
	journal           []Appel
	clients           map[*websocket.Conn]struct{}
	duree             time.Duration
	muette            bool
	refuserCommandes  bool
	taireCommandes    bool
	refuserConnexions bool
}

// Nouvelle crée une box et son certificat ; duree : temps d'une course.
func Nouvelle(duree time.Duration) (*Box, error) {
	cle, err := rsa.GenerateKey(rand.Reader, 512) // comme la vraie box
	if err != nil {
		return nil, err
	}
	modeleCert := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Fausse box Tydom"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
	}
	der, err := x509.CreateCertificate(rand.Reader, modeleCert, modeleCert, &cle.PublicKey, cle)
	if err != nil {
		return nil, err
	}
	b := &Box{
		Certificat: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: cle},
		motDePasse: MotDePasse, clients: map[*websocket.Conn]struct{}{}, duree: duree,
	}
	b.Reinitialiser()
	return b, nil
}

// TLS : la configuration de la vraie box, relevée le 22/12/2026.
func (b *Box) TLS() *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{b.Certificat}, MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS12,
		CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}, NextProtos: []string{"http/1.1"},
	}
}

// Empreinte SHA-256 du certificat.
func (b *Box) Empreinte() string {
	h := sha256.Sum256(b.Certificat.Certificate[0])
	return hex.EncodeToString(h[:])
}

// Reinitialiser remet les volets et les réglages d'origine ; le journal et la
// durée des courses restent.
func (b *Box) Reinitialiser() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.muette, b.refuserCommandes, b.taireCommandes, b.refuserConnexions = false, false, false, false
	for _, v := range b.volets {
		v.course++ // les courses en cours s'arrêtent
	}
	b.volets = []*volet{
		{appareil: 1001, endpoint: 1001, nom: "Volet Salon", usage: "shutter", position: 100},
		{appareil: 1002, endpoint: 1001, nom: "Volet Chambre", usage: "shutter", position: 60},
		{appareil: 2001, endpoint: 2001, nom: "Thermostat Salon", usage: "boiler", position: -1},
		{appareil: 3001, endpoint: 3001, nom: "Lumière garage", usage: "light", position: -1},
	}
	b.th = thermostat{temperature: 19.5, consigne: 21, hvacMode: "NORMAL", validite: "upToDate"}
}

// DefinirMotDePasse change le mot de passe accepté.
func (b *Box) DefinirMotDePasse(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.motDePasse = s
}

// Regler applique des réglages de test.
func (b *Box) Regler(r Reglages) {
	b.mu.Lock()
	for _, x := range []struct {
		vers *bool
		v    *bool
	}{{&b.muette, r.Muette}, {&b.refuserCommandes, r.RefuserCommandes}, {&b.taireCommandes, r.TaireCommandes}, {&b.refuserConnexions, r.RefuserConnexions}} {
		if x.v != nil {
			*x.vers = *x.v
		}
	}
	if r.DureeMs != nil {
		b.duree = time.Duration(*r.DureeMs) * time.Millisecond
	}
	var clients []*websocket.Conn
	if r.Couper {
		for c := range b.clients {
			clients = append(clients, c)
		}
	}
	b.mu.Unlock()
	for _, c := range clients {
		_ = c.CloseNow()
	}
}

// ReglerVolet agit sur un volet hors du hub ; faux s'il n'existe pas.
func (b *Box) ReglerVolet(adresse string, r ReglagesVolet) bool {
	b.mu.Lock()
	v := b.trouver(adresse)
	if v == nil {
		b.mu.Unlock()
		return false
	}
	if r.BloquerA != nil {
		v.bloquerA = r.BloquerA
		if *r.BloquerA < 0 {
			v.bloquerA = nil
		}
	}
	if r.Erreur != nil {
		v.erreur = *r.Erreur
	}
	b.mu.Unlock()
	if r.Erreur != nil {
		b.publier(v)
	}
	if r.Position != nil {
		b.deplacer(v, *r.Position)
	}
	return true
}

// Position d'un volet.
func (b *Box) Position(adresse string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.trouver(adresse).position
}

// Journal des appels reçus.
func (b *Box) Journal() []Appel {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.journal)
}

func (b *Box) trouver(adresse string) *volet {
	for _, v := range b.volets {
		if fmt.Sprintf("%d/%d", v.appareil, v.endpoint) == adresse && v.position >= 0 {
			return v
		}
	}
	return nil
}

// etapes d'une course : la box publie des positions de passage.
const etapes = 4

// deplacer fait partir une course, en publiant chaque étape ; une nouvelle
// course remplace la précédente.
func (b *Box) deplacer(v *volet, cible int) {
	b.mu.Lock()
	v.course++
	course, depart, duree := v.course, v.position, b.duree
	b.mu.Unlock()
	go func() {
		for i := 1; i <= etapes; i++ {
			time.Sleep(duree / etapes)
			b.mu.Lock()
			if v.course != course {
				b.mu.Unlock()
				return
			}
			p := depart + (cible-depart)*i/etapes
			bloque := v.bloquerA != nil && min(v.position, p) <= *v.bloquerA && *v.bloquerA <= max(v.position, p)
			if bloque {
				p = *v.bloquerA
				v.course++
			}
			v.position = p
			b.mu.Unlock()
			b.publier(v)
			if bloque {
				return
			}
		}
	}()
}

// json d'un équipement ; appelé sous b.mu.
func (b *Box) json(v *volet) string {
	var erreur int
	var donnees string
	switch {
	case v.position >= 0:
		erreur = v.erreur
		donnees = fmt.Sprintf(`{"name":"position","validity":"upToDate","value":%d},{"name":"onFavPos","validity":"upToDate","value":false}`, v.position)
	case v.usage == "boiler":
		t := b.th
		erreur = t.erreur
		donnees = fmt.Sprintf(`{"name":"setpoint","validity":%[1]q,"value":%[2]g},{"name":"temperature","validity":%[1]q,"value":%[3]g},{"name":"hvacMode","validity":%[1]q,"value":%[4]q},{"name":"antifrostOn","validity":%[1]q,"value":false}`,
			t.validite, t.consigne, t.temperature, t.hvacMode)
	}
	return fmt.Sprintf(`{"id":%d,"endpoints":[{"id":%d,"error":%d,"data":[%s]}]}`, v.appareil, v.endpoint, erreur, donnees)
}

// appliquerConsigne : le thermostat reçoit la consigne après un délai radio.
func (b *Box) appliquerConsigne(consigne float64) {
	b.mu.Lock()
	sourd, duree := b.th.sourd, b.duree
	b.mu.Unlock()
	if sourd {
		return
	}
	go func() {
		time.Sleep(duree)
		b.ReglerThermostat(ReglagesThermostat{Consigne: &consigne})
	}()
}

// ReglerThermostat agit sur le thermostat, puis publie son état.
func (b *Box) ReglerThermostat(r ReglagesThermostat) {
	b.mu.Lock()
	for _, x := range []struct{ vers, v *float64 }{{&b.th.temperature, r.Temperature}, {&b.th.consigne, r.Consigne}} {
		if x.v != nil {
			*x.vers = *x.v
		}
	}
	if r.HvacMode != nil {
		b.th.hvacMode = *r.HvacMode
	}
	if r.Validite != nil {
		b.th.validite = *r.Validite
	}
	if r.Erreur != nil {
		b.th.erreur = *r.Erreur
	}
	if r.Sourd != nil {
		b.th.sourd = *r.Sourd
	}
	var v *volet
	for _, x := range b.volets {
		if x.usage == "boiler" {
			v = x
		}
	}
	b.mu.Unlock()
	b.publier(v)
}

func (b *Box) publier(v *volet) {
	b.mu.Lock()
	corps := "[" + b.json(v) + "]"
	b.mu.Unlock()
	b.Diffuser("PUT /devices/data HTTP/1.1\r\nServer: Tydom-FFFFFF\r\nContent-Type: application/json\r\nTransfer-Encoding: chunked\r\n\r\n" + morceaux(corps))
}

func morceaux(corps string) string {
	return fmt.Sprintf("%X\r\n%s\r\n0\r\n\r\n", len(corps), corps)
}

// Diffuser envoie un message brut à chaque client connecté.
func (b *Box) Diffuser(message string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.muette {
		return
	}
	for c := range b.clients {
		ecrire(c, message)
	}
}

func ecrire(c *websocket.Conn, message string) {
	ctx, fin := context.WithTimeout(context.Background(), time.Second)
	defer fin()
	_ = c.Write(ctx, websocket.MessageBinary, []byte(message))
}

func h(s string) string { x := md5.Sum([]byte(s)); return hex.EncodeToString(x[:]) }

var reChamp = regexp.MustCompile(`(\w+)="?([^",]+)"?`)

func (b *Box) autorise(r *http.Request) bool {
	champs := map[string]string{}
	for _, m := range reChamp.FindAllStringSubmatch(strings.TrimPrefix(r.Header.Get("Authorization"), "Digest "), -1) {
		champs[m[1]] = m[2]
	}
	b.mu.Lock()
	mdp := b.motDePasse
	b.mu.Unlock()
	uri := "/mediation/client?mac=" + Identifiant + "&appli=1"
	attendue := h(h(Identifiant+":"+realm+":"+mdp) + ":" + nonce + ":" + champs["nc"] + ":" + champs["cnonce"] + ":auth:" + h("GET:"+uri))
	return r.RequestURI == uri && champs["uri"] == uri && champs["nonce"] == nonce && champs["response"] == attendue
}

// ServeHTTP est le côté box : défi Digest, puis WebSocket.
func (b *Box) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	refus := b.refuserConnexions || b.muette
	b.mu.Unlock()
	if refus || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		panic(http.ErrAbortHandler) // comme la vraie : rien à une requête simple
	}
	if r.Header.Get("Authorization") == "" || !b.autorise(r) {
		w.Header().Set("WWW-Authenticate", `Digest realm="`+realm+`", qop="auth", nonce="`+nonce+`", opaque="b3BhcXVl"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	b.mu.Lock()
	b.clients[c] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.clients, c)
		b.mu.Unlock()
		_ = c.CloseNow()
	}()
	for {
		_, data, err := c.Read(context.Background())
		if err != nil {
			return
		}
		req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(data)))
		if err != nil {
			return
		}
		corps, _ := io.ReadAll(req.Body)
		b.traiter(c, Appel{req.Method, req.URL.Path, string(corps)}, req.Header.Get("Transac-Id"))
	}
}

func (b *Box) traiter(c *websocket.Conn, a Appel, numero string) {
	b.mu.Lock()
	b.journal = append(b.journal, a)
	muette, refuser, taire := b.muette, b.refuserCommandes, b.taireCommandes
	b.mu.Unlock()
	if muette {
		return
	}
	statut, corps := 200, ""
	var suite func()
	switch {
	case a.Methode == http.MethodGet && a.Chemin == "/devices/data":
		corps = b.liste(b.json)
	case a.Methode == http.MethodGet && a.Chemin == "/configs/file":
		corps = `{"version":"1.0.2","endpoints":` + b.liste(func(v *volet) string {
			return fmt.Sprintf(`{"id_endpoint":%d,"id_device":%d,"name":%q,"first_usage":%q,"last_usage":%q}`, v.endpoint, v.appareil, v.nom, v.usage, v.usage)
		}) + `}`
	case rePosition.MatchString(a.Chemin) && a.Methode == http.MethodPut:
		if taire {
			return
		}
		m := rePosition.FindStringSubmatch(a.Chemin)
		var d []struct {
			Name  string
			Value float64
		}
		if thermostat := m[1]+"/"+m[2] == AdresseThermostat; thermostat {
			if refuser || json.Unmarshal([]byte(a.Corps), &d) != nil || len(d) != 1 || d[0].Name != "setpoint" {
				statut = 503
			} else {
				suite = func() { b.appliquerConsigne(d[0].Value) }
			}
			break
		}
		b.mu.Lock()
		v := b.trouver(m[1] + "/" + m[2])
		b.mu.Unlock()
		if refuser || v == nil || json.Unmarshal([]byte(a.Corps), &d) != nil || len(d) != 1 {
			statut = 503
		} else {
			suite = func() { b.deplacer(v, int(d[0].Value)) }
		}
	}
	reponse := "HTTP/1.1 " + strconv.Itoa(statut) + " " + http.StatusText(statut) + "\r\nServer: Tydom-FFFFFF\r\nUri-Origin: " + a.Chemin + "\r\nTransac-Id: " + numero + "\r\n"
	if corps == "" {
		reponse += "Content-Length: 0\r\n\r\n"
	} else {
		reponse += "Content-Type: application/json\r\nTransfer-Encoding: chunked\r\n\r\n" + morceaux(corps)
	}
	ecrire(c, reponse)
	if suite != nil {
		suite()
	}
}

func (b *Box) liste(f func(*volet) string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, v := range b.volets {
		out = append(out, f(v))
	}
	return "[" + strings.Join(out, ",") + "]"
}

// Controle sert le canal de contrôle des tests.
func (b *Box) Controle() http.Handler {
	mux := http.NewServeMux()
	lire := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(v); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return false
		}
		return true
	}
	mux.HandleFunc("POST /controle", func(w http.ResponseWriter, r *http.Request) {
		var reglages Reglages
		if lire(w, r, &reglages) {
			b.Regler(reglages)
		}
	})
	mux.HandleFunc("POST /controle/volets/{appareil}/{endpoint}", func(w http.ResponseWriter, r *http.Request) {
		var reglages ReglagesVolet
		if lire(w, r, &reglages) && !b.ReglerVolet(r.PathValue("appareil")+"/"+r.PathValue("endpoint"), reglages) {
			http.Error(w, "volet inconnu", http.StatusNotFound)
		}
	})
	mux.HandleFunc("POST /controle/thermostat", func(w http.ResponseWriter, r *http.Request) {
		var reglages ReglagesThermostat
		if lire(w, r, &reglages) {
			b.ReglerThermostat(reglages)
		}
	})
	mux.HandleFunc("POST /controle/reinitialiser", func(http.ResponseWriter, *http.Request) { b.Reinitialiser() })
	mux.HandleFunc("GET /controle/journal", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"appels": b.Journal()})
	})
	return mux
}
