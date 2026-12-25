// Package supervision applique les règles de santé des équipements (AD-32 à
// AD-34) : alertes, carte par pièce, maillage et nombre d'équipements
// connectés. Il ne connaît aucune passerelle et n'envoie aucune commande.
package supervision

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Cadences.
const (
	Periode         = time.Minute      // passerelles
	periodeSante    = 10 * time.Minute // équipements
	silenceMax      = 5 * time.Minute  // passerelle muette
	heureMaillage   = 3 * time.Hour    // UTC
	margePile       = 5                // points au-dessus du seuil pour résoudre
	controlesAbsent = 2                // contrôles avant d'alerter pour un capteur
)

// Valeurs publiées.
const (
	CleConnectes = "equipements_connectes"
	normale      = "normale"
	injoignable  = "injoignable"
)

// Passerelle qui sait décrire la santé de ses équipements. Repond renvoie
// modele.ErrNonAutorisee si l'accès manque ou est refusé.
type Passerelle interface {
	Repond(context.Context) error
	Sante(context.Context) (map[string]modele.Sante, error)
}

// Maillee : passerelle Zigbee, qui peut relever son maillage. Les équipements
// des autres passerelles ne sont pas sur la carte Zigbee.
type Maillee interface {
	Maillage(context.Context) (*modele.Maillage, error)
}

// suivie : mesure technique d'une passerelle, dans l'ordre de publication, et
// alerte d'un accès refusé (E02 AD-10). Muet, son support la rend muette aussi :
// lui seul est alors signalé (E04 AD-9).
type suivie struct{ cle, nom, refus, support string }

var suivies = []suivie{
	{cle: "deconz", nom: "deCONZ"},
	{cle: "tydom", nom: "Box Tydom", refus: alertes.TydomNonAutorisee},
	{cle: "mosquitto", nom: "Mosquitto"},
	{cle: "zigbee2mqtt", nom: "Zigbee2MQTT", support: "mosquitto"},
}

func suivieDe(protocole string) (suivie, bool) {
	for _, m := range suivies {
		if m.cle == protocole {
			return m, true
		}
	}
	return suivie{}, false
}

// Pilote donne la disponibilité courante d'un équipement.
type Pilote interface {
	Etat(id string) modele.Instantane
}

// Erreurs d'une demande de relevé.
var (
	ErrReleveEnCours = errors.New("un relevé du maillage est déjà en cours")
	ErrInjoignable   = errors.New("aucune passerelle ne répond")
)

// Options du superviseur.
type Options struct {
	Pieces      []modele.Piece
	Equipements []modele.Equipement
	Seuils      modele.SeuilsZigbee
	// Coordinateur : sa place sur la carte, nil s'il n'en a pas.
	Coordinateur *modele.Coordinateur
	Passerelles  map[string]Passerelle // par protocole ; « mosquitto » pour le broker
	Pilote       Pilote
	Alertes      *alertes.Registre
	Depot        *etats.Depot
	Log          *slog.Logger
	// Logs : logger d'une passerelle, par protocole ; Log par défaut.
	Logs    map[string]*slog.Logger
	Periode time.Duration
}

type passerelle struct {
	muetteDepuis time.Time // zéro : elle répond
	refusee      bool      // accès refusé, jusqu'à la prochaine réponse
	relueLe      time.Time // dernière santé lue
	repondu      bool      // a répondu au moins une fois depuis le démarrage
	signalee     bool      // silence écrit dans les logs, pas encore son retour
}

// Superviseur tient l'état publié.
type Superviseur struct {
	o       Options
	demande chan struct{}

	mu          sync.Mutex
	passerelles map[string]*passerelle
	sante       map[string]modele.Sante
	releveLe    time.Time
	absences    map[string]int       // contrôles injoignables de suite
	horsDepuis  map[string]time.Time // repli sans date d'émission
	maillages   map[string]*modele.Maillage
	maillageLu  time.Time // zéro : à relever
	enCours     bool
	mesures     map[string]etats.Valeur // par protocole suivi
}

