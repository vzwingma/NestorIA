// Package presence déduit des relevés de la Freebox la présence à la maison et
// les mesures techniques, et tient les alertes associées (AD-23, AD-24, AD-28).
// Il n'envoie aucune commande. Les adresses des téléphones ne sortent jamais
// du processus (AD-25) ; seuls les noms des téléphones connectés vont dans les
// logs.
package presence

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/freebox"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Cadences (AD-24, AD-31).
const (
	Periode         = 10 * time.Second
	SilenceMax      = 30 * time.Second
	periodeVersion  = 24 * time.Hour
	relevesDepart   = 2 // relevés complets sans téléphone avant « absents »
	relevesInternet = 2 // relevés sans connexion avant l'alerte
)

// Valeurs du statut de présence et des mesures.
const (
	ClePresence = "presence"
	Presents    = "presents"
	Absents     = "absents"
	Inconnue    = "inconnue"
	Normale     = "normale"
	Degradee    = "degradee"
	Injoignable = "injoignable"
)

// Source des relevés.
type Source interface {
	Lire(context.Context) (freebox.Releve, error)
	Version(context.Context) (string, error)
}

// Statut publié (E01-REQ-49).
type Statut struct {
	Cle        string     `json:"cle"`
	Nom        string     `json:"nom"`
	Valeur     string     `json:"valeur"`
	Depuis     *time.Time `json:"depuis,omitempty"`
	MisAJour   *time.Time `json:"misAJour,omitempty"`
	Telephones Telephones `json:"telephones"`
}

// Telephones : nombres seulement, jamais lesquels.
type Telephones struct {
	Declares  int `json:"declares"`
	Connectes int `json:"connectes"`
}

// Mesure technique publiée (E01-REQ-49).
type Mesure struct {
	Cle        string     `json:"cle"`
	Nom        string     `json:"nom"`
	Etat       string     `json:"etat,omitempty"`
	Connexion  string     `json:"connexion,omitempty"`
	VersionAPI string     `json:"versionApi,omitempty"`
	Depuis     *time.Time `json:"depuis,omitempty"`
	MisAJour   *time.Time `json:"misAJour,omitempty"`
}

// Options du moniteur.
type Options struct {
	Source     Source
	Telephones []string // adresses normalisées (net.HardwareAddr.String)
	Mesures    []modele.MesureDeclaree
	Alertes    *alertes.Registre
	Depot      *etats.Depot
	Log        *slog.Logger
	Periode    time.Duration // 10 s par défaut
	Silence    time.Duration // 30 s par défaut
}

// Moniteur interroge la Freebox et tient l'état publié.
type Moniteur struct {
	o Options

	mu          sync.Mutex
	presence    etats.Valeur
	mesures     map[string]etats.Valeur
	connectes   int
	noms        []string // téléphones connectés, pour les logs
	connexion   string
	version     string
	absences    int
	coupures    int
	complet     time.Time // dernier relevé complet, ou démarrage
	prochaine   time.Time // prochaine lecture de la version
	introuvable map[string]bool
}

// Nouveau reprend la présence et les mesures conservées (AD-27).
func Nouveau(o Options) *Moniteur {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	if o.Silence <= 0 {
		o.Silence = SilenceMax
	}
	m := &Moniteur{o: o, mesures: map[string]etats.Valeur{}, complet: time.Now(), introuvable: map[string]bool{}}
	o.Depot.Lire(func(c *etats.Contenu) {
		m.presence = c.Presence
		for k, v := range c.Mesures {
			m.mesures[k] = v
		}
	})
	if m.presence.Valeur == "" || len(o.Telephones) == 0 {
		m.presence = etats.Valeur{Valeur: Inconnue}
	}
	return m
}

