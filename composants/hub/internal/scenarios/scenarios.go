// Package scenarios lance les scénarios déclarés (E03 AD-9 à AD-16) : il
// décide quand, évalue les conditions et passe par « commandes » pour agir. Il
// ignore le calcul des heures et la lecture de la Freebox, fournis par des
// interfaces (AD-10).
//
// Il remplace Devices_Lampes.lua, la partie lampes de Scene_3_Soiree.lua et
// l'extinction de Scene_4_Nuit.lua.
package scenarios

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Periode entre deux examens des déclencheurs (AD-11).
const Periode = time.Second

const (
	// retardMax au-delà duquel une échéance n'est plus exécutée.
	retardMax = 5 * time.Minute
	// memoire : au démarrage, seules les échéances de ce dernier délai sont
	// comptées manquées.
	memoire = 24 * time.Hour
	// horizon de la recherche du prochain déclenchement.
	horizon = 48 * time.Hour
	// appuisEnAttente pendant l'exécution d'un scénario ; au-delà, ignorés.
	appuisEnAttente = 8
)

// Motifs propres aux scénarios.
const (
	Manque              = "manque"
	ConditionsNonTenues = "conditions_non_remplies"
	presencePresents    = "presents"
	presenceAbsents     = "absents"
	typeJournal         = "scenario"
	actionExecution     = "execution"
	actionCommande      = "commande"
	canalRegle          = "regle"
)

// ErrInconnu : aucun scénario n'a cet identifiant.
var ErrInconnu = errors.New("scénario inconnu")

// ErrValeur : état autre que « actif » ou « inactif ».
var ErrValeur = errors.New("valeur inconnue")

// Calendrier donne la phase et les instants des déclencheurs (phases.Moteur).
type Calendrier interface {
	Phase() (phase string, sure bool)
	Echeances(d modele.Declencheur, de, a time.Time) []time.Time
	Avant(h modele.Heure, t time.Time) bool
}

// Options du moteur.
type Options struct {
	Scenarios   []modele.Scenario
	Equipements []modele.Equipement
	Groupes     []modele.Groupe
	Commandes   *commandes.Service
	Calendrier  Calendrier
	// Presence renvoie la présence publiée.
	Presence   func() string
	Depot      *etats.Depot
	Log        *slog.Logger
	Maintenant func() time.Time
	Periode    time.Duration // 1 s par défaut
}

// Moteur des scénarios.
type Moteur struct {
	o           Options
	equipements map[string]modele.Equipement
	groupes     map[string]modele.Groupe

	// Lus et écrits par la seule boucle d'exécution.
	presence string    // dernière présence connue
	curseur  time.Time // échéances traitées jusqu'ici ; zéro sans heure sûre

	appuis chan appui

	mu sync.Mutex // état et dernier déclenchement de la table du dépôt
}

// appui d'un bouton à traiter par la boucle.
type appui struct {
	equipementID, appui string
	recuLe              time.Time
}

// Nouveau reprend la présence conservée comme point de départ (AD-11).
func Nouveau(o Options) *Moteur {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	m := &Moteur{o: o, equipements: map[string]modele.Equipement{}, groupes: map[string]modele.Groupe{}, appuis: make(chan appui, appuisEnAttente)}
	for _, e := range o.Equipements {
		m.equipements[e.ID] = e
	}
	for _, g := range o.Groupes {
		m.groupes[g.ID] = g
	}
	m.presence = connue(o.Presence())
	return m
}

func connue(p string) string {
	if p == presencePresents || p == presenceAbsents {
		return p
	}
	return ""
}

// Surveiller examine les déclencheurs à chaque période jusqu'à l'annulation de
// ctx ; la commande en cours se termine (E01 AD-11).
func (m *Moteur) Surveiller(ctx context.Context) {
	t := time.NewTicker(m.o.Periode)
	defer t.Stop()
	for {
		m.Examiner(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case a := <-m.appuis:
			m.appuyer(ctx, a)
		}
	}
}