// Nouveau reprend la mesure conservée et résout les alertes des équipements
// qui ne sont plus déclarés (AD-33).
func Nouveau(o Options) *Superviseur {
	if o.Periode <= 0 {
		o.Periode = Periode
	}
	s := &Superviseur{
		o: o, demande: make(chan struct{}, 1), passerelles: map[string]*passerelle{},
		sante: map[string]modele.Sante{}, absences: map[string]int{}, horsDepuis: map[string]time.Time{},
		maillages: map[string]*modele.Maillage{}, mesures: map[string]etats.Valeur{},
	}
	for p := range o.Passerelles {
		s.passerelles[p] = &passerelle{}
	}
	o.Depot.Lire(func(c *etats.Contenu) {
		for _, m := range suivies {
			if _, ok := o.Passerelles[m.cle]; ok {
				s.mesures[m.cle] = c.Mesures[m.cle]
			}
		}
	})
	declares := map[string]bool{}
	for _, e := range o.Equipements {
		declares[e.ID] = true
	}
	for _, a := range o.Alertes.Toutes() {
		if a.Etat == alertes.Ouverte && a.Cible != nil && a.Cible.Genre == alertes.GenreEquipement && !declares[a.Cible.ID] {
			o.Alertes.Resoudre(a.Type, a.Cible)
		}
	}
	return s
}

// Surveiller contrôle à chaque période, et relève le maillage à la demande.
func (s *Superviseur) Surveiller(ctx context.Context) {
	t := time.NewTicker(s.o.Periode)
	defer t.Stop()
	for {
		s.Controler(ctx, time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.demande:
			s.releverMaillages(ctx, time.Now().UTC())
		}
	}
}

// Controler vérifie les passerelles, puis la santé des équipements et le
// maillage quand ils sont dus.
func (s *Superviseur) Controler(ctx context.Context, maintenant time.Time) {
	for _, protocole := range s.ordre() {
		if !s.suspendre(protocole, maintenant) {
			s.controlerPasserelle(ctx, protocole, s.o.Passerelles[protocole], maintenant)
		}
	}
	s.mu.Lock()
	du := !s.enCours && (s.maillageLu.IsZero() || maintenant.After(prochain(s.maillageLu)))
	s.mu.Unlock()
	if du {
		s.releverMaillages(ctx, maintenant)
	}
}

// prochain relevé quotidien après t.
func prochain(t time.Time) time.Time {
	p := t.UTC().Truncate(24 * time.Hour).Add(heureMaillage)
	if !p.After(t) {
		p = p.Add(24 * time.Hour)
	}
	return p
}

// ordre de contrôle : un support avant celles qui en dépendent.
func (s *Superviseur) ordre() []string {
	protocoles := slices.Sorted(maps.Keys(s.o.Passerelles))
	slices.SortStableFunc(protocoles, func(a, b string) int {
		ma, _ := suivieDe(a)
		mb, _ := suivieDe(b)
		return cmp.Compare(len(ma.support), len(mb.support))
	})
	return protocoles
}

// suspendre renvoie vrai si le support d'une passerelle est muet : elle n'est
// pas contrôlée et n'ouvre aucune alerte. Son délai repart au retour du support.
func (s *Superviseur) suspendre(protocole string, maintenant time.Time) bool {
	m, _ := suivieDe(protocole)
	s.mu.Lock()
	support := s.passerelles[m.support]
	if m.support == "" || support == nil || support.muetteDepuis.IsZero() {
		s.mu.Unlock()
		return false
	}
	s.passerelles[protocole].muetteDepuis = maintenant
	muet := maintenant.Sub(support.muetteDepuis) >= silenceMax
	s.mu.Unlock()
	if muet {
		s.poser(protocole, injoignable, maintenant)
	}
	return true
}

