package deconz

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Protocole est le nom du protocole dans equipements.yaml ; l'adresse se
// déclare par sa clé CleAdresse (AD-2).
const (
	Protocole  = "deconz"
	CleAdresse = "uniqueid"
)

// Genres de ressources deCONZ lues par le hub.
const (
	genreLumieres = "lights"
	genreCapteurs = "sensors"
)

// reAdresse : MAC et endpoint, sans cluster (AD-2).
var reAdresse = regexp.MustCompile(`^([0-9a-f]{2}:){7}[0-9a-f]{2}-[0-9a-f]{2}$`)

// ValiderAdresse vérifie une adresse deCONZ déclarée : MAC et endpoint, sans
// cluster (ex. 00:15:8d:00:07:05:03:ec-01).
func ValiderAdresse(uniqueid string) error {
	if !reAdresse.MatchString(uniqueid) {
		return errors.New("uniqueid deCONZ attendu : MAC et endpoint sans cluster, en minuscules (ex. 00:15:8d:00:07:05:03:ec-01)")
	}
	return nil
}

// rattachee indique si la ressource deCONZ appartient à l'équipement
// d'adresse adr : même uniqueid, ou uniqueid qui commence par adr suivi de
// « - » (cluster), AD-2.
func rattachee(uniqueid, adr string) bool {
	return uniqueid == adr || strings.HasPrefix(uniqueid, adr+"-")
}

// adresseDe ramène l'uniqueid d'une ressource à l'adresse d'équipement
// (MAC et endpoint), pour publier un équipement hors inventaire une seule fois.
func adresseDe(uniqueid string) string {
	parties := strings.SplitN(uniqueid, "-", 3)
	if len(parties) >= 2 {
		return parties[0] + "-" + parties[1]
	}
	return uniqueid
}

// ressource deCONZ, telle que servie par GET /lights et GET /sensors.
type ressource struct {
	Type      string         `json:"type"`
	Nom       string         `json:"name"`
	Modele    string         `json:"modelid"`
	Fabricant string         `json:"manufacturername"`
	UniqueID  string         `json:"uniqueid"`
	LastSeen  string         `json:"lastseen"`
	State     map[string]any `json:"state"`
	Config    map[string]any `json:"config"`
}

// ignoree : ressources sans équipement pour le hub, ni dans l'état ni hors
// inventaire. La pression est ignorée (E01-REQ-52) ; la passerelle elle-même
// (Configuration tool), les capteurs virtuels (Daylight, CLIP) n'ont pas
// d'équipement Zigbee.
func ignoree(r ressource) bool {
	switch {
	case r.UniqueID == "",
		r.Type == "ZHAPressure",
		r.Type == "Daylight",
		r.Type == "Configuration tool",
		strings.HasPrefix(r.Type, "CLIP"):
		return true
	}
	return false
}

// depuisDeconz traduit l'état d'une ressource en capacités communes, limitées
// à celles de l'équipement (un capteur climat rassemble ainsi sa température
// et son humidité, E01-REQ-51).
func depuisDeconz(eq modele.Equipement, genre string, state map[string]any) modele.Etat {
	e := modele.Etat{}
	pose := func(c modele.Capacite, v any) {
		if eq.A(c) {
			e[c] = v
		}
	}
	if genre == genreLumieres {
		if b, ok := state["on"].(bool); ok {
			pose(modele.Marche, b)
		}
		// Une luminosité nulle n'efface pas le niveau mémorisé.
		if f, ok := state["bri"].(float64); ok && f > 0 {
			pose(modele.Niveau, versNiveau(f))
		}
		return e
	}
	if f, ok := state["temperature"].(float64); ok {
		pose(modele.Temperature, f/100)
	}
	if f, ok := state["humidity"].(float64); ok {
		pose(modele.Humidite, f/100)
	}
	if b, ok := state["open"].(bool); ok {
		pose(modele.Ouvert, b)
	}
	return e
}

// joignable lit la disponibilité d'une ressource : state.reachable pour une
// lumière, config.reachable pour un capteur.
func joignable(genre string, state, config map[string]any) (valeur, connue bool) {
	src := config
	if genre == genreLumieres {
		src = state
	}
	valeur, connue = src["reachable"].(bool)
	return valeur, connue
}

// versDeconz traduit une commande commune en corps de PUT /lights/<id>/state
// et donne l'état attendu dans le flux d'événements (accusé, AD-3). La règle
// du niveau mémorisé est celle de z2m.VersZ2M (docs/hub/modele-donnees.md) :
// éteindre garde le niveau, allumer y revient (100 % sans mémoire), un
// niveau de 1 à 100 allume à ce niveau, un niveau 0 vaut éteindre.
func versDeconz(eq modele.Equipement, c modele.Capacite, v any, memoire int) (corps map[string]any, attendu modele.Etat, err error) {
	switch c {
	case modele.Marche:
		switch {
		case !v.(bool):
			return map[string]any{"on": false}, modele.Etat{modele.Marche: false}, nil
		case eq.Type == modele.Lumiere:
			if memoire <= 0 {
				memoire = 100
			}
			return map[string]any{"on": true, "bri": versLuminosite(memoire)}, modele.Etat{modele.Marche: true}, nil
		default:
			return map[string]any{"on": true}, modele.Etat{modele.Marche: true}, nil
		}
	case modele.Niveau:
		n := v.(int)
		if n == 0 {
			return map[string]any{"on": false}, modele.Etat{modele.Marche: false}, nil
		}
		return map[string]any{"on": true, "bri": versLuminosite(n)}, modele.Etat{modele.Marche: true, modele.Niveau: n}, nil
	}
	return nil, nil, errors.New("capacité « " + string(c) + " » non commandable par deCONZ")
}

// versLuminosite : % → bri deCONZ (1 à 254).
func versLuminosite(niveau int) int { return int(math.Round(float64(niveau) * 254 / 100)) }

// versNiveau : bri deCONZ → %, au moins 1.
func versNiveau(bri float64) int { return max(1, int(math.Round(bri*100/254))) }

// heureDeconz lit state.lastupdated ou lastseen (UTC, sans fuseau ou avec Z).
func heureDeconz(s string) (time.Time, bool) {
	for _, f := range []string{"2006-01-02T15:04:05.000", "2006-01-02T15:04:05", "2006-01-02T15:04Z07:00", time.RFC3339} {
		if t, err := time.ParseInLocation(f, s, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// satisfait indique si l'état contient toutes les valeurs attendues.
func satisfait(etat, attendu modele.Etat) bool {
	for c, v := range attendu {
		if got, ok := etat[c]; !ok || !modele.MemeValeur(v, got) {
			return false
		}
	}
	return true
}

// concerne indique si l'état reçu porte au moins une capacité attendue.
func concerne(recu, attendu modele.Etat) bool {
	for c := range attendu {
		if _, ok := recu[c]; ok {
			return true
		}
	}
	return false
}
