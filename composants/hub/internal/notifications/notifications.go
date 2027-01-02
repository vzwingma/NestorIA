// Package notifications prévient les téléphones des administrateurs par
// Firebase (E06 AD-41 à AD-50). Le service compare régulièrement les alertes
// du registre à ce qui a déjà été envoyé : redémarrage, rattrapage après une
// coupure et reprise après un échec suivent ainsi le même chemin.
package notifications

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const echecEcriture = "écriture des téléphones impossible"

// CleMesure est la mesure technique du canal (AD-50).
const CleMesure = "notifications"

// Familles de notifications, aussi canaux Android (AD-42).
const (
	CanalOuvertures  = "ouvertures"
	CanalPannes      = "pannes"
	CanalASurveiller = "a_surveiller"
)

const (
	attentePannes = 2 * time.Minute
	heureResume   = 19
	repetition    = 24 * time.Hour
	oubli         = 90 * 24 * time.Hour
	repriseMin    = time.Minute
	repriseMax    = 15 * time.Minute
	delaiAlerte   = time.Hour
	verification  = 24 * time.Hour
	periode       = 5 * time.Second
	ancienne      = 5 * time.Minute // au-delà, la notification dit depuis quand
)

// Erreurs rendues à l'API.
var (
	ErrNonInscrit = errors.New("téléphone non inscrit")
	ErrRefuse     = errors.New("envoi refusé")
)

// Appareil est un téléphone inscrit, sans son adresse d'envoi.
type Appareil struct {
	ID      string    `json:"id"`
	Actives bool      `json:"actives"`
	VuLe    time.Time `json:"vuLe"`
}

// Options du service.
type Options struct {
	Compte  *Compte // nil : envoi non réglé
	URL     string  // vide : URLFirebase
	Chemin  string
	Alertes *alertes.Registre
	Fuseau  *time.Location
	// Admis dit si cette personne reçoit les alertes (E06-REQ-93) ; nil : toutes.
	Admis func(sujet string) bool
	// Noms des équipements et présence, pour les passages (E03 AD-49) ; Vide nil :
	// jamais.
	Noms modele.Noms
	Vide func() bool
	Log  *slog.Logger

	// Réglages des tests ; zéro : valeurs de la conception.
	Periode       time.Duration
	AttentePannes time.Duration
	Maintenant    func() time.Time
}

// Service des notifications.
type Service struct {
	o  Options
	fb *firebase

	mu sync.Mutex // contenu, mesure et reprises
	c  contenu
	// État de la mesure (AD-50).
	injoignable    bool
	depuis, miseAJ time.Time
	echecDepuis    time.Time
	dernierContact time.Time
	// Reprise par téléphone après un échec (AD-43).
	reprise  map[string]time.Time
	delai    map[string]time.Duration
	internet bool // internet coupé au tour précédent
}

// Nouveau prépare le service ; Surveiller l'anime.
func Nouveau(o Options) *Service {
	if o.URL == "" {
		o.URL = URLFirebase
	}
	if o.Periode == 0 {
		o.Periode = periode
	}
	if o.AttentePannes == 0 {
		o.AttentePannes = attentePannes
	}
	if o.Maintenant == nil {
		o.Maintenant = time.Now
	}
	if o.Fuseau == nil {
		o.Fuseau = time.Local
	}
	s := &Service{o: o, c: lireContenu(o.Chemin, o.Log), reprise: map[string]time.Time{}, delai: map[string]time.Duration{}}
	s.depuis = o.Maintenant()
	if o.Compte != nil {
		s.fb = &firebase{compte: o.Compte, base: strings.TrimRight(o.URL, "/"), client: &http.Client{}}
	}
	return s
}

// Reglees dit si la clé Firebase est présente.
func (s *Service) Reglees() bool { return s.fb != nil }

// Appareils liste les téléphones inscrits.
func (s *Service) Appareils() []Appareil {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Appareil{}
	for _, t := range s.c.Telephones {
		out = append(out, t.vue())
	}
	return out
}

func (t *telephone) vue() Appareil { return Appareil{ID: t.ID, Actives: t.Actives, VuLe: t.VuLe} }

