// Package historique garde les mesures de la maison dans MongoDB Atlas et les
// relit (E05 AD-70 à AD-78). Il relève les états chaque seconde, garde chaque
// point jusqu'à la confirmation de la base, et résume une période à la demande.
// Il ne commande aucun équipement et n'importe que modele et alertes.
package historique

import (
	"context"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Fichier des points que la base n'a pas encore acceptés (AD-74).
const Fichier = "historique.jsonl"

const (
	normale     = "normale"
	injoignable = "injoignable"
)

// Cadences.
const (
	// Periode entre deux envois ; réglable pour les tests seulement.
	Periode      = 5 * time.Minute
	tic          = time.Second
	attenteMin   = time.Minute // après un échec, puis le double
	attenteMax   = time.Hour
	premierEnvoi = 10 * time.Second // après le démarrage
	envoiMax     = 30 * time.Second
	lectureMax   = 6 * time.Second // AD-75
	retardMesure = 15 * time.Minute
	retardAlerte = 24 * time.Hour
	fermetureMax = 2 * time.Second
	// periodeTaille entre deux relevés de la place prise (E06 AD-104).
	periodeTaille = time.Hour
	// offerts : la place de l'offre gratuite d'Atlas.
	offerts = 512 << 20
)

// Point d'une série ; Valeur est NaN quand la mesure devient inconnue.
type Point struct {
	Serie  string
	Heure  time.Time
	Valeur float64
}

// Inconnue : la valeur d'un point sans donnée.
var Inconnue = math.NaN()

// Base garde les points. Ecrire deux fois le même point n'en garde qu'un (E05-REQ-74).
type Base interface {
	Ecrire(ctx context.Context, points []Point) error
	// Lire rend à « recevoir », série par série et dans l'ordre des heures, les
	// points des jours (UTC) de « de » à « a ».
	Lire(ctx context.Context, series []string, de, a time.Time, recevoir func(Point)) error
	// Premiere mesure connue d'une série ; zéro si aucune.
	Premiere(ctx context.Context, serie string) (time.Time, error)
	// Taille : octets pris par la base, données non compressées et index.
	Taille(ctx context.Context) (int64, error)
	Fermer(ctx context.Context)
}

// Options du service.
type Options struct {
	// Base : nil si l'historique n'est pas réglé ; rien n'est alors relevé.
	Base        Base
	Equipements []modele.Equipement
	Etat        func(id string) modele.Instantane
	Pi          func() []modele.Mesure
	Fuseau      *time.Location
	Alertes     *alertes.Registre
	// Chemin du fichier des points en attente ; vide : mémoire seule.
	Chemin string
	// EcrireFichier remplace un fichier d'un coup (0600).
	EcrireFichier func(chemin string, contenu []byte) error
	Horloge       func() time.Time
	Synchronisee  func() (bool, error)
	Periode       time.Duration
	Log           *slog.Logger
}

// Service de l'historique.
type Service struct {
	o       Options
	series  []serie
	parNom  map[string]*serie
	lecture chan struct{} // une lecture à la fois (AD-75)
	reveil  chan struct{} // envoyer sans attendre : internet est revenu
	demarre time.Time
	sure    bool // l'horloge a été synchronisée depuis le démarrage

	mu           sync.Mutex
	file         file
	etat         string
	depuis       time.Time
	misAJour     time.Time
	sansInternet time.Time
	coupe        bool
	place        *modele.PlaceDeLaBase
	// relu : le fichier est repris ; avant, ce qui attend est inconnu.
	relu bool

	// essaiTaille et erreurTaille : à la seule boucle d'envoi.
	essaiTaille  time.Time
	erreurTaille string

	annuler context.CancelFunc
	boucles sync.WaitGroup
}

var cible = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureHistorique}

// Nouveau prépare le service, sans rien lire. Sans base, une alerte conservée
// ne resterait pas ouverte : elle est résolue.
func Nouveau(o Options) *Service {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	if o.Horloge == nil {
		o.Horloge = time.Now
	}
	s := &Service{
		o: o, series: seriesDe(o.Equipements), parNom: map[string]*serie{},
		lecture: make(chan struct{}, 1), reveil: make(chan struct{}, 1),
		demarre: o.Horloge(), depuis: o.Horloge(), etat: normale,
	}
	for i := range s.series {
		s.parNom[s.series[i].nom] = &s.series[i]
	}
	s.file = file{chemin: o.Chemin, ecrire: o.EcrireFichier, log: o.Log}
	if o.Base == nil {
		o.Alertes.Resoudre(alertes.HistoriqueEnRetard, cible)
	}
	return s
}

