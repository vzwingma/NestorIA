// Package linky relève chaque matin la consommation d'électricité chez Conso
// API, la garde dans MongoDB Atlas et l'additionne à la demande (E08 AD-1 à
// AD-7). Conso API bloque pour des mois une adresse trop bavarde : le hub
// n'envoie jamais plus de trois requêtes par jour, l'une après l'autre.
package linky

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// États de la mesure « linky ».
const (
	normale  = "normale"
	enRetard = "en_retard"
	refuse   = "refuse"
)

const (
	periode      = time.Minute
	joursCourbe  = 7   // le plus que Conso API accepte
	joursLot     = 365 // totaux par jour d'un lot du passé (AD-3)
	moisPasse    = 36
	delaiReprise = 3 * time.Hour
	delaiRetard  = 3 // jours sans jour nouveau
	// grace laissée au relevé avant l'alerte : après son heure, le démarrage du
	// hub ou le retour d'internet.
	grace        = time.Hour
	attenteEchec = 10 * time.Minute // base muette ou carnet impossible à écrire
	baseMax      = 30 * time.Second
)

// Bornes des jours connus, AAAA-MM-JJ ; vides sans donnée.
type Bornes struct{ Premiere, Derniere, DetailDepuis string }

// Base garde un document par jour ; ranger deux fois le même n'en garde qu'un.
type Base interface {
	// Repondre dit si la base est prête à recevoir (AD-2).
	Repondre(ctx context.Context) error
	RangerDetail(ctx context.Context, jours []Jour) error
	RangerTotaux(ctx context.Context, jours []Jour) error
	Lire(ctx context.Context, de, a string, detail bool) ([]Jour, error)
	Bornes(ctx context.Context) (Bornes, error)
}

// Options du service.
type Options struct {
	// Acces à Conso API : nil s'il n'est pas réglé ; rien n'est alors relevé.
	Acces   *Acces
	Adresse string // vide : Conso API ; un faux dans les tests
	// Base : nil si l'historique n'est pas réglé.
	Base    Base
	Tarifs  []modele.Tarif
	Fuseau  *time.Location
	Alertes *alertes.Registre
	Chemin  string // carnet des requêtes
	// EcrireFichier remplace un fichier d'un coup (0600).
	EcrireFichier func(chemin string, contenu []byte) error
	Horloge       func() time.Time
	Synchronisee  func() (bool, error)
	Log           *slog.Logger
}

// Service du relevé et de la lecture.
type Service struct {
	o       Options
	client  *client
	demarre time.Time
	lecture chan struct{} // une lecture à la fois sur le Pi (E05 AD-75)

	// Réservés à la boucle du relevé.
	carnet       *carnet
	sure         bool      // l'horloge a été synchronisée depuis le démarrage
	pasAvant     time.Time // après une base muette ou un carnet impossible à écrire
	dernierEchec string
	sansInternet time.Time

	mu       sync.Mutex
	etat     string
	depuis   time.Time
	misAJour *time.Time

	annuler context.CancelFunc
	boucle  sync.WaitGroup
}

var (
	cible    = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureLinky}
	internet = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
)

// Nouveau prépare le service, sans rien envoyer. Sans accès ou sans base, une
// alerte conservée ne resterait pas ouverte : elle est résolue.
func Nouveau(o Options) *Service {
	if o.Horloge == nil {
		o.Horloge = time.Now
	}
	if o.Adresse == "" {
		o.Adresse = Adresse
	}
	s := &Service{o: o, demarre: o.Horloge(), lecture: make(chan struct{}, 1), etat: normale, depuis: o.Horloge()}
	if !s.actif() {
		if o.Acces != nil {
			o.Log.Warn("Linky réglé sans l'historique : aucun relevé")
		}
		o.Alertes.Resoudre(alertes.LinkyRefuse, cible)
		o.Alertes.Resoudre(alertes.LinkyEnRetard, cible)
		return s
	}
	s.client = nouveauClient(o.Acces, o.Adresse)
	var err error
	if s.carnet, err = lireCarnet(o.Chemin); err != nil {
		o.Log.Warn("carnet du Linky illisible : prochain relevé demain")
	}
	if s.carnet != nil {
		s.misAJour = s.carnet.RangeLe
		s.publier(s.demarre)
	}
	return s
}

func (s *Service) actif() bool { return s.o.Acces != nil && s.o.Base != nil }

