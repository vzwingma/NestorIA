// Package faux imite Conso API pour les tests : aucun n'appelle le vrai service.
package faux

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Accès admis par le faux.
const (
	Jeton = "jeton-de-test-jamais-journalise"
	PRM   = "12345678901234"
)

const (
	courbe = "/courbe_de_charge_consommation"
	totaux = "/consommation_quotidienne"
	quart  = 15 * time.Minute
)

// Demande reçue.
type Demande struct{ Mesure, De, A string }

// Faux Conso API ; les champs se règlent avant une demande.
type Faux struct {
	Fuseau *time.Location
	// Premier et Dernier jours qu'Enedis connaît, compris.
	Premier, Dernier string
	Incomplet        string // jour dont la courbe perd un quart d'heure
	Statut           int    // forcé ; 0 : réponse normale
	LotMax           int    // jours de totaux admis ; 0 : sans limite

	mu       sync.Mutex
	demandes []Demande
	encours  int
	doublee  bool
}

// Watts du faux : chaque jour a les siens, donc un total reconnaissable.
func Watts(date string) int {
	j, _ := time.Parse(time.DateOnly, date)
	return 200 + 4*j.Day()
}

// Demandes reçues depuis le début, et si deux se sont croisées.
func (f *Faux) Demandes() ([]Demande, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Demande(nil), f.demandes...), f.doublee
}

func (f *Faux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f.mu.Lock()
	f.demandes = append(f.demandes, Demande{r.URL.Path[1:], q.Get("dateDebut"), q.Get("dateFin")})
	f.encours++
	f.doublee = f.doublee || f.encours > 1
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.encours--; f.mu.Unlock() }()

	de, errDe := time.ParseInLocation(time.DateOnly, q.Get("dateDebut"), f.Fuseau)
	a, errA := time.ParseInLocation(time.DateOnly, q.Get("dateFin"), f.Fuseau)
	switch {
	case f.Statut != 0:
		repondre(w, f.Statut, map[string]any{"status": f.Statut, "message": "compteur " + PRM})
	case r.Header.Get("Authorization") != "Bearer "+Jeton || q.Get("pointId") != PRM:
		repondre(w, http.StatusUnauthorized, map[string]any{"status": 401, "message": "Votre token est invalide"})
	case errDe != nil || errA != nil || !de.Before(a):
		refuser(w, "ADAM-ERR0002")
	case r.URL.Path == courbe && a.After(de.AddDate(0, 0, 7)):
		refuser(w, "ADAM-DC-0015")
	case q.Get("dateDebut") < f.Premier || f.LotMax > 0 && r.URL.Path == totaux && a.After(de.AddDate(0, 0, f.LotMax)):
		refuser(w, "ADAM-ERR0123")
	default:
		repondre(w, http.StatusOK, map[string]any{"idPrm": PRM, "grandeur": []any{
			map[string]any{"grandeurMetier": "CONS", "points": f.points(r.URL.Path, de, a)}}})
	}
}

func (f *Faux) points(mesure string, de, a time.Time) []any {
	out := []any{}
	for d := de; d.Before(a); d = d.AddDate(0, 0, 1) {
		date := d.Format(time.DateOnly)
		if date > f.Dernier {
			break
		}
		demain := d.AddDate(0, 0, 1)
		if mesure == totaux {
			out = append(out, map[string]any{"v": strconv.Itoa(Watts(date) * 24), "d": date})
			continue
		}
		if date == f.Incomplet {
			demain = demain.Add(-quart)
		}
		for t := d; t.Before(demain); t = t.Add(quart) {
			out = append(out, map[string]any{"v": strconv.Itoa(Watts(date)), "d": t.Add(quart).Format(time.DateTime), "p": "PT15M"})
		}
	}
	return out
}

func refuser(w http.ResponseWriter, code string) {
	repondre(w, http.StatusBadRequest, map[string]any{"status": 400, "message": "The Enedis API returned an error",
		"error": map[string]any{"error": code, "error_description": "compteur " + PRM}})
}

func repondre(w http.ResponseWriter, statut int, corps any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	_ = json.NewEncoder(w).Encode(corps)
}