// Demarrer lance le relevé et l'envoi, sans attendre ni la base ni la relecture
// des points en attente, longue après des jours sans internet (INV-1).
func (s *Service) Demarrer() {
	if s.o.Base == nil {
		return
	}
	ctx, annuler := context.WithCancel(context.Background())
	s.annuler = annuler
	s.boucles.Add(1)
	go func() {
		defer s.boucles.Done()
		s.relire()
		s.boucles.Add(1)
		go func() { defer s.boucles.Done(); s.envoyer(ctx) }()
		s.relever(ctx)
	}()
}

// relire reprend les points en attente ; rien d'autre ne touche encore à la
// file, et l'API n'attend pas.
func (s *Service) relire() {
	s.mu.Lock()
	f := s.file
	s.mu.Unlock()
	f.relire(s.demarre)
	s.mu.Lock()
	s.file, s.relu = f, true
	s.mu.Unlock()
}

// Arreter écrit dans le fichier tout ce qui attend (AD-74) et ferme la base.
func (s *Service) Arreter() {
	if s.annuler == nil {
		return
	}
	s.annuler()
	s.boucles.Wait()
	s.mu.Lock()
	s.file.garder()
	s.mu.Unlock()
	ctx, fin := context.WithTimeout(context.Background(), fermetureMax)
	defer fin()
	s.o.Base.Fermer(ctx)
}

// Mesures donne l'état de l'historique ; aucune s'il n'est pas réglé (AD-78).
func (s *Service) Mesures() []modele.Mesure {
	if s.o.Base == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	depuis := s.depuis.UTC()
	m := modele.Mesure{Cle: modele.MesureHistorique, Nom: "Historique", Etat: s.etat, Depuis: &depuis, Base: s.place}
	if s.relu {
		attente := len(s.file.points)
		m.EnAttente = &attente
	}
	if !s.misAJour.IsZero() {
		t := s.misAJour.UTC()
		m.MisAJour = &t
	}
	return []modele.Mesure{m}
}