// Demarrer lance la boucle, sans attendre ni la base ni internet (INV-1).
func (s *Service) Demarrer() {
	if !s.actif() {
		return
	}
	ctx, annuler := context.WithCancel(context.Background())
	s.annuler = annuler
	s.boucle.Go(func() {
		t := time.NewTicker(periode)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.Tour(ctx)
			}
		}
	})
}

// Arreter coupe la requête en cours, déjà comptée, et attend la fin.
func (s *Service) Arreter() {
	if s.annuler != nil {
		s.annuler()
		s.boucle.Wait()
	}
}

// Mesures donne l'état du relevé ; aucune s'il n'est pas réglé (AD-7).
func (s *Service) Mesures() []modele.Mesure {
	if !s.actif() {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	depuis := s.depuis.UTC()
	return []modele.Mesure{{Cle: modele.MesureLinky, Nom: "Linky", Etat: s.etat, Depuis: &depuis, MisAJour: s.misAJour}}
}

// Tour fait au plus une requête, si c'est l'heure, puis tient l'alerte et la
// mesure. La boucle l'appelle chaque minute.
func (s *Service) Tour(ctx context.Context) {
	maintenant := s.o.Horloge().In(s.o.Fuseau)
	if !s.sure { // une heure fausse compterait mal les jours
		ok, err := s.o.Synchronisee()
		if err != nil || !ok {
			return
		}
		s.sure = true
	}
	minuit := time.Date(maintenant.Year(), maintenant.Month(), maintenant.Day(), 0, 0, 0, 0, s.o.Fuseau)
	if !s.ouvrirJournee(minuit) {
		return
	}
	coupe := s.o.Alertes.EstOuverte(alertes.InternetCoupe, internet)
	if coupe {
		s.sansInternet = maintenant
	}
	if !coupe && !maintenant.Before(s.pasAvant) {
		if requete := s.carnet.prochaine(maintenant, minuit); requete != "" {
			s.traiter(ctx, requete, maintenant, minuit)
		}
	}
	if ctx.Err() == nil {
		s.surveiller(maintenant, minuit, coupe)
	}
}

// ouvrirJournee remet le compte à zéro quand le jour change, jamais autrement :
// une horloge qui recule n'ouvre aucun droit.
func (s *Service) ouvrirJournee(minuit time.Time) bool {
	aujourdhui := minuit.Format(time.DateOnly)
	if s.carnet == nil {
		c, err := nouveauCarnet(aujourdhui)
		if err != nil {
			return false
		}
		s.carnet = c
		s.garder()
	}
	if aujourdhui > s.carnet.Jour {
		s.carnet.Jour, s.carnet.Envoyees, s.carnet.RepriseLe, s.carnet.Reussi = aujourdhui, nil, nil, false
	}
	return aujourdhui == s.carnet.Jour
}

func (s *Service) garder() bool {
	data, err := json.Marshal(s.carnet)
	if err == nil {
		err = s.o.EcrireFichier(s.o.Chemin, append(data, '\n'))
	}
	if err != nil {
		s.echec("carnet du Linky impossible à écrire", err)
	}
	return err == nil
}

// echec : une panne qui dure n'est dite qu'une fois.
func (s *Service) echec(quoi string, err error) {
	if dit := quoi + err.Error(); dit != s.dernierEchec {
		s.dernierEchec = dit
		s.o.Log.Warn(quoi, "erreur", err)
	}
}

// compter écrit la requête sur le disque avant qu'elle parte (AD-2) ; sans
// écriture, elle ne part pas.
func (s *Service) compter(requete string, maintenant time.Time) bool {
	avant := s.carnet
	s.carnet = avant.copie()
	s.carnet.Envoyees = append(s.carnet.Envoyees, requete)
	switch requete {
	case releve:
		le := maintenant.Add(delaiReprise)
		s.carnet.RepriseLe = &le
	case reprise:
		s.carnet.RepriseLe = nil
	}
	if s.garder() {
		return true
	}
	s.carnet = avant
	return false
}

func (s *Service) traiter(ctx context.Context, requete string, maintenant, minuit time.Time) {
	borne, fin := context.WithTimeout(ctx, baseMax)
	err := s.o.Base.Repondre(borne)
	fin()
	if err != nil {
		if ctx.Err() == nil {
			s.echec("relevé du Linky remis : la base ne répond pas", err)
			s.pasAvant = maintenant.Add(attenteEchec)
		}
		return
	}
	if !s.compter(requete, maintenant) {
		s.pasAvant = maintenant.Add(attenteEchec)
		return
	}
	switch {
	case requete != lot:
		err = s.relever(ctx, requete, maintenant, minuit)
	case len(s.carnet.Trous) > 0:
		err = s.boucher(ctx)
	default:
		err = s.remonter(ctx, minuit)
	}
	if ctx.Err() != nil {
		return
	}
	s.noterRefus(err, requete)
	if err != nil {
		s.echec("relevé du Linky impossible", err)
	} else {
		s.dernierEchec = ""
	}
	s.garder()
}

// noterRefus : après un jeton ou une demande refusés, il ne sert à rien
// d'essayer encore avant le lendemain (AD-1).
func (s *Service) noterRefus(err error, requete string) {
	var r *refusAPI
	switch {
	case !errors.As(err, &r):
	case r.acces():
		s.carnet.Refuse = true
		s.carnet.RepriseLe = nil
		s.o.Alertes.Ouvrir(alertes.LinkyRefuse, cible,
			"Conso API refuse le jeton du Linky : il a peut-être expiré. La consommation n'est plus relevée.")
	case r.statut == http.StatusBadRequest && requete == releve:
		s.carnet.RepriseLe = nil
	}
}

// demander envoie une requête ; une réponse prouve que le jeton est admis.
func (s *Service) demander(ctx context.Context, mesure, de, a string) ([]point, error) {
	points, err := s.client.demander(ctx, mesure, de, a)
	if err == nil {
		s.carnet.Refuse = false
		s.o.Alertes.Resoudre(alertes.LinkyRefuse, cible)
	}
	return points, err
}

// relever lit les 7 jours qui finissent hier (AD-1).
func (s *Service) relever(ctx context.Context, requete string, maintenant, minuit time.Time) error {
	de := minuit.AddDate(0, 0, -joursCourbe)
	jours, err := s.lireCourbe(ctx, de, minuit)
	if err != nil {
		return err
	}
	if len(jours) == 0 {
		return errors.New("Enedis n'a publié aucun des 7 derniers jours")
	}
	c := s.carnet
	debut := de.Format(time.DateOnly)
	if c.Passe.Avant == "" {
		c.Passe, c.Suite = passe{Avant: debut, Taille: joursLot}, debut
	}
	c.suivre(debut, jours)
	dernier := jours[len(jours)-1]
	le := maintenant.UTC()
	c.RangeLe = &le
	complete := dernier.Date == minuit.AddDate(0, 0, -1).Format(time.DateOnly) && dernier.Wh != nil
	if complete {
		c.RepriseLe = nil
	}
	c.Reussi = complete || requete == reprise
	s.o.Log.Info("consommation relevée", "jours", len(jours), "dernier", dernier.Date, "veille complète", complete)
	return nil
}

// suivre note en trou les jours sortis de la semaine relue sans être complets,
// avance jusqu'au premier jour incomplet, et retient le dernier jour complet.
func (c *carnet) suivre(debut string, jours []Jour) {
	if c.Suite < debut {
		c.Trous = append(c.Trous, trou{De: c.Suite, A: debut})
		c.Suite = debut
	}
	for _, j := range jours {
		if j.Wh == nil {
			continue
		}
		if j.Date == c.Suite {
			c.Suite = lendemain(j.Date)
		}
		if j.Date > c.Dernier {
			c.Dernier, c.ArriveLe = j.Date, c.Jour
		}
	}
}

func lendemain(date string) string {
	t, _ := time.Parse(time.DateOnly, date)
	return t.AddDate(0, 0, 1).Format(time.DateOnly)
}

func (s *Service) lireCourbe(ctx context.Context, de, a time.Time) ([]Jour, error) {
	points, err := s.demander(ctx, courbe, de.Format(time.DateOnly), a.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	jours := joursDe(points, de, a)
	ctx, fin := context.WithTimeout(ctx, baseMax)
	defer fin()
	return jours, s.o.Base.RangerDetail(ctx, jours)
}

// sansDonnee : Enedis refuse la période, ou n'y a rien.
func sansDonnee(err error) bool {
	var r *refusAPI
	return errors.As(err, &r) && (r.statut == http.StatusBadRequest || r.statut == http.StatusNotFound)
}

// boucher relit 7 jours du premier trou (AD-3) : le détail, puis le lendemain
// les seuls totaux s'il n'est pas venu en entier. Une période refusée est
// passée : elle ne bloque pas la suite.
func (s *Service) boucher(ctx context.Context) error {
	t := s.carnet.Trous[0]
	de, err := time.ParseInLocation(time.DateOnly, t.De, s.o.Fuseau)
	if err != nil {
		return err
	}
	a := de.AddDate(0, 0, joursCourbe)
	if fin, err := time.ParseInLocation(time.DateOnly, t.A, s.o.Fuseau); err == nil && fin.Before(a) {
		a = fin
	}
	jusque := a.Format(time.DateOnly)
	var jours []Jour
	if t.Total {
		jours, err = s.lireTotaux(ctx, t.De, jusque)
	} else {
		jours, err = s.lireCourbe(ctx, de, a)
	}
	if err != nil && !sansDonnee(err) {
		return err
	}
	s.o.Log.Info("jours manqués relus", "depuis", t.De, "retrouvés", len(jours))
	reste := s.carnet.Trous[1:]
	if !t.Total && !complets(jours, t.De, jusque) {
		reste = append([]trou{{De: t.De, A: jusque, Total: true}}, reste...)
	}
	if jusque < t.A {
		reste = append([]trou{{De: jusque, A: t.A, Total: t.Total}}, reste...)
	}
	s.carnet.Trous = reste
	return nil
}

// complets : chaque jour de « de » à « a » (exclu) a son total.
func complets(jours []Jour, de, a string) bool {
	for _, j := range jours {
		if j.Date == de && j.Wh != nil {
			de = lendemain(de)
		}
	}
	return de >= a
}

func (s *Service) lireTotaux(ctx context.Context, de, a string) ([]Jour, error) {
	points, err := s.demander(ctx, totaux, de, a)
	if err != nil {
		return nil, err
	}
	jours := totauxDe(points, de, a)
	ctx, fin := context.WithTimeout(ctx, baseMax)
	defer fin()
	return jours, s.o.Base.RangerTotaux(ctx, jours)
}

// remonter reprend un lot de totaux par jour, du plus récent au plus ancien
// (AD-3). Un lot refusé est retenté le lendemain, moitié moins long, jusqu'à
// une semaine : Enedis refuse d'un bloc une période qui commence trop tôt.
func (s *Service) remonter(ctx context.Context, minuit time.Time) error {
	p := &s.carnet.Passe
	a, err := time.Parse(time.DateOnly, p.Avant)
	if err != nil {
		return err
	}
	limite, err := time.Parse(time.DateOnly, minuit.AddDate(0, -moisPasse, 0).Format(time.DateOnly))
	if err != nil {
		return err
	}
	debut := a.AddDate(0, 0, -p.Taille)
	if debut.Before(limite) {
		debut = limite
	}
	if !debut.Before(a) {
		p.Fini = true
		return nil
	}
	de := debut.Format(time.DateOnly)
	jours, err := s.lireTotaux(ctx, de, p.Avant)
	switch {
	case sansDonnee(err):
		p.Taille = int(a.Sub(debut).Hours()/24) / 2
		p.Fini = p.Taille < joursCourbe
		s.o.Log.Info("reprise du passé : période refusée par Enedis", "depuis", de, "terminée", p.Fini, "réponse", err.Error())
		return nil
	case err != nil:
		return err
	}
	p.Avant = de
	p.Fini = len(jours) == 0 || !debut.After(limite)
	s.o.Log.Info("passé repris", "depuis", de, "jours", len(jours), "terminée", p.Fini)
	return nil
}

// surveiller ouvre l'alerte de retard après 3 jours sans jour nouveau, internet
// en marche, et une fois passée l'heure du relevé (E08-REQ-08).
func (s *Service) surveiller(maintenant, minuit time.Time, coupe bool) {
	c := s.carnet
	vieux := c.ArriveLe <= minuit.AddDate(0, 0, -delaiRetard).Format(time.DateOnly)
	switch {
	case !vieux:
		s.o.Alertes.Resoudre(alertes.LinkyEnRetard, cible)
	case !coupe && !c.Refuse && !maintenant.Before(c.prevu(minuit).Add(grace)) &&
		maintenant.Sub(s.demarre) >= grace && maintenant.Sub(s.sansInternet) >= grace:
		s.o.Alertes.Ouvrir(alertes.LinkyEnRetard, cible, "Aucune consommation nouvelle du Linky depuis 3 jours.")
	}
	s.publier(maintenant)
}

func (s *Service) publier(maintenant time.Time) {
	etat := normale
	switch {
	case s.carnet.Refuse:
		etat = refuse
	case s.o.Alertes.EstOuverte(alertes.LinkyEnRetard, cible):
		etat = enRetard
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if etat != s.etat {
		s.etat, s.depuis = etat, maintenant
	}
	s.misAJour = s.carnet.RangeLe
}