// Surveiller fait un relevé par période jusqu'à l'annulation de ctx.
func (m *Moniteur) Surveiller(ctx context.Context) {
	t := time.NewTicker(m.o.Periode)
	defer t.Stop()
	for {
		m.Relever(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Relever fait une lecture et applique les règles.
func (m *Moniteur) Relever(ctx context.Context) {
	m.lireVersion(ctx)
	r, err := m.o.Source.Lire(ctx)
	if ctx.Err() != nil {
		return
	}
	m.Appliquer(r, err, time.Now().UTC())
}

func (m *Moniteur) lireVersion(ctx context.Context) {
	if time.Now().Before(m.prochaine) {
		return
	}
	v, err := m.o.Source.Version(ctx)
	if err != nil {
		return
	}
	m.prochaine = time.Now().Add(periodeVersion)
	m.mu.Lock()
	m.version = v
	m.mu.Unlock()
	if majeure(v) > freebox.VersionAPI {
		m.o.Log.Info("la Freebox annonce une API plus récente", "version", v, "utilisee", freebox.VersionAPI)
	}
}

func majeure(v string) int {
	n := 0
	for _, r := range v {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

var cibleFreebox = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}

// Appliquer met à jour l'état publié à partir d'un relevé ou de son échec.
// Elle n'est appelée que par Surveiller (et les tests).
func (m *Moniteur) Appliquer(r freebox.Releve, err error, maintenant time.Time) {
	m.mu.Lock()
	var actions []func()
	change := false
	poser := func(cle, valeur string) {
		v := m.mesures[cle]
		if v.Valeur != valeur {
			v.Valeur, v.Depuis, change = valeur, maintenant, true
			m.o.Log.Info("mesure technique", "cle", cle, "etat", valeur)
		}
		v.MisAJour = maintenant
		m.mesures[cle] = v
	}
	alerte := func(ouvrir bool, typ, message string) {
		actions = append(actions, func() {
			if ouvrir {
				m.o.Alertes.Ouvrir(typ, cibleFreebox, message)
			} else {
				m.o.Alertes.Resoudre(typ, cibleFreebox)
			}
		})
	}
	ancienne := majeure(m.version) > 0 && majeure(m.version) < freebox.VersionAPI
	switch {
	case err == nil:
		m.complet = maintenant
		m.connexion = r.Connexion
		alerte(false, alertes.FreeboxNonAutorisee, "")
		alerte(ancienne, alertes.FreeboxMuette, "La Freebox annonce une version d'API trop ancienne.")
		if r.Connexion == "up" {
			poser(modele.MesureFreebox, Normale)
			m.coupures = 0
			alerte(false, alertes.InternetCoupe, "")
		} else {
			poser(modele.MesureFreebox, Degradee)
			if m.coupures++; m.coupures >= relevesInternet {
				alerte(true, alertes.InternetCoupe, "Connexion internet coupée.")
			}
		}
		change = m.presenter(r, maintenant) || change
		m.suivre(r, poser)
	default:
		// Un relevé incomplet ne compte ni pour le départ ni pour la coupure.
		m.absences, m.coupures = 0, 0
		muette := maintenant.Sub(m.complet) >= m.o.Silence
		if muette {
			poser(modele.MesureFreebox, Injoignable)
		}
		if errors.Is(err, freebox.ErrNonAutorisee) {
			alerte(false, alertes.FreeboxMuette, "")
			alerte(true, alertes.FreeboxNonAutorisee, "NestorIA n'est pas autorisé sur la Freebox.")
		} else if muette {
			alerte(true, alertes.FreeboxMuette, "La Freebox ne répond plus.")
			m.o.Log.Warn("relevé de la Freebox impossible", "erreur", err)
		}
	}
	var presence etats.Valeur
	mesures := map[string]etats.Valeur{}
	if change {
		presence = m.presence
		for k, v := range m.mesures {
			mesures[k] = v
		}
	}
	m.mu.Unlock()
	for _, a := range actions {
		a()
	}
	if change {
		m.o.Depot.Modifier(func(c *etats.Contenu) { c.Presence, c.Mesures = presence, mesures })
	}
}

// presenter applique AD-24 ; appelé sous m.mu.
func (m *Moniteur) presenter(r freebox.Releve, maintenant time.Time) bool {
	if len(m.o.Telephones) == 0 {
		return false
	}
	associes := map[string]string{} // adresse → nom annoncé
	for _, s := range r.Stations {
		associes[strings.ToLower(s.MAC)] = s.Nom
	}
	m.connectes = 0
	noms := []string{}
	for _, t := range m.o.Telephones {
		if nom, ok := associes[strings.ToLower(t)]; ok {
			m.connectes++
			if nom == "" {
				nom = "(sans nom)"
			}
			noms = append(noms, nom)
		}
	}
	slices.Sort(noms)
	valeur := m.presence.Valeur
	if m.connectes > 0 {
		m.absences, valeur = 0, Presents
	} else if m.absences++; m.absences >= relevesDepart {
		valeur = Absents
	}
	change := valeur != m.presence.Valeur
	if change {
		m.presence.Valeur, m.presence.Depuis = valeur, maintenant
	}
	// Une ligne à chaque changement de valeur ou de téléphones connectés.
	if change || !slices.Equal(noms, m.noms) {
		m.noms = noms
		m.o.Log.Info("présence", "valeur", valeur, "connectes", m.connectes,
			"declares", len(m.o.Telephones), "telephones", strings.Join(noms, ", "))
	}
	if valeur != Inconnue {
		m.presence.MisAJour = maintenant
	}
	return change
}

// suivre met à jour les appareils déclarés (AD-30) : aucune alerte.
func (m *Moniteur) suivre(r freebox.Releve, poser func(cle, valeur string)) {
	for _, d := range m.o.Mesures {
		actif, liste := r.Appareils[d.NomFreebox]
		if !liste && !m.introuvable[d.Cle] {
			m.o.Log.Warn("appareil déclaré absent du réseau de la Freebox", "cle", d.Cle, "nomFreebox", d.NomFreebox)
		}
		m.introuvable[d.Cle] = !liste
		if actif {
			poser(d.Cle, Normale)
		} else {
			poser(d.Cle, Injoignable)
		}
	}
}

func instant(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// Statuts publiés.
func (m *Moniteur) Statuts() []Statut {
	m.mu.Lock()
	defer m.mu.Unlock()
	return []Statut{{
		Cle: ClePresence, Nom: "Présence", Valeur: m.presence.Valeur,
		Depuis: instant(m.presence.Depuis), MisAJour: instant(m.presence.MisAJour),
		Telephones: Telephones{Declares: len(m.o.Telephones), Connectes: m.connectes},
	}}
}

// Mesures publiées : la Freebox, puis les appareils déclarés.
func (m *Moniteur) Mesures() []Mesure {
	m.mu.Lock()
	defer m.mu.Unlock()
	une := func(cle, nom string) Mesure {
		v := m.mesures[cle]
		return Mesure{Cle: cle, Nom: nom, Etat: v.Valeur, Depuis: instant(v.Depuis), MisAJour: instant(v.MisAJour)}
	}
	fbx := une(modele.MesureFreebox, "Freebox")
	fbx.Connexion, fbx.VersionAPI = m.connexion, m.version
	out := []Mesure{fbx}
	for _, d := range m.o.Mesures {
		out = append(out, une(d.Cle, d.Nom))
	}
	return out
}
