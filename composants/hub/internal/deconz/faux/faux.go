// Package faux sert un faux deCONZ (API REST et flux d'événements WebSocket)
// avec des données fixes, pour les tests d'intégration (en mémoire) et la
// pile de bout en bout (« nestor-ia-sim deconz »), AD-9. Il journalise
// chaque requête reçue sur l'API deCONZ, pour vérifier que le hub ne fait
// que des lectures et des commandes d'état (E01-REQ-38).
//
// API deCONZ imitée (clé obligatoire) :
//
//	GET /api/<clé>/config               websocketport
//	GET /api/<clé>/lights, /sensors     ressources
//	GET /api/<clé>/topology             liens du maillage (fork du greffon REST)
//	PUT /api/<clé>/lights/<id>/state    {on, bri} ; événement « changed » si l'état change
//	GET /  (WebSocket)                  événements
//
// Canal de contrôle propre aux tests, hors journal :
//
//	POST /controle                       {"muet", "refuserFlux", "couperFlux", "delaiMs", "erreurPut"}
//	POST /controle/<lights|sensors>/<id> {"state": {...}, "config": {...}} : changement venu d'ailleurs (Domoticz)
//	POST /controle/ajouter/<lights|sensors>/<id> {...} : nouvelle ressource
//	POST /controle/retirer/<lights|sensors>/<id> : retire une ressource de test
//	POST /controle/reinitialiser         données fixes et réglages d'origine
//	GET  /controle/journal               {"requetes": [{"methode", "chemin"}]}
package faux

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// En-tête et type des réponses JSON.
const (
	enTeteContentType = "Content-Type"
	typeJSON          = "application/json"
)

// Requete reçue sur l'API deCONZ (clé remplacée par ***).
type Requete struct {
	Methode string `json:"methode"`
	Chemin  string `json:"chemin"`
	Corps   string `json:"corps,omitempty"`
}

// Reglages du faux deCONZ ; un champ absent garde sa valeur.
type Reglages struct {
	Muet        *bool `json:"muet,omitempty"`        // n'émet plus aucun événement
	RefuserFlux *bool `json:"refuserFlux,omitempty"` // refuse les connexions WebSocket
	CouperFlux  bool  `json:"couperFlux,omitempty"`  // ferme les connexions WebSocket ouvertes
	DelaiMs     *int  `json:"delaiMs,omitempty"`     // retard des événements après un PUT
	ErreurPut   *bool `json:"erreurPut,omitempty"`   // le PUT répond une erreur deCONZ
	// Topologie : « donnees » (défaut), « vide » ou « absente » (404).
	Topologie *string `json:"topologie,omitempty"`
}

// Faux deCONZ.
type Faux struct {
	cle string
	log *slog.Logger

	mu          sync.Mutex
	portWS      int
	ressources  map[string]map[string]map[string]any // genre -> id -> ressource
	journal     []Requete
	abonnes     map[chan []byte]struct{}
	muet        bool
	refuserFlux bool
	delai       time.Duration
	erreurPut   bool
	topologie   string
}

// Nouveau crée un faux deCONZ qui accepte la clé cle.
func Nouveau(cle string, log *slog.Logger) *Faux {
	f := &Faux{cle: cle, log: log, abonnes: map[chan []byte]struct{}{}}
	f.Reinitialiser()
	return f
}

// DefinirPortWebSocket fixe le port annoncé par GET /config (websocketport).
func (f *Faux) DefinirPortWebSocket(port int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.portWS = port
}