// Appui signale l'appui d'un bouton, sans attendre les scénarios qu'il lance
// (E04 AD-6).
func (m *Moteur) Appui(equipementID, genre string) {
	select {
	case m.appuis <- appui{equipementID, genre, m.o.Maintenant()}:
	default:
		m.o.Log.Warn("appui ignoré : trop d'appuis en attente", "equipement", equipementID, "appui", genre)
	}
}

func (m *Moteur) appuyer(ctx context.Context, a appui) {
	for i, s := range m.o.Scenarios {
		if ctx.Err() != nil {
			return
		}
		for _, d := range s.Quand {
			if d.Bouton == a.equipementID && d.Appui == a.appui {
				m.declencher(ctx, du{s: s, rang: i, libelle: d.Libelle(), prevueLe: a.recuLe})
				break
			}
		}
	}
}

// du : un déclenchement à traiter.
type du struct {
	s        modele.Scenario
	rang     int // ordre de déclaration
	libelle  string
	prevueLe time.Time
	presence bool
}

// Examiner traite les déclencheurs atteints, un scénario à la fois, dans
// l'ordre des heures prévues. Appelée par la seule boucle (et les tests).
func (m *Moteur) Examiner(ctx context.Context) {
	maintenant := m.o.Maintenant()
	var dus []du
	_, sure := m.o.Calendrier.Phase()
	switch {
	case !sure:
	case m.curseur.IsZero():
		m.demarrer(maintenant)
	case maintenant.After(m.curseur):
		dus = m.echus(m.curseur, maintenant)
		m.curseur = maintenant
	}
	if p := connue(m.o.Presence()); p != "" {
		if m.presence != "" && p != m.presence {
			dus = append(dus, m.deLaPresence(p, maintenant)...)
		}
		m.presence = p
	}
	slices.SortStableFunc(dus, func(a, b du) int {
		if c := a.prevueLe.Compare(b.prevueLe); c != 0 {
			return c
		}
		return a.rang - b.rang
	})
	// Deux déclencheurs d'un scénario au même instant : une seule exécution.
	dus = slices.CompactFunc(dus, func(a, b du) bool { return a.rang == b.rang && a.prevueLe.Equal(b.prevueLe) })
	for _, d := range dus {
		if ctx.Err() != nil {
			return
		}
		m.declencher(ctx, d)
	}
}

// echus : les échéances horaires de ]de, a] des scénarios actifs.
func (m *Moteur) echus(de, a time.Time) []du {
	var out []du
	for i, s := range m.o.Scenarios {
		if !m.actif(s.ID) {
			continue
		}
		for _, d := range s.Quand {
			for _, t := range m.o.Calendrier.Echeances(d, de, a) {
				out = append(out, du{s: s, rang: i, libelle: d.Libelle(), prevueLe: t})
			}
		}
	}
	return out
}

func (m *Moteur) deLaPresence(presence string, maintenant time.Time) []du {
	var out []du
	for i, s := range m.o.Scenarios {
		for _, d := range s.Quand {
			if d.Presence == presence && m.actif(s.ID) {
				out = append(out, du{s: s, rang: i, libelle: d.Libelle(), prevueLe: maintenant.UTC(), presence: true})
			}
		}
	}
	return out
}

