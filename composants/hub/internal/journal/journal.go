// Package journal tient le journal des commandes et des événements de sécurité
// du hub (E01-REQ-08, INV-6) : une entrée JSON par ligne, ajoutée à un fichier
// local, et les dernières entrées gardées en mémoire pour l'API.
package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
	Type         string    `json:"type"` // commande, securite, scenario
	Auteur       *Auteur   `json:"auteur,omitempty"`
	Origine      Origine   `json:"origine"`
	Nature       string    `json:"nature"`
	Action       string    `json:"action"`
	EquipementID string    `json:"equipementId,omitempty"`
	GroupeID     string    `json:"groupeId,omitempty"`
	// CommandeID rattache les membres à la commande de leur groupe (AD-22).
	CommandeID string `json:"commandeId,omitempty"`
	// ScenarioID rattache une ligne au scénario qui l'a produite (E03 AD-15).
	ScenarioID  string     `json:"scenarioId,omitempty"`
	Declencheur string     `json:"declencheur,omitempty"`
	PrevueLe    *time.Time `json:"prevueLe,omitempty"`
	Capacite    string     `json:"capacite,omitempty"`
	Valeur      any        `json:"valeur,omitempty"`
	Resultat    string     `json:"resultat"`
	Motif       string     `json:"motif,omitempty"`
	DelaiMs     *float64   `json:"delaiMs,omitempty"`
}

// Bornes du journal (AD-14, AD-15).
const (
	longueurMax = 200     // caractères gardés d'un texte venu d'un client
	espaceMin   = 1 << 20 // place libre exigée avant une commande, en octets
)

// Journal append-only.
type Journal struct {
	mu       sync.Mutex
	chemin   string
	f        *os.File
	recents  []Entree
	capacite int
	// enAttente : lignes dont l'écriture a échoué, réécrites avant toute autre.
	enAttente [][]byte
	// coupee : le fichier ne finit pas par un saut de ligne.
	coupee bool
	espace func(dossier string) (uint64, error)
}

// Ouvrir ouvre (ou crée) le fichier de journal en ajout, lisible par le seul
// service (0600), et relit ses dernières entrées : l'API montre l'historique
// d'avant un redémarrage. Un chemin vide garde le journal en mémoire seulement.
func Ouvrir(chemin string, capacite int) (*Journal, error) {
	j := &Journal{chemin: chemin, capacite: capacite, espace: espaceLibre}
	if chemin != "" {
		if err := j.relire(chemin); err != nil {
			return nil, err
		}
		if err := j.rouvrir(); err != nil {
			return nil, err
		}
	}
	return j, nil
}

// rouvrir ouvre le fichier en ajout et note si sa dernière ligne est coupée
// (E01-REQ-64). Appelé sous j.mu, sauf à l'ouverture.
func (j *Journal) rouvrir() error {
	f, err := os.OpenFile(j.chemin, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	coupee, err := finitSansSaut(f)
	if err != nil {
		_ = f.Close()
		return err
	}
	if j.f != nil {
		_ = j.f.Close()
	}
	j.f, j.coupee = f, coupee
	return nil
}

func finitSansSaut(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	fin := make([]byte, 1)
	if _, err := f.ReadAt(fin, info.Size()-1); err != nil {
		return false, err
	}
	return fin[0] != '\n', nil
}

// Pret contrôle, avant l'envoi d'une commande, que son entrée pourra être
// écrite : fichier ouvrable, place libre, aucune entrée en échec (AD-14,
// E01-REQ-65).
func (j *Journal) Pret() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.chemin == "" {
		return nil
	}
	if err := j.rouvrir(); err != nil {
		return err
	}
	libre, err := j.espace(filepath.Dir(j.chemin))
	if err != nil {
		return err
	}
	if libre < espaceMin {
		return fmt.Errorf("%d octets libres pour le journal, %d attendus", libre, espaceMin)
	}
	return j.vider()
}

// vider écrit les lignes en attente, dans l'ordre. Appelé sous j.mu.
func (j *Journal) vider() error {
	for len(j.enAttente) > 0 {
		ligne := j.enAttente[0]
		if j.coupee {
			ligne = append([]byte{'\n'}, ligne...)
		}
		n, err := j.f.Write(ligne)
		if err != nil {
			if n > 0 {
				j.coupee = true
			}
			return err
		}
		j.coupee = false
		j.enAttente = j.enAttente[1:]
	}
	return nil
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

// Ecrire ajoute une entrée, ses textes bornés (E01-REQ-63). Une erreur
// d'écriture est renvoyée : l'appelant doit la signaler (le journal est un
// invariant) ; l'entrée est gardée et réécrite avant toute autre (AD-14).
func (j *Journal) Ecrire(e Entree) error {
	if e.Heure.IsZero() {
		e.Heure = time.Now()
	}
	e.Heure = e.Heure.UTC()
	e.Action, e.Motif = tronquer(e.Action), tronquer(e.Motif)
	e.EquipementID, e.Capacite = tronquer(e.EquipementID), tronquer(e.Capacite)
	e.GroupeID, e.ScenarioID = tronquer(e.GroupeID), tronquer(e.ScenarioID)
	if texte, ok := e.Valeur.(string); ok {
		e.Valeur = tronquer(texte)
	}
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
	// Une longue panne ne remplit pas la RAM : au-delà de la capacité, un refus
	// n'est plus gardé. Les commandes envoyées le sont toujours (AD-14) ; Pret
	// n'en laisse plus partir pendant la panne.
	if err := j.vider(); err != nil && e.Resultat == ResultatRefus && len(j.enAttente) >= j.capacite {
		return err
	}
	j.enAttente = append(j.enAttente, append(ligne, '\n'))
	return j.vider()
}

func tronquer(s string) string {
	if len(s) <= longueurMax { // autant d'octets que de caractères, au plus
		return s
	}
	if r := []rune(s); len(r) > longueurMax {
		return string(r[:longueurMax])
	}
	return s
}

// Dernieres renvoie au plus n entrées, la plus récente en premier.
func (j *Journal) Dernieres(n int) []Entree { return j.DernieresDeType("", n) }

// DernieresDeType filtre sur le type avant de borner ; « » les garde tous.
func (j *Journal) DernieresDeType(typ string, n int) []Entree {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Entree, 0, min(n, len(j.recents)))
	for i := len(j.recents) - 1; i >= 0 && len(out) < n; i-- {
		if typ == "" || j.recents[i].Type == typ {
			out = append(out, j.recents[i])
		}
	}
	return out
}

// Fermer tente une dernière fois d'écrire les entrées en échec, puis ferme le
// fichier.
func (j *Journal) Fermer() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.f == nil {
		return nil
	}
	var err error
	if len(j.enAttente) > 0 {
		if err = j.rouvrir(); err == nil {
			err = j.vider()
		}
	}
	return errors.Join(err, j.f.Close())
}