func (s *Service) relever(ctx context.Context) {
	t := time.NewTicker(tic)
	defer t.Stop()
	for {
		s.Relever()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Relever lit une fois chaque série, puis tient le fichier, la mesure et
// l'alerte. Un point mal daté fausserait la courbe pour toujours : rien n'est
// relevé avant une première synchronisation (AD-72). Ensuite l'heure reste
// sûre : sans internet, le noyau se dit non synchronisé après quelques heures,
// mais l'horloge ne dérive que de quelques secondes par jour.
func (s *Service) Relever() {
	maintenant := s.o.Horloge()
	if !s.sure {
		ok, err := s.o.Synchronisee()
		if err != nil || !ok {
			return
		}
		s.sure = true
	}
	var points []Point
	instantanes := map[string]modele.Instantane{}
	pi := s.pi()
	for i := range s.series {
		c := &s.series[i]
		var v float64
		connue := false
		if c.equipement == "" {
			v, connue = pi[c.nom]
		} else {
			inst, lu := instantanes[c.equipement]
			if !lu {
				inst = s.o.Etat(c.equipement)
				instantanes[c.equipement] = inst
			}
			v, connue = c.valeur(inst, maintenant)
		}
		if connue && c.arrete(v, maintenant) && c.garder(v, maintenant) {
			points = append(points, Point{c.nom, maintenant, v})
		}
	}
	s.mu.Lock()
	s.file.ajouter(points...)
	s.file.entretenir(maintenant)
	s.mu.Unlock()
	s.surveiller(maintenant)
}

func (s *Service) pi() map[string]float64 {
	for _, m := range s.o.Pi() {
		if m.Cle == modele.MesurePi {
			return champsPi(m.Pi)
		}
	}
	return nil
}

// surveiller tient la mesure et l'alerte (AD-78). Internet coupé, seule
// internet_coupe parle ; à son retour, l'envoi reprend tout de suite et le
// délai de l'alerte repart.
func (s *Service) surveiller(maintenant time.Time) {
	internet := &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	coupe := s.o.Alertes.EstOuverte(alertes.InternetCoupe, internet)
	s.mu.Lock()
	if s.coupe && !coupe {
		select {
		case s.reveil <- struct{}{}:
		default:
		}
	}
	s.coupe = coupe
	if coupe {
		s.sansInternet = maintenant
	}
	ancien, attend := s.file.ancien()
	etat := normale
	if attend && maintenant.Sub(ancien) > retardMesure {
		etat = injoignable
	}
	if etat != s.etat {
		s.etat, s.depuis = etat, maintenant
	}
	// Après un long arrêt, les points relus sont vieux sans que rien n'aille
	// mal : l'envoi a d'abord un quart d'heure.
	enRetard := etat == injoignable && !coupe && maintenant.Sub(s.demarre) > retardMesure &&
		maintenant.Sub(ancien) >= retardAlerte && maintenant.Sub(s.sansInternet) >= retardAlerte
	s.mu.Unlock()
	switch {
	case enRetard:
		s.o.Alertes.Ouvrir(alertes.HistoriqueEnRetard, cible, "Des mesures attendent depuis plus de 24 heures : MongoDB Atlas ne les reçoit pas.")
	case etat == normale:
		s.o.Alertes.Resoudre(alertes.HistoriqueEnRetard, cible)
	}
}

func (s *Service) envoyer(ctx context.Context) {
	attente, echecs := min(premierEnvoi, s.o.Periode), 0
	dernier := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(attente):
		case <-s.reveil:
			echecs = 0
		}
		reste, err := s.envoyerPaquet(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			attente = min(min(attenteMin, s.o.Periode)<<min(echecs, 12), attenteMax)
			echecs++
			if err.Error() != dernier { // une panne qui dure n'est dite qu'une fois
				dernier = err.Error()
				s.o.Log.Warn("historique : envoi impossible, les mesures attendent", "erreur", err)
			}
			continue
		case dernier != "":
			dernier = ""
			s.o.Log.Info("historique : l'envoi des mesures a repris")
		}
		s.mesurerTaille(ctx)
		echecs, attente = 0, s.o.Periode
		if reste { // rattrapage : un paquet par seconde (AD-74)
			attente = tic
		}
	}
}

// envoyerPaquet envoie les plus anciens points et ne les oublie qu'une fois
// l'écriture confirmée ; reste dit si d'autres suivent sans attendre.
func (s *Service) envoyerPaquet(ctx context.Context) (reste bool, err error) {
	s.mu.Lock()
	points := s.file.paquet()
	reste = len(points) < len(s.file.points)
	oublies := s.file.oublies
	s.mu.Unlock()
	if len(points) == 0 {
		return false, nil
	}
	c, fin := context.WithTimeout(ctx, envoiMax)
	defer fin()
	if err := s.o.Base.Ecrire(c, points); err != nil {
		return reste, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Des points ont pu être abandonnés pendant l'envoi, par le même début.
	s.file.confirmer(len(points) - (s.file.oublies - oublies))
	s.misAJour = s.o.Horloge()
	return reste, nil
}

// mesurerTaille relève au plus une fois par heure la place prise. Un échec ne
// change ni l'état ni les alertes : le dernier relevé reste, avec son heure.
func (s *Service) mesurerTaille(ctx context.Context) {
	maintenant := s.o.Horloge()
	if !s.essaiTaille.IsZero() && maintenant.Sub(s.essaiTaille).Abs() < periodeTaille {
		return
	}
	s.essaiTaille = maintenant
	c, fin := context.WithTimeout(ctx, lectureMax)
	defer fin()
	octets, err := s.o.Base.Taille(c)
	if err != nil {
		if ctx.Err() == nil && err.Error() != s.erreurTaille {
			s.erreurTaille = err.Error()
			s.o.Log.Warn("historique : place prise dans la base illisible", "erreur", err)
		}
		return
	}
	s.erreurTaille = ""
	s.mu.Lock()
	defer s.mu.Unlock()
	s.place = &modele.PlaceDeLaBase{UtiliseOctets: octets, OffertsOctets: offerts, ReleveLe: maintenant.UTC()}
}

// normaliserSeries retire les doublons d'une demande, dans l'ordre reçu.
func normaliserSeries(noms []string) []string {
	var out []string
	for _, n := range noms {
		if n = strings.TrimSpace(n); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}
