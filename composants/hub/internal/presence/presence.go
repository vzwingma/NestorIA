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
	"strconv"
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
	relevesDepart   = 2                // relevés complets sans téléphone avant « absents »
	relevesInternet = 2                // relevés sans connexion avant l'alerte
	delaiNas        = 5 * time.Minute  // NAS injoignable avant l'alerte (AD-36)
	delaiPlayer     = 15 * time.Minute // Player inactif avant « injoignable » (AD-30)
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

// Formes publiées, communes à tous les producteurs (AD-39).
type (
	Statut     = modele.Statut
	Telephones = modele.Telephones
	Mesure     = modele.Mesure
)

// Comptes : les téléphones qui comptent dans la présence (E05 AD-80).
type Comptes struct {
	Empreintes []string // des adresses, sans doublon
	// Complet : chaque personne adulte a au moins un téléphone compté.
	Complet bool
}

// Options du moniteur.
type Options struct {
	Source Source
	// Telephones est appelée à chaque relevé ; nil : aucun téléphone.
	Telephones func() Comptes
	// Empreinte d'une adresse Wi-Fi, comparée à celles des téléphones comptés.
	Empreinte func(mac string) string
	Mesures   []modele.MesureDeclaree
	Alertes   *alertes.Registre
	Depot     *etats.Depot
	Log       *slog.Logger
	// LogPresence : lignes de présence ; Log par défaut.
	LogPresence *slog.Logger
	Periode     time.Duration // 10 s par défaut
	Silence     time.Duration // 30 s par défaut
	// DelaiPlayer : inactivité du Player avant « injoignable », 15 min par défaut.
	DelaiPlayer time.Duration
	// Invite dit si un invité compte comme présent (INV-10, E07 AD-6).
	Invite func() bool
}

// Moniteur interroge la Freebox et tient l'état publié.
type Moniteur struct {
	o Options

	mu          sync.Mutex
	presence    etats.Valeur
	mesures     map[string]etats.Valeur
	declares    int
	complete    bool // tous les adultes reconnus au dernier relevé
	connectes   int
	noms        []string // téléphones connectés, pour les logs
	connexion   string
	version     string
	absences    int
	coupures    int
	complet     time.Time // dernier relevé complet, ou démarrage
	prochaine   time.Time // prochaine lecture de la version
	introuvable map[string]bool
	inactif     time.Time // premier relevé complet du Player inactif, zéro s'il est actif
}

// Nouveau reprend la présence et les mesures conservées (AD-27).
func Nouveau(o Options) *Moniteur {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	if o.Silence <= 0 {
		o.Silence = SilenceMax
	}
	if o.DelaiPlayer <= 0 {
		o.DelaiPlayer = delaiPlayer
	}
	if o.LogPresence == nil {
		o.LogPresence = o.Log
	}
	m := &Moniteur{o: o, mesures: map[string]etats.Valeur{}, complet: time.Now(), introuvable: map[string]bool{}}
	o.Depot.Lire(func(c *etats.Contenu) {
		m.presence = c.Presence
		// Seulement ses propres clés (AD-39).
		cles := []string{modele.MesureFreebox}
		for _, d := range o.Mesures {
			cles = append(cles, d.Cle)
		}
		for _, k := range cles {
			if v, ok := c.Mesures[k]; ok {
				m.mesures[k] = v
			}
		}
	})
	// NAS retiré de mesures.yaml : son alerte n'a plus de cible (AD-33).
	if !slices.ContainsFunc(o.Mesures, func(d modele.MesureDeclaree) bool { return d.Cle == modele.MesureNas }) {
		o.Alertes.Resoudre(alertes.NasInjoignable, cibleNas)
	}
	c := m.comptes()
	m.declares, m.complete = len(c.Empreintes), c.Complet
	// Sans certitude, jamais « absents », même repris du disque (E05 AD-82).
	if m.presence.Valeur == "" || len(c.Empreintes) == 0 || (!c.Complet && m.presence.Valeur == Absents) {
		m.presence = etats.Valeur{Valeur: Inconnue}
	}
	return m
}

func (m *Moniteur) comptes() Comptes {
	if m.o.Telephones == nil {
		return Comptes{}
	}
	return m.o.Telephones()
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

var (
	cibleFreebox = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	cibleNas     = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureNas}
)

