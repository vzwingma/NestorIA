// Package etats conserve dans etats.json la présence, les mesures, les alertes,
// la phase, le mode, le réglage Été et le dernier état connu des équipements (E01-REQ-23, AD-27). Un fichier
// abîmé n'empêche jamais le hub de démarrer.
package etats

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// Valeur d'un statut ou d'une mesure technique conservée.
type Valeur struct {
	Valeur   string    `json:"valeur,omitempty"`
	Depuis   time.Time `json:"depuis"`
	MisAJour time.Time `json:"misAJour"`
}

// Equipement : dernier état connu.
type Equipement struct {
	Etat     modele.Etat `json:"etat"`
	MisAJour time.Time   `json:"misAJour"`
	// PositionMemorisee d'un volet (E02 AD-7) ; son mouvement n'est jamais écrit.
	PositionMemorisee *int `json:"positionMemorisee,omitempty"`
}

// Sauvegarde : dernière réussite et début de l'attente (AD-37).
type Sauvegarde struct {
	Derniere time.Time `json:"derniere"`
	Depuis   time.Time `json:"depuis"`
}

// Scenario : état choisi et dernier déclenchement d'un scénario (E03 AD-11,
// AD-14).
type Scenario struct {
	Etat string `json:"etat"`
	// VuDepuis : première apparition ou dernière réactivation ; aucune
	// échéance antérieure n'est comptée manquée.
	VuDepuis time.Time         `json:"vuDepuis"`
	Derniere *modele.Execution `json:"derniere,omitempty"`
}

// Contenu du fichier.
type Contenu struct {
	Presence Valeur `json:"presence"`
	// Phase, Mode et Ete ne sont écrits que par le paquet phases (E03 AD-8).
	Phase       Valeur                `json:"phase"`
	Mode        Valeur                `json:"mode"`
	Ete         Valeur                `json:"ete"`
	Mesures     map[string]Valeur     `json:"mesures"`
	Alertes     []alertes.Alerte      `json:"alertes"`
	Equipements map[string]Equipement `json:"equipements"`
	// Scenarios n'est écrite que par le paquet scenarios (E03 AD-8).
	Scenarios map[string]Scenario `json:"scenarios,omitempty"`
	// Sauvegarde n'est écrite que par le paquet sauvegarde (AD-39).
	Sauvegarde Sauvegarde `json:"sauvegarde"`
}

// Depot écrit le contenu à chaque modification. Un chemin vide le garde en
// mémoire.
type Depot struct {
	mu      sync.Mutex
	chemin  string
	contenu Contenu
	log     *slog.Logger
}

// Ouvrir relit chemin ; un fichier illisible est mis de côté en
// « .illisible » et le hub démarre sans lui.
func Ouvrir(chemin string, log *slog.Logger) *Depot {
	d := &Depot{chemin: chemin, log: log}
	if chemin != "" {
		data, err := os.ReadFile(chemin)
		if err == nil {
			err = json.Unmarshal(data, &d.contenu)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			d.contenu = Contenu{}
			log.Error("états illisibles : fichier mis de côté, démarrage sans lui", "erreur", err)
			if err := os.Rename(chemin, chemin+".illisible"); err != nil {
				log.Error("états illisibles : mise de côté impossible", "erreur", err)
			}
		}
	}
	if d.contenu.Mesures == nil {
		d.contenu.Mesures = map[string]Valeur{}
	}
	if d.contenu.Equipements == nil {
		d.contenu.Equipements = map[string]Equipement{}
	}
	if d.contenu.Scenarios == nil {
		d.contenu.Scenarios = map[string]Scenario{}
	}
	normaliser(d.contenu.Equipements)
	return d
}

// normaliser rend aux niveaux relus en JSON leur type entier, attendu par les
// adaptateurs pour le niveau mémorisé.
func normaliser(eqs map[string]Equipement) {
	for _, e := range eqs {
		for c, v := range e.Etat {
			if f, ok := v.(float64); ok && (c == modele.Niveau || c == modele.Position) {
				e.Etat[c] = int(f)
			}
		}
	}
}

// Lire donne accès au contenu chargé.
func (d *Depot) Lire(f func(*Contenu)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f(&d.contenu)
}

// Modifier applique f puis écrit le fichier.
func (d *Depot) Modifier(f func(*Contenu)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f(&d.contenu)
	if d.chemin == "" {
		return
	}
	data, err := json.Marshal(&d.contenu)
	if err == nil {
		err = secrets.EcrireAtomique(d.chemin, data)
	}
	if err != nil {
		d.log.Error("écriture des états impossible", "erreur", err)
	}
}