// demarrer, à la première heure sûre : les échéances passées pendant l'arrêt
// sont journalisées, jamais exécutées (E03-REQ-54).
func (m *Moteur) demarrer(maintenant time.Time) {
	m.curseur = maintenant
	var manques []du
	for i, s := range m.o.Scenarios {
		e := m.etat(s.ID)
		if e.VuDepuis.IsZero() {
			m.modifier(s.ID, func(e *etats.Scenario) { e.VuDepuis = maintenant.UTC() })
			continue
		}
		if e.Etat == modele.ScenarioInactif {
			continue
		}
		de := e.VuDepuis
		if e.Derniere != nil && e.Derniere.PrevueLe.After(de) {
			de = e.Derniere.PrevueLe
		}
		if limite := maintenant.Add(-memoire); de.Before(limite) {
			de = limite
		}
		for _, d := range s.Quand {
			for _, t := range m.o.Calendrier.Echeances(d, de, maintenant) {
				manques = append(manques, du{s: s, rang: i, libelle: d.Libelle(), prevueLe: t})
			}
		}
	}
	slices.SortStableFunc(manques, func(a, b du) int { return a.prevueLe.Compare(b.prevueLe) })
	for _, d := range manques {
		m.noter(d, issue{resultat: journal.ResultatEchec, motif: Manque})
	}
}

// issue d'un déclenchement.
type issue struct {
	resultat, motif string
	commandes       *int // équipements commandés ; absent sans exécution
	delaiMs         *float64
}

// declencheur en clair, d'après son libellé au journal.
func declencheur(libelle string) string {
	if valeur, ok := strings.CutPrefix(libelle, "presence:"); ok {
		if valeur == "presents" {
			return "retour à la maison"
		}
		return "départ de la maison"
	}
	return libelle
}

// annoncer écrit l'issue d'un déclenchement ; des conditions non remplies sont
// un cas normal, seul un échec est à voir.
func (m *Moteur) annoncer(nom string, i issue) {
	switch {
	case i.resultat == journal.ResultatSucces:
		m.o.Log.Info(nom + " : succès")
	case i.motif == ConditionsNonTenues:
		m.o.Log.Info(nom + " : " + commandes.Motif(i.motif))
	case i.motif == Manque:
		m.o.Log.Warn(nom + " : manqué")
	default:
		m.o.Log.Warn(nom + " : échec (" + commandes.Motif(i.motif) + ")")
	}
}

// noter écrit la ligne « scenario » et le dernier déclenchement (AD-15).
func (m *Moteur) noter(d du, i issue) {
	heure := m.o.Maintenant().UTC()
	prevue := d.prevueLe.UTC()
	e := journal.Entree{
		Heure: heure, Type: typeJournal, Origine: journal.Origine{Canal: canalRegle}, Nature: journal.NatureRegle,
		Action: actionExecution, ScenarioID: d.s.ID, Declencheur: d.libelle, PrevueLe: &prevue,
		Resultat: i.resultat, Motif: i.motif, DelaiMs: i.delaiMs,
	}
	if i.commandes != nil {
		e.Valeur = *i.commandes
	}
	m.o.Commandes.Journaliser(e)
	m.annoncer(d.s.Nom, i)
	m.modifier(d.s.ID, func(s *etats.Scenario) {
		s.Derniere = &modele.Execution{Declencheur: d.libelle, PrevueLe: prevue, Heure: heure, Resultat: i.resultat, Motif: i.motif}
	})
}

// remplies : les conditions au moment du lancement.
func (m *Moteur) remplies(c *modele.Conditions, maintenant time.Time) bool {
	if c == nil {
		return true
	}
	if c.Presence != "" && m.o.Presence() != c.Presence {
		return false
	}
	phase, sure := m.o.Calendrier.Phase()
	if len(c.Phases) > 0 && (!sure || !slices.Contains(c.Phases, phase)) {
		return false
	}
	return c.Avant == "" || sure && m.o.Calendrier.Avant(c.Minute, maintenant)
}