// Reinitialiser remet les données fixes et les réglages d'origine.
func (f *Faux) Reinitialiser() {
	var l, s map[string]map[string]any
	if err := json.Unmarshal([]byte(lumieresJSON), &l); err != nil {
		panic(err)
	}
	if err := json.Unmarshal([]byte(capteursJSON), &s); err != nil {
		panic(err)
	}
	// Les capteurs viennent d'émettre : aucun n'est muet au démarrage.
	maintenant := time.Now().UTC().Format("2006-01-02T15:04Z")
	for _, r := range s {
		if _, ok := r["lastseen"]; ok {
			r["lastseen"] = maintenant
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.topologie = "donnees"
	f.ressources = map[string]map[string]map[string]any{"lights": l, "sensors": s}
	f.muet, f.refuserFlux, f.delai, f.erreurPut = false, false, 0, false
}

// Regler applique des réglages de test.
func (f *Faux) Regler(r Reglages) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Muet != nil {
		f.muet = *r.Muet
	}
	if r.RefuserFlux != nil {
		f.refuserFlux = *r.RefuserFlux
	}
	if r.DelaiMs != nil {
		f.delai = time.Duration(*r.DelaiMs) * time.Millisecond
	}
	if r.ErreurPut != nil {
		f.erreurPut = *r.ErreurPut
	}
	if r.Topologie != nil {
		f.topologie = *r.Topologie
	}
	if r.CouperFlux {
		for ch := range f.abonnes {
			close(ch)
			delete(f.abonnes, ch)
		}
	}
}

// Changer modifie une ressource comme le ferait un autre client (Domoticz,
// interrupteur) et publie l'événement « changed ». Faux si la ressource
// n'existe pas.
func (f *Faux) Changer(genre, id string, state, config map[string]any) bool {
	f.mu.Lock()
	r, ok := f.ressources[genre][id]
	if !ok {
		f.mu.Unlock()
		return false
	}
	ev := map[string]any{"t": "event", "e": "changed", "r": genre, "id": id, "uniqueid": r["uniqueid"]}
	if len(state) > 0 {
		fusionner(r, "state", state)
		ev["state"] = state
	}
	if len(config) > 0 {
		fusionner(r, "config", config)
		ev["config"] = config
	}
	f.mu.Unlock()
	f.diffuser(ev, 0)
	return true
}

// Ajouter publie l'apparition d'une ressource sur le flux.
func (f *Faux) Ajouter(genre, id string, ressource map[string]any) bool {
	f.mu.Lock()
	liste := f.ressources[genre]
	if liste == nil || liste[id] != nil || id == "" || ressource["uniqueid"] == nil {
		f.mu.Unlock()
		return false
	}
	liste[id] = ressource
	f.mu.Unlock()
	f.diffuser(map[string]any{"t": "event", "e": "added", "r": genre, "id": id}, 0)
	return true
}

func (f *Faux) retirer(genre, id string) bool {
	f.mu.Lock()
	liste := f.ressources[genre]
	if liste[id] == nil {
		f.mu.Unlock()
		return false
	}
	delete(liste, id)
	f.mu.Unlock()
	f.diffuser(map[string]any{"t": "event", "e": "deleted", "r": genre, "id": id}, 0)
	return true
}

// Journal renvoie les requêtes reçues sur l'API deCONZ.
func (f *Faux) Journal() []Requete {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Requete(nil), f.journal...)
}

func fusionner(r map[string]any, champ string, valeurs map[string]any) {
	m, _ := r[champ].(map[string]any)
	if m == nil {
		m = map[string]any{}
		r[champ] = m
	}
	maps.Copy(m, valeurs)
}

// ServeHTTP sert l'API deCONZ, le flux WebSocket et le canal de contrôle.
func (f *Faux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/" && strings.EqualFold(r.Header.Get("Upgrade"), "websocket"):
		f.servirFlux(w, r)
	case strings.HasPrefix(r.URL.Path, "/controle"):
		f.controler(w, r)
	default:
		f.servirAPI(w, r)
	}
}