func (s *Superviseur) controlerPasserelle(ctx context.Context, protocole string, p Passerelle, maintenant time.Time) {
	s.mu.Lock()
	etat := *s.passerelles[protocole]
	s.mu.Unlock()
	err := p.Repond(ctx)
	var sante map[string]modele.Sante
	// Au retour d'une passerelle muette, son état est relu tout de suite.
	due := etat.relueLe.IsZero() || !etat.muetteDepuis.IsZero() || maintenant.Sub(etat.relueLe) >= periodeSante
	if err == nil && due {
		sante, err = p.Sante(ctx)
	}
	if ctx.Err() != nil {
		return
	}
	cible := &alertes.Cible{Genre: alertes.GenreMesure, ID: protocole}
	mesure, _ := suivieDe(protocole)
	if err != nil {
		if mesure.refus != "" && errors.Is(err, modele.ErrNonAutorisee) {
			s.refuser(protocole, mesure, cible, maintenant)
			return
		}
		s.mu.Lock()
		st := s.passerelles[protocole]
		if st.muetteDepuis.IsZero() {
			st.muetteDepuis = maintenant
		}
		// Au démarrage, la liaison n'est pas encore ouverte : seul un second
		// échec est écrit.
		if !st.signalee && (st.repondu || maintenant.After(st.muetteDepuis)) {
			st.signalee = true
			s.log(protocole).Warn(nomPasserelle(protocole)+" : ne répond pas", "erreur", err)
		}
		muette := !st.refusee && maintenant.Sub(st.muetteDepuis) >= silenceMax
		s.mu.Unlock()
		if muette {
			s.poser(protocole, injoignable, maintenant)
			s.o.Alertes.Ouvrir(alertes.PasserelleMuette, cible, "La passerelle "+protocole+" ne répond plus.")
		}
		return
	}
	s.mu.Lock()
	st := s.passerelles[protocole]
	st.muetteDepuis, st.refusee = time.Time{}, false
	if st.signalee {
		s.log(protocole).Info(nomPasserelle(protocole) + " : répond à nouveau")
	}
	st.repondu, st.signalee = true, false
	if due {
		st.relueLe = maintenant
		if sante != nil { // le broker n'a pas d'équipement
			s.releveLe = maintenant
		}
	}
	s.mu.Unlock()
	s.poser(protocole, normale, maintenant)
	s.o.Alertes.Resoudre(alertes.PasserelleMuette, cible)
	if mesure.refus != "" {
		s.o.Alertes.Resoudre(mesure.refus, cible)
	}
	if due {
		s.appliquer(protocole, sante, maintenant)
	}
}

// NomsPasserelles : les mesures des passerelles telles que les logs les nomment.
func NomsPasserelles() modele.Noms {
	out := modele.Noms{}
	for _, m := range suivies {
		out[m.cle] = m.nom
	}
	return out
}

func nomPasserelle(protocole string) string { return NomsPasserelles().De(protocole) }

func (s *Superviseur) log(protocole string) *slog.Logger {
	if l := s.o.Logs[protocole]; l != nil {
		return l
	}
	return s.o.Log
}

// refuser signale tout de suite un accès absent ou refusé ; cette alerte
// remplace celle de la passerelle muette (E02 AD-10).
func (s *Superviseur) refuser(protocole string, mesure suivie, cible *alertes.Cible, maintenant time.Time) {
	s.mu.Lock()
	st := s.passerelles[protocole]
	st.refusee = true
	if st.muetteDepuis.IsZero() { // santé relue dès la prochaine réponse
		st.muetteDepuis = maintenant
	}
	s.mu.Unlock()
	s.poser(protocole, injoignable, maintenant)
	s.o.Alertes.Resoudre(alertes.PasserelleMuette, cible)
	s.o.Alertes.Ouvrir(mesure.refus, cible, mesure.nom+" : accès absent ou refusé, ou certificat changé.")
}

// poser met à jour la mesure technique d'une passerelle suivie.
func (s *Superviseur) poser(protocole, valeur string, maintenant time.Time) {
	s.mu.Lock()
	v, suivi := s.mesures[protocole]
	if !suivi {
		s.mu.Unlock()
		return
	}
	change := v.Valeur != valeur
	if change {
		v.Valeur, v.Depuis = valeur, maintenant
		s.log(protocole).Info(nomPasserelle(protocole) + " : " + valeur)
	}
	v.MisAJour = maintenant
	s.mesures[protocole] = v
	s.mu.Unlock()
	if change {
		s.o.Depot.Modifier(func(c *etats.Contenu) { c.Mesures[protocole] = v })
	}
}