func (m *Moteur) declencher(ctx context.Context, d du) {
	// Désactivé depuis l'examen : plus rien.
	if !m.actif(d.s.ID) {
		return
	}
	debut := m.o.Maintenant()
	switch {
	case !d.presence && debut.Sub(d.prevueLe) > retardMax:
		m.noter(d, issue{resultat: journal.ResultatEchec, motif: Manque})
		return
	case !m.remplies(d.s.Si, debut):
		if d.presence { // un retour en pleine journée n'est pas un déclenchement
			m.o.Log.Info(d.s.Nom + " : sans objet, " + declencheur(d.libelle))
			return
		}
		m.noter(d, issue{resultat: journal.ResultatRefus, motif: ConditionsNonTenues})
		return
	}
	depart := time.Now()
	n, echec := m.agir(ctx, d.s)
	delai := commandes.Millisecondes(time.Since(depart))
	i := issue{resultat: journal.ResultatSucces, commandes: &n, delaiMs: &delai}
	if echec != "" {
		i.resultat, i.motif = journal.ResultatEchec, echec
	}
	m.noter(d, i)
}

// agir exécute les actions dans l'ordre ; une action en échec n'arrête pas les
// suivantes (E03-REQ-28). Renvoie le nombre d'équipements commandés et le
// motif d'échec, s'il y en a un.
func (m *Moteur) agir(ctx context.Context, s modele.Scenario) (n int, echec string) {
	// La commande partie se termine même à l'arrêt du hub.
	envoi := context.WithoutCancel(ctx)
	for _, a := range s.Actions {
		if ctx.Err() != nil {
			return n, commandes.Annulee
		}
		nb, motif := m.action(envoi, s.ID, a)
		n += nb
		if motif != "" && echec != commandes.JournalIndisponible {
			echec = motif
		}
	}
	return n, echec
}

func (m *Moteur) action(ctx context.Context, scenarioID string, a modele.Action) (int, string) {
	recu := m.o.Maintenant()
	depart := time.Now()
	entree := journal.Entree{
		Heure: recu, Type: actionCommande, Origine: journal.Origine{Canal: canalRegle}, Nature: journal.NatureRegle,
		Action: actionCommande, ScenarioID: scenarioID, EquipementID: a.EquipementID, GroupeID: a.GroupeID,
	}
	capacite, valeur := a.Commande()
	if a.Inverser {
		valeur = !m.allumee(a)
	}
	if n, ok := valeur.(int); ok {
		valeur = float64(n) // forme attendue d'une valeur lue en JSON
	}
	// La configuration garantit que la cible existe.
	equipement, groupe := m.equipements[a.EquipementID], m.groupes[a.GroupeID]
	commandable, ids := equipement.Commandable, []string{a.EquipementID}
	if a.GroupeID != "" {
		commandable, ids = groupe.Commandable, groupe.EquipementIDs
	}
	if a.SeulementAllumees {
		// AD-13 : tout ce qui n'est pas connu éteint.
		ids = slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
			return m.o.Commandes.Pilote.Etat(id).Etat[modele.Marche] == false
		})
		if len(ids) == 0 {
			return 0, ""
		}
	}
	v, refus := m.o.Commandes.Controler(&entree, capacite, valeur, commandable, "La cible n'a pas cette capacité commandable.")
	if refus != nil {
		return 0, motifScenario(refus.Motif)
	}
	if a.GroupeID != "" {
		equipements := make([]modele.Equipement, len(ids))
		for i, id := range ids {
			equipements[i] = m.equipements[id]
		}
		g, refus := m.o.Commandes.ExecuterGroupe(ctx, &entree, equipements, capacite, v, depart)
		switch {
		case refus != nil:
			return 0, motifScenario(refus.Motif)
		case g.EnEchec:
			return len(ids), commandes.MembresEnEchec
		}
		return len(ids), ""
	}
	_, _, _, refus = m.o.Commandes.Executer(ctx, &entree, equipement, capacite, v, depart)
	// Une lumière coupée au mur n'est pas un échec (E01 AD-21).
	if refus != nil && !(refus.Motif == commandes.Injoignable && equipement.Murale &&
		m.o.Commandes.Pilote.Etat(equipement.ID).Disponibilite == modele.Injoignable) {
		return 1, commandes.MembresEnEchec
	}
	return 1, ""
}