func (f *Faux) servirAPI(w http.ResponseWriter, r *http.Request) {
	brut, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
	r.Body = io.NopCloser(bytes.NewReader(brut))
	chemin := r.URL.Path
	if f.cle != "" {
		chemin = strings.ReplaceAll(chemin, f.cle, "***")
	}
	f.mu.Lock()
	f.journal = append(f.journal, Requete{r.Method, chemin, string(brut)})
	f.mu.Unlock()
	if f.log != nil {
		f.log.Debug("requête deCONZ", "methode", r.Method, "chemin", chemin)
	}

	reste, ok := strings.CutPrefix(r.URL.Path, "/api/")
	if !ok {
		erreur(w, http.StatusNotFound, 4, r.URL.Path, "method, "+r.Method+", not available for resource, "+r.URL.Path)
		return
	}
	cle, ressource, _ := strings.Cut(reste, "/")
	if cle != f.cle {
		erreur(w, http.StatusForbidden, 1, "/", "unauthorized user")
		return
	}
	parties := strings.Split(ressource, "/")
	switch {
	case r.Method == http.MethodGet && ressource == "config":
		f.mu.Lock()
		port := f.portWS
		f.mu.Unlock()
		ecrire(w, http.StatusOK, map[string]any{
			"name": "Faux deCONZ NestorIA", "apiversion": "1.16.0", "swversion": "2.28.1", "websocketport": port,
			"websocketnotifyall": true, "modelid": "deCONZ", "bridgeid": "00212EFFFF000000",
		})
	case r.Method == http.MethodGet && (ressource == "lights" || ressource == "sensors"):
		f.mu.Lock()
		data, _ := json.Marshal(f.ressources[ressource])
		f.mu.Unlock()
		w.Header().Set(enTeteContentType, typeJSON)
		_, _ = w.Write(data)
	case r.Method == http.MethodGet && ressource == "topology":
		f.servirTopologie(w)
	case r.Method == http.MethodPut && len(parties) == 3 && parties[0] == "lights" && parties[2] == "state":
		f.commanderLumiere(w, r, parties[1])
	default:
		erreur(w, http.StatusMethodNotAllowed, 4, "/"+ressource, "method, "+r.Method+", not available for resource, /"+ressource)
	}
}

func (f *Faux) servirTopologie(w http.ResponseWriter) {
	f.mu.Lock()
	mode := f.topologie
	f.mu.Unlock()
	switch mode {
	case "absente":
		erreur(w, http.StatusNotFound, 3, "/topology", "resource, /topology, not available")
	case "vide":
		ecrire(w, http.StatusOK, map[string]any{"links": []any{}})
	default:
		w.Header().Set(enTeteContentType, typeJSON)
		_, _ = w.Write([]byte(topologieJSON))
	}
}

// DaterEmission fixe lastseen d'une ressource ; faux si elle n'existe pas.
func (f *Faux) DaterEmission(genre, id, lastseen string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.ressources[genre][id]
	if ok {
		r["lastseen"] = lastseen
	}
	return ok
}

func (f *Faux) commanderLumiere(w http.ResponseWriter, r *http.Request, id string) {
	adresse := "/lights/" + id + "/state"
	var corps map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&corps); err != nil {
		erreur(w, http.StatusBadRequest, 2, adresse, "body contains invalid JSON")
		return
	}
	f.mu.Lock()
	lum, ok := f.ressources["lights"][id]
	if !ok {
		f.mu.Unlock()
		erreur(w, http.StatusNotFound, 3, "/lights/"+id, "resource, /lights/"+id+", not available")
		return
	}
	if f.erreurPut {
		f.mu.Unlock()
		erreur(w, http.StatusOK, 201, adresse, "parameter, on, is not modifiable. Device is not reachable.")
		return
	}
	etat, _ := lum["state"].(map[string]any)
	var succes []map[string]any
	change := false
	for k, v := range corps {
		if k != "on" && k != "bri" {
			continue
		}
		if b, ok := v.(float64); ok && k == "bri" {
			v = max(1, min(254, b))
		}
		if etat[k] != v {
			change = true
		}
		etat[k] = v
		succes = append(succes, map[string]any{"success": map[string]any{adresse + "/" + k: v}})
	}
	ev := map[string]any{"t": "event", "e": "changed", "r": "lights", "id": id, "uniqueid": lum["uniqueid"], "state": maps.Clone(etat)}
	delai := f.delai
	f.mu.Unlock()
	ecrire(w, http.StatusOK, succes)
	// Comme deCONZ, aucun événement quand l'état ne change pas.
	if change {
		if delai > 0 {
			_ = http.NewResponseController(w).Flush()
		}
		f.diffuser(ev, delai)
	}
}