func capteur(t modele.Type) bool {
	return t == modele.CapteurClimat || t == modele.CapteurOuverture || t == modele.Bouton
}

// deLaBox : équipements de la box Tydom, injoignables selon la même règle
// (E02 AD-16).
func deLaBox(t modele.Type) bool { return t == modele.Volet || t == modele.Thermostat }

// appliquer ouvre et résout les alertes d'un contrôle (AD-33).
func (s *Superviseur) appliquer(protocole string, sante map[string]modele.Sante, maintenant time.Time) {
	for _, e := range s.o.Equipements {
		etat, ok := sante[e.ID]
		if e.Protocole != protocole || !ok {
			continue
		}
		cible := &alertes.Cible{Genre: alertes.GenreEquipement, ID: e.ID}
		s.mu.Lock()
		s.sante[e.ID] = etat
		if etat.Joignable {
			delete(s.absences, e.ID)
			delete(s.horsDepuis, e.ID)
		} else {
			s.absences[e.ID]++
			if _, deja := s.horsDepuis[e.ID]; !deja {
				s.horsDepuis[e.ID] = maintenant
			}
		}
		absences, vu := s.absences[e.ID], etat.DerniereEmission
		if vu.IsZero() {
			vu = s.horsDepuis[e.ID]
		}
		s.mu.Unlock()

		ouvrir := func(typ, message string) { s.o.Alertes.Ouvrir(typ, cible, e.Nom+" : "+message) }
		resoudre := func(typ string) { s.o.Alertes.Resoudre(typ, cible) }
		switch {
		case (capteur(e.Type) || deLaBox(e.Type)) && !etat.Joignable:
			if absences >= controlesAbsent {
				resoudre(alertes.EquipementMuet)
				ouvrir(alertes.EquipementInjoignable, "injoignable.")
			}
		case e.Type == modele.Volet:
			resoudre(alertes.EquipementInjoignable)
		case capteur(e.Type), e.Type == modele.Thermostat:
			resoudre(alertes.EquipementInjoignable)
			silence := s.o.Seuils.SilenceClimat
			if e.Type != modele.CapteurClimat && e.Type != modele.Thermostat { // contact et bouton : 7 jours (AD-43)
				silence = s.o.Seuils.SilenceOuverture
			}
			if !etat.DerniereEmission.IsZero() && maintenant.Sub(etat.DerniereEmission) > silence {
				ouvrir(alertes.EquipementMuet, "plus d'émission depuis trop longtemps.")
			} else {
				resoudre(alertes.EquipementMuet)
			}
		case etat.Joignable || e.Murale: // coupée au mur : aucune alerte (E01-REQ-43)
			resoudre(alertes.EquipementInjoignable)
		case maintenant.Sub(vu) > s.o.Seuils.LumiereHorsReseauDelais:
			ouvrir(alertes.EquipementInjoignable, "hors réseau depuis trop longtemps.")
		}
		if etat.Pile != nil {
			switch {
			case *etat.Pile < s.o.Seuils.PileFaiblePct:
				ouvrir(alertes.PileFaible, "pile à "+strconv.Itoa(*etat.Pile)+" %.")
			case *etat.Pile >= s.o.Seuils.PileFaiblePct+margePile:
				resoudre(alertes.PileFaible)
			}
		}
	}
}

// Demander un relevé du maillage, sans l'attendre (AD-34).
func (s *Superviseur) Demander() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.enCours {
		return ErrReleveEnCours
	}
	for protocole, p := range s.passerelles {
		if _, ok := s.o.Passerelles[protocole].(Maillee); ok && p.muetteDepuis.IsZero() {
			s.enCours = true
			select {
			case s.demande <- struct{}{}:
			default:
			}
			return nil
		}
	}
	return ErrInjoignable
}

