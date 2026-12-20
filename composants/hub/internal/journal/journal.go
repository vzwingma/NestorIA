// Package journal tient le journal des commandes et des événements de sécurité
// du hub (E01-REQ-08, INV-6) : une entrée JSON par ligne, ajoutée à un fichier
// local, et les dernières entrées gardées en mémoire pour l'API.
package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Natures d'une action.
const (
	NatureHumain = "humain"
	NatureIA     = "ia"
	NatureRegle  = "regle"
)

// Résultats.
const (
	ResultatSucces = "succes"
	ResultatRefus  = "refus"
	ResultatEchec  = "echec"
)

// Auteur d'une action.
type Auteur struct {
	Sujet string `json:"sujet"`
	Role  string `json:"role"`
}

// Origine d'une action.
type Origine struct {
	Canal    string `json:"canal"`              // locale, distante, ia, signal, regle
	Appareil string `json:"appareil,omitempty"` // id d'appareil (local)
	Adresse  string `json:"adresse,omitempty"`  // adresse IP du client (local)
}

// Entree du journal.
type Entree struct {
	Heure        time.Time `json:"heure"`
	Type         string    `json:"type"` // commande, securite
	Auteur       *Auteur   `json:"auteur,omitempty"`
	Origine      Origine   `json:"origine"`
	Nature       string    `json:"nature"`
	Action       string    `json:"action"`
	EquipementID string    `json:"equipementId,omitempty"`
	Capacite     string    `json:"capacite,omitempty"`
	Valeur       any       `json:"valeur,omitempty"`
	Resultat     string    `json:"resultat"`
	Motif        string    `json:"motif,omitempty"`
	DelaiMs      *float64  `json:"delaiMs,omitempty"`
}

// Journal append-only.
type Journal struct {
	mu       sync.Mutex
	f        *os.File
	recents  []Entree
	capacite int
}

// Ouvrir ouvre (ou crée) le fichier de journal en ajout, lisible par le seul
// service (0600), et relit ses dernières entrées : l'API montre l'historique
// d'avant un redémarrage. Un chemin vide garde le journal en mémoire seulement.
func Ouvrir(chemin string, capacite int) (*Journal, error) {
	j := &Journal{capacite: capacite}
	if chemin != "" {
		if err := j.relire(chemin); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(chemin, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return nil, err
		}
		j.f = f
	}
	return j, nil
}

func (j *Journal) relire(chemin string) error {
	f, err := os.Open(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e Entree
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue // ligne tronquée (coupure de courant) : ignorée
		}
		j.recents = append(j.recents, e)
		if len(j.recents) > 2*j.capacite {
			j.recents = append([]Entree(nil), j.recents[len(j.recents)-j.capacite:]...)
		}
	}
	if len(j.recents) > j.capacite {
		j.recents = j.recents[len(j.recents)-j.capacite:]
	}
	return sc.Err()
}

// Ecrire ajoute une entrée. Une erreur d'écriture est renvoyée : l'appelant
// doit la signaler (le journal est un invariant).
func (j *Journal) Ecrire(e Entree) error {
	if e.Heure.IsZero() {
		e.Heure = time.Now()
	}
	e.Heure = e.Heure.UTC()
	j.mu.Lock()
	defer j.mu.Unlock()
	j.recents = append(j.recents, e)
	if len(j.recents) > j.capacite {
		j.recents = j.recents[len(j.recents)-j.capacite:]
	}
	if j.f == nil {
		return nil
	}
	ligne, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = j.f.Write(append(ligne, '\n'))
	return err
}

// Dernieres renvoie au plus n entrées, la plus récente en premier.
func (j *Journal) Dernieres(n int) []Entree {
	j.mu.Lock()
	defer j.mu.Unlock()
	if n > len(j.recents) {
		n = len(j.recents)
	}
	out := make([]Entree, 0, n)
	for i := len(j.recents) - 1; i >= len(j.recents)-n; i-- {
		out = append(out, j.recents[i])
	}
	return out
}

// Fermer ferme le fichier.
func (j *Journal) Fermer() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.f == nil {
		return nil
	}
	return j.f.Close()
}