func (s *Service) trouver(id string) *telephone {
	for _, t := range s.c.Telephones {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Inscrire ajoute un téléphone, renouvelle son adresse ou le coupe (AD-46).
func (s *Service) Inscrire(id, adresse string, actives bool, sujet string) (Appareil, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maintenant := s.o.Maintenant().UTC()
	t := s.trouver(id)
	// Une même adresse sur un autre identifiant : application réinstallée.
	s.c.Telephones = slices.DeleteFunc(s.c.Telephones, func(a *telephone) bool { return a.ID != id && a.Adresse == adresse })
	if t == nil {
		t = &telephone{ID: id, InscritLe: maintenant}
		s.c.Telephones = append(s.c.Telephones, t)
	} else if !t.Actives && actives {
		t.InscritLe = maintenant // pas de rattrapage de ce qui a été coupé
	}
	t.Adresse, t.Actives, t.Sujet, t.VuLe = adresse, actives, sujet, maintenant
	return t.vue(), ecrireContenu(s.o.Chemin, s.c)
}

// Essayer envoie une notification d'essai à un téléphone.
func (s *Service) Essayer(ctx context.Context, id string) error {
	s.mu.Lock()
	t := s.trouver(id)
	var adresse string
	if t != nil {
		adresse = t.Adresse
	}
	s.mu.Unlock()
	if t == nil {
		return ErrNonInscrit
	}
	err := s.fb.envoyer(ctx, message{Adresse: adresse, Titre: "Essai NestorIA", Corps: "Les notifications arrivent sur ce téléphone.",
		Canal: CanalPannes, Etiquette: "essai"})
	s.noter("essai", err)
	if errors.Is(err, errInconnu) {
		s.retirer(id, "inconnu de Firebase")
	}
	if err != nil {
		return ErrRefuse
	}
	return nil
}

// Annonce est un texte envoyé tout de suite, hors des alertes.
type Annonce struct {
	// Etiquette : une annonce remplace la précédente de même étiquette.
	Titre, Corps, Etiquette string
	Sonore                  bool
	Pour                    func(sujet string) bool
}

// Annoncer envoie un texte aux téléphones actifs des personnes visées, et rend
// le nombre d'envois acceptés. Un échec n'est pas retenté.
func (s *Service) Annoncer(ctx context.Context, a Annonce) int {
	if s.fb == nil {
		return 0
	}
	m := message{Titre: a.Titre, Corps: a.Corps, Etiquette: a.Etiquette, Canal: CanalASurveiller, Silencieux: true}
	if a.Sonore {
		m.Canal, m.Silencieux = CanalOuvertures, false
	}
	adresses := map[string]string{}
	s.mu.Lock()
	for _, t := range s.c.Telephones {
		if t.Actives && a.Pour(t.Sujet) && (s.o.Admis == nil || s.o.Admis(t.Sujet)) {
			adresses[t.ID] = t.Adresse
		}
	}
	s.mu.Unlock()
	envoyees := 0
	for id, adresse := range adresses {
		m.Adresse = adresse
		err := s.fb.envoyer(ctx, m)
		s.noter("annonce", err)
		if errors.Is(err, errInconnu) {
			s.retirer(id, "inconnu de Firebase")
		}
		if err == nil {
			envoyees++
		}
	}
	return envoyees
}

// Mesures donne l'état du canal ; vide sans clé Firebase (AD-50).
func (s *Service) Mesures() []modele.Mesure {
	if s.fb == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m := modele.Mesure{Cle: CleMesure, Nom: "Notifications", Etat: "normale"}
	if s.injoignable {
		m.Etat = "injoignable"
	}
	depuis := s.depuis.UTC()
	m.Depuis = &depuis
	if !s.miseAJ.IsZero() {
		t := s.miseAJ.UTC()
		m.MisAJour = &t
	}
	return []modele.Mesure{m}
}

// noter met à jour la mesure et écrit le résultat d'un envoi dans les logs ;
// jamais l'adresse ni la clé.
func (s *Service) noter(quoi string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maintenant := s.o.Maintenant()
	s.miseAJ, s.dernierContact = maintenant, maintenant
	refus := err != nil && !errors.Is(err, errInconnu)
	if refus != s.injoignable {
		s.injoignable, s.depuis = refus, maintenant
	}
	if !refus {
		s.echecDepuis = time.Time{}
	} else if s.echecDepuis.IsZero() {
		s.echecDepuis = maintenant
	}
	if err != nil {
		s.o.Log.Warn("envoi « "+quoi+" » non fait", "erreur", err)
	}
}

func (s *Service) retirer(id, raison string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.c.Telephones = slices.DeleteFunc(s.c.Telephones, func(t *telephone) bool { return t.ID == id })
	s.o.Log.Info("téléphone oublié : " + raison)
	if err := ecrireContenu(s.o.Chemin, s.c); err != nil {
		s.o.Log.Error(echecEcriture, "erreur", err)
	}
}

// Surveiller envoie ce qui doit l'être, jusqu'à l'arrêt. Sans clé, il referme
// seulement une alerte conservée.
func (s *Service) Surveiller(ctx context.Context) {
	cible := &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}
	if s.fb == nil {
		s.o.Alertes.Resoudre(alertes.NotificationsEnEchec, cible)
		return
	}
	t := time.NewTicker(s.o.Periode)
	defer t.Stop()
	for {
		s.tour(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// tour fait un passage : vérification de la clé, envois, alerte du canal.
func (s *Service) tour(ctx context.Context) {
	maintenant := s.o.Maintenant()
	s.verifierCle(ctx, maintenant)
	coupe := s.o.Alertes.EstOuverte(alertes.InternetCoupe, &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox})
	s.mu.Lock()
	if s.internet && !coupe { // retour d'internet : on réessaie tout de suite
		clear(s.reprise)
		clear(s.delai)
	}
	s.internet = coupe
	if coupe { // une coupure d'internet n'est pas un échec du canal
		s.echecDepuis = time.Time{}
	}
	s.c.Telephones = slices.DeleteFunc(s.c.Telephones, func(t *telephone) bool { return maintenant.Sub(t.VuLe) > oubli })
	var ids []string
	for _, t := range s.c.Telephones {
		if s.o.Admis != nil && !s.o.Admis(t.Sujet) {
			continue
		}
		if maintenant.After(s.reprise[t.ID]) || maintenant.Equal(s.reprise[t.ID]) {
			ids = append(ids, t.ID)
		}
	}
	s.mu.Unlock()
	liste := s.o.Alertes.Toutes()
	slices.Reverse(liste) // de la plus ancienne à la plus récente
	for _, id := range ids {
		s.servir(ctx, id, liste, maintenant)
	}
	s.signaler(maintenant)
}

// verifierCle interroge Google au démarrage, puis une fois par jour sans
// envoi, et toutes les 15 minutes tant que le canal est en échec.
func (s *Service) verifierCle(ctx context.Context, maintenant time.Time) {
	s.mu.Lock()
	attente := verification
	if s.injoignable {
		attente = repriseMax
	}
	a := s.dernierContact.IsZero() || maintenant.Sub(s.dernierContact) >= attente
	s.mu.Unlock()
	if !a {
		return
	}
	_, err := s.fb.acces(ctx, true)
	if ctx.Err() == nil {
		s.noter("vérification de la clé", err)
	}
}

// signaler ouvre l'alerte après une heure d'échec avec internet en marche.
func (s *Service) signaler(maintenant time.Time) {
	s.mu.Lock()
	injoignable, depuis := s.injoignable, s.echecDepuis
	s.mu.Unlock()
	cible := &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}
	switch {
	case !injoignable:
		s.o.Alertes.Resoudre(alertes.NotificationsEnEchec, cible)
	case !depuis.IsZero() && maintenant.Sub(depuis) >= delaiAlerte:
		s.o.Alertes.Ouvrir(alertes.NotificationsEnEchec, cible, "Les notifications ne partent plus : les téléphones ne sont pas prévenus.")
	}
}

// lot est une notification à envoyer et les alertes qu'elle couvre.
type lot struct {
	m       message
	alertes []alertes.Alerte
	// termine : la notification remplace par « Terminé ».
	termine bool
	// resume : passage de 19 h que ce lot accomplit.
	resume time.Time
}

// servir prépare puis envoie ce qu'un téléphone attend.
func (s *Service) servir(ctx context.Context, id string, liste []alertes.Alerte, maintenant time.Time) {
	s.mu.Lock()
	t := s.trouver(id)
	if t == nil {
		s.mu.Unlock()
		return
	}
	adresse := t.Adresse
	lots, change := s.preparer(t, liste, maintenant)
	if change {
		if err := ecrireContenu(s.o.Chemin, s.c); err != nil {
			s.o.Log.Error(echecEcriture, "erreur", err)
		}
	}
	s.mu.Unlock()
	for _, l := range lots {
		l.m.Adresse = adresse
		err := s.fb.envoyer(ctx, l.m)
		if ctx.Err() != nil {
			return
		}
		s.noter(l.m.Canal, err)
		switch {
		case errors.Is(err, errInconnu):
			s.retirer(id, "inconnu de Firebase")
			return
		case err != nil:
			s.retarder(id, maintenant)
			return
		}
		s.retenir(id, l, maintenant)
	}
}

func (s *Service) retarder(id string, maintenant time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := min(max(2*s.delai[id], repriseMin), repriseMax)
	s.delai[id], s.reprise[id] = d, maintenant.Add(d)
}

// retenir enregistre un envoi réussi : un redémarrage ne le refait pas.
func (s *Service) retenir(id string, l lot, maintenant time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.delai, id)
	delete(s.reprise, id)
	t := s.trouver(id)
	if t == nil {
		return
	}
	if !l.resume.IsZero() {
		t.ResumeLe = l.resume
	}
	for _, a := range l.alertes {
		e := envoi{Etiquette: l.m.Etiquette, Message: a.Message, Rappels: nombreRappels(a), Termine: l.termine}
		t.Envois[a.ID] = e
		if !l.termine {
			t.Conditions[condition(a)] = maintenant.UTC()
		}
	}
	s.o.Log.Info("notification « " + l.m.Canal + " » envoyée : " + strconv.Itoa(len(l.alertes)) + " alerte(s)")
	if err := ecrireContenu(s.o.Chemin, s.c); err != nil {
		s.o.Log.Error(echecEcriture, "erreur", err)
	}
}

func condition(a alertes.Alerte) string {
	if a.Cible == nil {
		return a.Type
	}
	return a.Type + "|" + a.Cible.Genre + "|" + a.Cible.ID
}

func nombreRappels(a alertes.Alerte) int {
	if a.Rappels == nil {
		return 0
	}
	return a.Rappels.Nombre
}

// famille d'une alerte ; vide : jamais notifiée.
func famille(a alertes.Alerte) string {
	switch {
	case a.Type == alertes.NotificationsEnEchec:
		return ""
	case a.Type == alertes.OuvertureOubliee, a.Type == alertes.OuvertureMaisonVide:
		return CanalOuvertures
	case alertes.Gravite(a.Type) == alertes.Alarme:
		return CanalASurveiller
	}
	return CanalPannes
}

// preparer compare les alertes à ce que le téléphone a reçu. Le verrou est
// tenu ; change dit qu'il faut écrire le fichier.
func (s *Service) preparer(t *telephone, liste []alertes.Alerte, maintenant time.Time) (lots []lot, change bool) {
	if t.Envois == nil {
		t.Envois = map[string]envoi{}
	}
	if t.Conditions == nil {
		t.Conditions = map[string]time.Time{}
	}
	connues := map[string]alertes.Alerte{}
	for _, a := range liste {
		connues[a.ID] = a
	}
	for id := range t.Envois { // élaguées du registre
		if _, ok := connues[id]; !ok {
			delete(t.Envois, id)
			change = true
		}
	}
	for c, le := range t.Conditions {
		if maintenant.Sub(le) >= repetition {
			delete(t.Conditions, c)
			change = true
		}
	}
	if !t.Actives {
		return nil, change
	}
	lots = append(terminees(t, liste), s.passages(t, liste, maintenant)...)
	attendues := map[string][]alertes.Alerte{}
	for _, a := range liste {
		if a.Type == alertes.OuvertureMaisonVide {
			continue // voir passages
		}
		f := famille(a)
		e, envoyee := t.Envois[a.ID]
		// Chaque rappel remplace la notification et sonne de nouveau (AD-44).
		rappel := envoyee && nombreRappels(a) > e.Rappels
		if (envoyee && !rappel) || f == "" || a.Etat != alertes.Ouverte || a.OuverteLe.Before(t.InscritLe) {
			continue
		}
		if _, repetee := t.Conditions[condition(a)]; repetee && f != CanalOuvertures {
			continue
		}
		attendues[f] = append(attendues[f], a)
	}
	for _, a := range attendues[CanalOuvertures] {
		lots = append(lots, s.lot(CanalOuvertures, []alertes.Alerte{a}, maintenant))
	}
	if p := attendues[CanalPannes]; len(p) > 0 && maintenant.Sub(p[0].OuverteLe) >= s.o.AttentePannes {
		lots = append(lots, s.lot(CanalPannes, p, maintenant))
	}
	// Résumé : un seul passage par jour, à partir de 19 h.
	ici := maintenant.In(s.o.Fuseau)
	heure := time.Date(ici.Year(), ici.Month(), ici.Day(), heureResume, 0, 0, 0, s.o.Fuseau)
	if !ici.Before(heure) && t.ResumeLe.Before(heure) {
		if a := attendues[CanalASurveiller]; len(a) > 0 {
			// Le passage n'est retenu qu'après l'envoi : un échec est retenté.
			l := s.lot(CanalASurveiller, a, maintenant)
			l.resume = heure.UTC()
			lots = append(lots, l)
		} else {
			t.ResumeLe, change = heure.UTC(), true
		}
	}
	return lots, change
}

// terminees : quand toutes les alertes d'une notification sont résolues, un
// envoi de même étiquette la remplace, sans son (AD-43).
func terminees(t *telephone, liste []alertes.Alerte) []lot {
	var etiquettes []string
	groupes := map[string][]alertes.Alerte{}
	ouvertes := map[string]bool{}
	for _, a := range liste {
		e, ok := t.Envois[a.ID]
		if !ok || e.Termine || a.Type == alertes.OuvertureMaisonVide {
			continue
		}
		if _, vu := groupes[e.Etiquette]; !vu {
			etiquettes = append(etiquettes, e.Etiquette)
		}
		groupes[e.Etiquette] = append(groupes[e.Etiquette], a)
		ouvertes[e.Etiquette] = ouvertes[e.Etiquette] || a.Etat == alertes.Ouverte
	}
	var lots []lot
	for _, et := range etiquettes {
		if ouvertes[et] {
			continue
		}
		var lignes []string
		for _, a := range groupes[et] {
			lignes = append(lignes, t.Envois[a.ID].Message)
		}
		lots = append(lots, lot{termine: true, alertes: groupes[et], m: message{
			Titre: "Terminé", Corps: strings.Join(lignes, "\n"), AlerteID: groupes[et][0].ID,
			Canal: CanalASurveiller, Etiquette: et, Silencieux: true,
		}})
	}
	return lots
}

// lot rédige la notification d'alertes d'une même famille (AD-45) : les
// messages des alertes, sans nom de personne ni jeton.
func (s *Service) lot(canal string, a []alertes.Alerte, maintenant time.Time) lot {
	var lignes []string
	for _, x := range a {
		ligne := x.Message
		depuis := x.OuverteLe
		if x.Depuis != nil { // heure de l'ouverture, pas celle de l'alerte
			depuis = *x.Depuis
		}
		if maintenant.Sub(depuis) >= ancienne {
			ligne += " (depuis " + depuis.In(s.o.Fuseau).Format("15:04") + ")"
		}
		lignes = append(lignes, ligne)
	}
	m := message{Corps: strings.Join(lignes, "\n"), AlerteID: a[0].ID, Canal: canal, Etiquette: a[0].ID}
	switch canal {
	case CanalOuvertures:
		m.Titre = "Ouverture oubliée"
	case CanalPannes:
		m.Titre = "Panne dans la maison"
		if len(a) > 1 {
			m.Titre = strconv.Itoa(len(a)) + " pannes dans la maison"
		}
	default:
		m.Titre, m.Silencieux = "À surveiller", true
	}
	return lot{m: m, alertes: a}
}