func (s *Superviseur) releverMaillages(ctx context.Context, maintenant time.Time) {
	s.mu.Lock()
	s.enCours = true
	s.mu.Unlock()
	complet := true
	for protocole, passerelle := range s.o.Passerelles {
		p, ok := passerelle.(Maillee)
		if !ok {
			continue
		}
		m, err := p.Maillage(ctx)
		switch {
		case err != nil:
			// Un relevé resté sans réponse a chargé le réseau Zigbee : il attend
			// la nuit suivante (E04 AD-9).
			complet = complet && errors.Is(err, context.DeadlineExceeded)
			s.log(protocole).Warn("relevé du maillage impossible : "+nomPasserelle(protocole), "erreur", err)
		case m == nil: // topologie non fournie (E01-REQ-42)
			s.mu.Lock()
			delete(s.maillages, protocole)
			s.mu.Unlock()
		case len(m.Liens) > 0: // liste vide : le précédent est gardé
			m.ReleveLe = maintenant
			s.mu.Lock()
			s.maillages[protocole] = m
			s.mu.Unlock()
			s.appliquerLiens(m)
		}
	}
	s.mu.Lock()
	s.enCours = false
	// Sans aucune réussite depuis le démarrage, nouvel essai à la période suivante.
	if complet || !s.maillageLu.IsZero() {
		s.maillageLu = maintenant
	}
	s.mu.Unlock()
}

// meilleursLiens : meilleur LQI de chaque équipement, dans les deux sens.
func meilleursLiens(m *modele.Maillage) map[string]int {
	equipement := map[string]string{}
	for _, n := range m.Noeuds {
		if n.EquipementID != "" {
			equipement[n.ID] = n.EquipementID
		}
	}
	out := map[string]int{}
	for _, l := range m.Liens {
		for _, noeud := range []string{l.Source, l.Cible} {
			if id := equipement[noeud]; id != "" {
				out[id] = max(out[id], l.Lqi)
			}
		}
	}
	return out
}

func (s *Superviseur) appliquerLiens(m *modele.Maillage) {
	liens := meilleursLiens(m)
	for _, e := range s.o.Equipements {
		lqi, ok := liens[e.ID]
		if !ok {
			continue
		}
		cible := &alertes.Cible{Genre: alertes.GenreEquipement, ID: e.ID}
		if lqi < s.o.Seuils.LienFaibleLqi {
			s.o.Alertes.Ouvrir(alertes.LienFaible, cible, e.Nom+" : lien faible (LQI "+strconv.Itoa(lqi)+").")
		} else {
			s.o.Alertes.Resoudre(alertes.LienFaible, cible)
		}
	}
}

// Carte par pièce et maillage (E01-REQ-40 à 42).
type Carte struct {
	ReleveLe     *time.Time           `json:"releveLe,omitempty"`
	Pieces       []CartePiece         `json:"pieces"`
	Maillage     *modele.Maillage     `json:"maillage,omitempty"`
	Coordinateur *modele.Coordinateur `json:"coordinateur,omitempty"`
}

// CartePiece : les équipements d'une pièce.
type CartePiece struct {
	PieceID     string            `json:"pieceId"`
	Equipements []CarteEquipement `json:"equipements"`
}

// CarteEquipement : santé d'un équipement ; ce que la passerelle ne donne pas
// est absent.
type CarteEquipement struct {
	EquipementID     string               `json:"equipementId"`
	Disponibilite    modele.Disponibilite `json:"disponibilite"`
	CoupeAuMur       bool                 `json:"coupeAuMur"`
	Pile             *int                 `json:"pile,omitempty"`
	DerniereEmission *time.Time           `json:"derniereEmission,omitempty"`
	MeilleurLien     *int                 `json:"meilleurLien,omitempty"`
	Anomalies        []string             `json:"anomalies"`
	Plan             *modele.Point        `json:"plan,omitempty"`
}