// allumee : au moins une lumière disponible de la cible est allumée. Une
// lumière coupée au mur garde un état ancien, elle ne compte pas.
func (m *Moteur) allumee(a modele.Action) bool {
	ids := []string{a.EquipementID}
	if a.GroupeID != "" {
		ids = m.groupes[a.GroupeID].EquipementIDs
	}
	return slices.ContainsFunc(ids, func(id string) bool {
		i := m.o.Commandes.Pilote.Etat(id)
		return i.Disponibilite == modele.Disponible && i.Etat[modele.Marche] == true
	})
}

func motifScenario(motif string) string {
	if motif == commandes.JournalIndisponible {
		return motif
	}
	return commandes.MembresEnEchec
}

func (m *Moteur) etat(id string) (e etats.Scenario) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.o.Depot.Lire(func(c *etats.Contenu) { e = c.Scenarios[id] })
	return e
}

func (m *Moteur) actif(id string) bool { return m.etat(id).Etat != modele.ScenarioInactif }

func (m *Moteur) modifier(id string, f func(*etats.Scenario)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.o.Depot.Modifier(func(c *etats.Contenu) {
		e := c.Scenarios[id]
		if e.Etat == "" {
			e.Etat = modele.ScenarioActif
		}
		f(&e)
		c.Scenarios[id] = e
	})
}

// Vue d'un scénario publié (E03-REQ-50).
type Vue struct {
	modele.Scenario
	Etat      string                `json:"etat"`
	Prochaine *modele.Declenchement `json:"prochaine,omitempty"`
	Derniere  *modele.Execution     `json:"derniere,omitempty"`
}

func (m *Moteur) vue(s modele.Scenario, maintenant time.Time) Vue {
	e := m.etat(s.ID)
	v := Vue{Scenario: s, Etat: modele.ScenarioActif, Derniere: e.Derniere}
	if e.Etat == modele.ScenarioInactif {
		v.Etat = e.Etat
		return v
	}
	for _, d := range s.Quand {
		t := m.o.Calendrier.Echeances(d, maintenant, maintenant.Add(horizon))
		if len(t) > 0 && (v.Prochaine == nil || t[0].Before(v.Prochaine.PrevueLe)) {
			v.Prochaine = &modele.Declenchement{Declencheur: d.Libelle(), PrevueLe: t[0]}
		}
	}
	return v
}

// Lister les scénarios dans l'ordre du fichier.
func (m *Moteur) Lister() []Vue {
	maintenant := m.o.Maintenant()
	out := make([]Vue, len(m.o.Scenarios))
	for i, s := range m.o.Scenarios {
		out[i] = m.vue(s, maintenant)
	}
	return out
}

// Existe indique si un scénario porte cet identifiant.
func (m *Moteur) Existe(id string) bool {
	return slices.ContainsFunc(m.o.Scenarios, func(s modele.Scenario) bool { return s.ID == id })
}

// Choisir active ou désactive un scénario ; réactiver ne rejoue rien
// (E03-REQ-51, AD-14).
func (m *Moteur) Choisir(id, valeur string) (Vue, error) {
	i := slices.IndexFunc(m.o.Scenarios, func(s modele.Scenario) bool { return s.ID == id })
	if i < 0 {
		return Vue{}, ErrInconnu
	}
	if valeur != modele.ScenarioActif && valeur != modele.ScenarioInactif {
		return Vue{}, ErrValeur
	}
	maintenant := m.o.Maintenant()
	if m.etat(id).Etat != valeur {
		_, sure := m.o.Calendrier.Phase()
		m.modifier(id, func(e *etats.Scenario) {
			if valeur == modele.ScenarioActif && e.Etat == modele.ScenarioInactif {
				// Sans heure sûre, la première heure sûre en fera le point de
				// départ : rien de l'inactivité n'est compté manqué.
				e.VuDepuis = time.Time{}
				if sure {
					e.VuDepuis = maintenant.UTC()
				}
			}
			e.Etat = valeur
		})
	}
	return m.vue(m.o.Scenarios[i], maintenant), nil
}
