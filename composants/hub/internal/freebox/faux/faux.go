// Package faux imite l'API d'une Freebox pour les tests (AD-9) : autorisation,
// session, Wi-Fi, connexion et réseau local, avec des pannes provoquées par
// /controle. Toute écriture autre que les trois appels de connexion est refusée
// et comptée.
package faux

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- algorithme imposé par l'API Freebox
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

const prefixe = "/api/v16/"

// Etat simulé, modifiable par POST /controle (les champs absents ne changent
// pas).
type Etat struct {
	Version   string            `json:"version"`
	Stations  map[string]string `json:"stations"` // adresse → nom
	Connexion string            `json:"connexion"`
	Appareils map[string]bool   `json:"appareils"` // nom → actif
	// Adresses : appareils du réseau local, adresse IP → adresse MAC.
	Adresses map[string]string `json:"adresses"`
	// Autorisation : réponse à la demande (pending, granted, denied, timeout).
	Autorisation string `json:"autorisation"`
	Revoque      bool   `json:"revoque"`
	Muette       bool   `json:"muette"`
}

// Freebox simulée.
type Freebox struct {
	mu       sync.Mutex
	etat     Etat
	jeton    string
	session  string
	refusees []string
}

// Nouvelle simule une Freebox connectée, avec un Player actif.
func Nouvelle() *Freebox {
	return &Freebox{etat: Etat{Version: "16.1", Stations: map[string]string{}, Connexion: "up",
		Appareils: map[string]bool{"Freebox Player POP": true, "NAS-CS-VZ": true}, Autorisation: "granted"}}
}

// Modifier change l'état simulé.
func (f *Freebox) Modifier(m func(*Etat)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m(&f.etat)
}

// Ecritures renvoie les écritures refusées reçues.
func (f *Freebox) Ecritures() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.refusees...)
}

func aleatoire() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func repondre(w http.ResponseWriter, statut int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	_ = json.NewEncoder(w).Encode(v)
}

func succes(w http.ResponseWriter, r any) {
	repondre(w, http.StatusOK, map[string]any{"success": true, "result": r})
}

func refus(w http.ResponseWriter, code string) {
	repondre(w, http.StatusForbidden, map[string]any{"success": false, "error_code": code, "msg": code})
}

// ServeHTTP sert l'API simulée et /controle.
func (f *Freebox) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/controle" {
		f.controle(w, r)
		return
	}
	if f.etat.Muette {
		repondre(w, http.StatusServiceUnavailable, "muette")
		return
	}
	if r.URL.Path == "/api_version" {
		repondre(w, http.StatusOK, map[string]string{"api_version": f.etat.Version, "api_base_url": "/api/"})
		return
	}
	chemin, ok := strings.CutPrefix(r.URL.Path, prefixe)
	if !ok {
		refus(w, "invalid_api_version")
		return
	}
	if r.Method != http.MethodGet {
		f.ecrire(w, r, chemin)
		return
	}
	switch {
	case chemin == "login/":
		succes(w, map[string]any{"logged_in": false, "challenge": "defi"})
		return
	case strings.HasPrefix(chemin, "login/authorize/"):
		succes(w, map[string]string{"status": f.etat.Autorisation})
		return
	}
	if f.etat.Revoque || f.session == "" || r.Header.Get("X-Fbx-App-Auth") != f.session {
		refus(w, "auth_required")
		return
	}
	f.lire(w, chemin)
}

func (f *Freebox) lire(w http.ResponseWriter, chemin string) {
	switch chemin {
	case "wifi/ap/":
		succes(w, []map[string]any{{"id": 0}, {"id": 1}})
	case "wifi/ap/0/stations/":
		s := []map[string]string{}
		for mac, nom := range f.etat.Stations {
			s = append(s, map[string]string{"mac": mac, "hostname": nom})
		}
		succes(w, s)
	case "wifi/ap/1/stations/":
		repondre(w, http.StatusOK, map[string]any{"success": true}) // liste vide : sans result
	case "connection/":
		succes(w, map[string]string{"state": f.etat.Connexion})
	case "lan/browser/pub/":
		h := []map[string]any{}
		for nom, actif := range f.etat.Appareils {
			h = append(h, map[string]any{"primary_name": nom, "active": actif})
		}
		for ip, mac := range f.etat.Adresses {
			famille := "ipv4"
			if strings.Contains(ip, ":") {
				famille = "ipv6"
			}
			h = append(h, map[string]any{
				"primary_name": "appareil " + ip, "active": true,
				"l2ident":          map[string]string{"id": strings.ToUpper(mac), "type": "mac_address"},
				"l3connectivities": []map[string]any{{"addr": ip, "af": famille, "active": true}},
			})
		}
		succes(w, h)
	default:
		refus(w, "invalid_request")
	}
}

func (f *Freebox) ecrire(w http.ResponseWriter, r *http.Request, chemin string) {
	var corps map[string]string
	_ = json.NewDecoder(r.Body).Decode(&corps)
	switch r.Method + " " + chemin {
	case "POST login/authorize/":
		f.jeton = aleatoire()
		f.etat.Revoque = false
		succes(w, map[string]any{"app_token": f.jeton, "track_id": 1})
	case "POST login/session/":
		h := hmac.New(sha1.New, []byte(f.jeton))
		_, _ = h.Write([]byte("defi"))
		if f.etat.Revoque || f.jeton == "" || f.etat.Autorisation != "granted" || corps["password"] != hex.EncodeToString(h.Sum(nil)) {
			refus(w, "invalid_token")
			return
		}
		f.session = aleatoire()
		succes(w, map[string]any{"session_token": f.session})
	case "POST login/logout/":
		f.session = ""
		succes(w, map[string]any{})
	default:
		f.refusees = append(f.refusees, r.Method+" "+chemin)
		refus(w, "insufficient_rights")
	}
}

// controle lit (GET) ou modifie (POST) l'état simulé.
func (f *Freebox) controle(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var champs map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&champs); err != nil {
			repondre(w, http.StatusBadRequest, "JSON attendu")
			return
		}
		// Les listes fournies remplacent les précédentes.
		if _, ok := champs["stations"]; ok {
			f.etat.Stations = nil
		}
		if _, ok := champs["adresses"]; ok {
			f.etat.Adresses = nil
		}
		if _, ok := champs["appareils"]; ok {
			f.etat.Appareils = nil
		}
		data, err := json.Marshal(champs)
		if err != nil || json.Unmarshal(data, &f.etat) != nil {
			repondre(w, http.StatusBadRequest, "champs invalides")
			return
		}
	}
	repondre(w, http.StatusOK, map[string]any{"etat": f.etat, "ecrituresRefusees": append([]string{}, f.refusees...)})
}