// anomalies de la carte, par type d'alerte, dans un ordre fixe.
var anomalies = []struct{ alerte, nom string }{
	{alertes.EquipementMuet, "muet"},
	{alertes.EquipementInjoignable, "injoignable"},
	{alertes.PileFaible, "pile_faible"},
	{alertes.LienFaible, "lien_faible"},
}

// Carte publiée.
func (s *Superviseur) Carte() Carte {
	ouvertes := map[[2]string]bool{}
	for _, a := range s.o.Alertes.Toutes() {
		if a.Etat == alertes.Ouverte && a.Cible != nil {
			ouvertes[[2]string{a.Cible.ID, a.Type}] = true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := Carte{Pieces: []CartePiece{}, Coordinateur: s.o.Coordinateur}
	if !s.releveLe.IsZero() {
		t := s.releveLe
		c.ReleveLe = &t
	}
	liens := map[string]int{}
	// Une seule passerelle Zigbee dans la maison ; l'ordre fixe départage celles
	// de la maison simulée.
	for _, protocole := range slices.Sorted(maps.Keys(s.maillages)) {
		m := s.maillages[protocole]
		if c.Maillage == nil {
			c.Maillage = m
		}
		maps.Copy(liens, meilleursLiens(m))
	}
	for _, p := range s.o.Pieces {
		piece := CartePiece{PieceID: p.ID, Equipements: []CarteEquipement{}}
		for _, e := range s.o.Equipements {
			if e.PieceID != p.ID || !s.zigbee(e.Protocole) {
				continue
			}
			v := CarteEquipement{EquipementID: e.ID, Disponibilite: s.o.Pilote.Etat(e.ID).Disponibilite, Anomalies: []string{}, Plan: e.Plan}
			v.CoupeAuMur = e.Murale && v.Disponibilite == modele.Injoignable
			if st, ok := s.sante[e.ID]; ok {
				v.Pile = st.Pile
				if !st.DerniereEmission.IsZero() {
					t := st.DerniereEmission
					v.DerniereEmission = &t
				}
			}
			if lqi, ok := liens[e.ID]; ok {
				v.MeilleurLien = &lqi
			}
			for _, a := range anomalies {
				if ouvertes[[2]string{e.ID, a.alerte}] {
					v.Anomalies = append(v.Anomalies, a.nom)
				}
			}
			piece.Equipements = append(piece.Equipements, v)
		}
		if len(piece.Equipements) > 0 {
			c.Pieces = append(c.Pieces, piece)
		}
	}
	return c
}

// zigbee : faux pour l'équipement d'une passerelle sans maillage (Tydom).
func (s *Superviseur) zigbee(protocole string) bool {
	p, suivie := s.o.Passerelles[protocole]
	_, maillee := p.(Maillee)
	return !suivie || maillee
}

// Statuts : le nombre d'équipements connectés (E01-REQ-50).
func (s *Superviseur) Statuts() []modele.Statut {
	n := modele.ComptageEquipements{Declares: len(s.o.Equipements)}
	for _, e := range s.o.Equipements {
		switch d := s.o.Pilote.Etat(e.ID).Disponibilite; {
		case d == modele.Disponible:
			n.Connectes++
		case d == modele.Injoignable && e.Murale:
			n.CoupesAuMur++
		}
	}
	t := time.Now().UTC()
	return []modele.Statut{{Cle: CleConnectes, Nom: "Équipements connectés", Valeur: strconv.Itoa(n.Connectes), MisAJour: &t, Equipements: &n}}
}

// Mesures des passerelles suivies, si un équipement les utilise.
func (s *Superviseur) Mesures() []modele.Mesure {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []modele.Mesure
	for _, m := range suivies {
		v, ok := s.mesures[m.cle]
		if !ok {
			continue
		}
		mesure := modele.Mesure{Cle: m.cle, Nom: m.nom, Etat: v.Valeur}
		if !v.Depuis.IsZero() {
			d, maj := v.Depuis, v.MisAJour
			mesure.Depuis, mesure.MisAJour = &d, &maj
		}
		out = append(out, mesure)
	}
	return out
}