// diffuser publie un événement à chaque abonné du flux, après délai.
func (f *Faux) diffuser(ev map[string]any, delai time.Duration) {
	data, _ := json.Marshal(ev)
	envoyer := func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.muet {
			return
		}
		for ch := range f.abonnes {
			select {
			case ch <- data:
			default: // abonné trop lent : événement perdu, comme sur un vrai réseau
			}
		}
	}
	if delai > 0 {
		time.AfterFunc(delai, envoyer)
		return
	}
	envoyer()
}

func (f *Faux) servirFlux(w http.ResponseWriter, r *http.Request) {
	ch := make(chan []byte, 64)
	f.mu.Lock()
	if f.refuserFlux {
		f.mu.Unlock()
		http.Error(w, "flux refusé (réglage de test)", http.StatusServiceUnavailable)
		return
	}
	// Inscription avant l'envoi du 101 : le premier événement n'est pas perdu.
	f.abonnes[ch] = struct{}{}
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		delete(f.abonnes, ch)
		f.mu.Unlock()
	}()
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-ch:
			if !ok {
				_ = conn.Close(websocket.StatusGoingAway, "flux coupé")
				return
			}
			wctx, annuler := context.WithTimeout(ctx, 2*time.Second)
			err := conn.Write(wctx, websocket.MessageText, data)
			annuler()
			if err != nil {
				return
			}
		}
	}
}

func (f *Faux) controler(w http.ResponseWriter, r *http.Request) {
	chemin := strings.TrimPrefix(r.URL.Path, "/controle")
	switch {
	case r.Method == http.MethodGet && chemin == "/journal":
		ecrire(w, http.StatusOK, map[string]any{"requetes": f.Journal()})
	case r.Method == http.MethodPost && chemin == "/reinitialiser":
		f.Reinitialiser()
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && chemin == "":
		var reg Reglages
		if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.Regler(reg)
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && strings.HasPrefix(chemin, "/ajouter/"):
		genre, id, _ := strings.Cut(strings.TrimPrefix(chemin, "/ajouter/"), "/")
		var ressource map[string]any
		if err := json.NewDecoder(r.Body).Decode(&ressource); err != nil || !f.Ajouter(genre, id, ressource) {
			http.Error(w, "ressource invalide ou déjà présente", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && strings.HasPrefix(chemin, "/retirer/"):
		genre, id, _ := strings.Cut(strings.TrimPrefix(chemin, "/retirer/"), "/")
		if !f.retirer(genre, id) {
			http.Error(w, "ressource inconnue", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost:
		genre, id, _ := strings.Cut(strings.TrimPrefix(chemin, "/"), "/")
		var c struct {
			State  map[string]any `json:"state"`
			Config map[string]any `json:"config"`
			// Dernière émission, sans événement.
			LastSeen string `json:"lastseen"`
		}
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if (c.LastSeen != "" && !f.DaterEmission(genre, id, c.LastSeen)) || !f.Changer(genre, id, c.State, c.Config) {
			http.Error(w, "ressource inconnue", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "contrôle inconnu", http.StatusNotFound)
	}
}

func ecrire(w http.ResponseWriter, statut int, v any) {
	w.Header().Set(enTeteContentType, typeJSON)
	w.WriteHeader(statut)
	_ = json.NewEncoder(w).Encode(v)
}

// erreur au format deCONZ : [{"error": {"type", "address", "description"}}].
func erreur(w http.ResponseWriter, statut, typ int, adresse, description string) {
	ecrire(w, statut, []map[string]any{{"error": map[string]any{"type": typ, "address": adresse, "description": description}}})
}