// Appliquer met à jour l'état publié à partir d'un relevé ou de son échec.
// Elle n'est appelée que par Surveiller (et les tests).
func (m *Moniteur) Appliquer(r freebox.Releve, err error, maintenant time.Time) {
	c := m.comptes()
	m.mu.Lock()
	var actions []func()
	change := false
	poser := func(cle, valeur string) {
		v := m.mesures[cle]
		if v.Valeur != valeur {
			v.Valeur, v.Depuis, change = valeur, maintenant, true
			m.o.Log.Info(m.nomMesure(cle) + " : " + valeur)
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
		change = m.presenter(r, c, maintenant) || change
		m.suivre(r, maintenant, poser)
		actions = append(actions, m.surveillerNas(maintenant)...)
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
		m.o.Depot.Modifier(func(c *etats.Contenu) {
			c.Presence = presence
			for k, v := range mesures {
				c.Mesures[k] = v
			}
		})
	}
}

// presenter applique AD-24 et AD-82 ; appelé sous m.mu.
func (m *Moniteur) presenter(r freebox.Releve, c Comptes, maintenant time.Time) bool {
	// Le dernier adulte vient d'être reconnu : le délai de départ repart.
	if c.Complet && !m.complete {
		m.absences = 0
	}
	m.declares, m.complete = len(c.Empreintes), c.Complet
	associes := map[string]string{} // empreinte → nom annoncé
	if m.o.Empreinte != nil {
		for _, s := range r.Stations {
			associes[m.o.Empreinte(s.MAC)] = s.Nom
		}
	}
	m.connectes = 0
	noms := []string{}
	for _, t := range c.Empreintes {
		if nom, ok := associes[t]; ok {
			m.connectes++
			if nom == "" {
				nom = "(sans nom)"
			}
			noms = append(noms, nom)
		}
	}
	slices.Sort(noms)
	invite := m.o.Invite != nil && m.o.Invite()
	if invite {
		noms = append(noms, "un invité")
	}
	valeur := m.presence.Valeur
	if m.connectes > 0 || invite {
		m.absences, valeur = 0, Presents
	} else {
		if !c.Complet && valeur == Absents {
			valeur = Inconnue
		}
		if m.absences++; m.absences >= relevesDepart {
			valeur = Inconnue
			if c.Complet {
				valeur = Absents
			}
		}
	}
	change := valeur != m.presence.Valeur
	if change {
		m.presence.Valeur, m.presence.Depuis = valeur, maintenant
	}
	// Une ligne à chaque changement de valeur ou de téléphones connectés.
	if change || !slices.Equal(noms, m.noms) {
		m.noms = noms
		m.o.LogPresence.Info(phrasePresence(valeur, noms, m.connectes, m.declares))
	}
	if valeur != Inconnue {
		m.presence.MisAJour = maintenant
	}
	return change
}

// nomMesure : le nom déclaré d'un appareil suivi.
func (m *Moniteur) nomMesure(cle string) string {
	for _, d := range m.o.Mesures {
		if d.Cle == cle {
			return d.Nom
		}
	}
	return "Freebox"
}

// phrasePresence : les noms annoncés par la Freebox, jamais les adresses (AD-24).
func phrasePresence(valeur string, noms []string, connectes, declares int) string {
	phrase := "présence inconnue"
	switch valeur {
	case Presents:
		phrase = "présents"
	case Absents:
		phrase = "absents"
	}
	if len(noms) > 0 {
		phrase += " : " + strings.Join(noms, ", ")
	}
	return phrase + " (" + strconv.Itoa(connectes) + " sur " + strconv.Itoa(declares) + ")"
}

// suivre met à jour les appareils déclarés (AD-30) : aucune alerte.
func (m *Moniteur) suivre(r freebox.Releve, maintenant time.Time, poser func(cle, valeur string)) {
	for _, d := range m.o.Mesures {
		actif, liste := r.Appareils[d.NomFreebox]
		if !liste && !m.introuvable[d.Cle] {
			m.o.Log.Warn(d.Nom+" : appareil déclaré absent du réseau de la Freebox", "nomFreebox", d.NomFreebox)
		}
		m.introuvable[d.Cle] = !liste
		valeur := Injoignable
		if actif {
			valeur = Normale
		}
		if d.Cle == modele.MesurePlayer {
			valeur = m.temporiserPlayer(valeur, maintenant)
		}
		poser(d.Cle, valeur)
	}
}

// temporiserPlayer garde le Player « normale » tant qu'il n'est pas resté
// inactif DelaiPlayer : il quitte puis reprend le réseau toutes les quelques
// minutes (AD-30). Appelé sous m.mu.
func (m *Moniteur) temporiserPlayer(valeur string, maintenant time.Time) string {
	if valeur == Normale {
		m.inactif = time.Time{}
		return Normale
	}
	if m.inactif.IsZero() {
		m.inactif = maintenant
	}
	if m.mesures[modele.MesurePlayer].Valeur == Normale && maintenant.Sub(m.inactif) < m.o.DelaiPlayer {
		return Normale
	}
	return Injoignable
}

// surveillerNas ouvre ou résout l'alerte du NAS après un relevé complet : sans
// Freebox, il garde son dernier état et aucune alerte ne change (AD-36).
// Appelé sous m.mu.
func (m *Moniteur) surveillerNas(maintenant time.Time) []func() {
	v, suivi := m.mesures[modele.MesureNas]
	switch {
	case !suivi:
		return nil
	case v.Valeur == Normale:
		return []func(){func() { m.o.Alertes.Resoudre(alertes.NasInjoignable, cibleNas) }}
	case maintenant.Sub(v.Depuis) >= delaiNas:
		return []func(){func() {
			m.o.Alertes.Ouvrir(alertes.NasInjoignable, cibleNas, "Le NAS ne répond plus depuis 5 minutes.")
		}}
	}
	return nil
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
		Telephones: &Telephones{Declares: m.declares, Connectes: m.connectes},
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
