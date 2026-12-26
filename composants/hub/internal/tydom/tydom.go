// Package tydom pilote les volets et le thermostat par la box Tydom de la
// maison (E02) :
// connexion locale gardée ouverte, position commandée, positions poussées par
// la box. La box n'est ni configurée ni modifiée (AD-3), et ses messages sont
// traités comme non sûrs (AD-11).
//
// Le chiffrement ancien de la box reste hors de ce programme : la connexion
// passe par le relais nestor-ia-tydom-tls (relais.go, AD-2).
//
// Seuls les programmes de cmd/ et integration/tydom_test.go importent ce
// paquet (AD-1, isolation_test.go).
package tydom

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// Identité du protocole dans equipements.yaml.
const (
	Protocole  = "tydom"
	CleAdresse = "endpoint"
)

// DelaiAccuse : attente maximale de la réponse de la box à une commande
// (AD-5) ; l'arrêt du hub en dépend.
const DelaiAccuse = 5 * time.Second

// tolerance entre la position reçue et la position visée (Tydom_volets_getPosition).
const tolerance = 1

// ouvertDes : des volets ouverts en grand s'arrêtent à 99 %, jamais à 100 (AD-7).
const ouvertDes = 99

func pleine(position int) int {
	if position >= ouvertDes {
		return 100
	}
	return position
}

var reEndpoint = regexp.MustCompile(`^(0|[1-9][0-9]{0,17})/(0|[1-9][0-9]{0,17})$`)

// Types admis par le protocole (AD-9).
func Types() []modele.Type { return []modele.Type{modele.Volet, modele.Thermostat} }

// ValiderAdresse contrôle « <appareil>/<endpoint> ».
func ValiderAdresse(s string) error {
	if !reEndpoint.MatchString(s) {
		return errors.New("attendu : <appareil>/<endpoint>, deux nombres donnés par « nestor-ia-hub tydom autoriser »")
	}
	return nil
}

// LireHote lit l'adresse de la box : IP privée en chiffres, port 443 par défaut.
func LireHote(s string) (netip.AddrPort, error) {
	a, err := netip.ParseAddrPort(s)
	if err != nil {
		ip, errIP := netip.ParseAddr(s)
		if errIP != nil {
			return a, errors.New("adresse IP attendue, en chiffres (ex. 192.168.1.20)")
		}
		a = netip.AddrPortFrom(ip, 443)
	}
	if ip := a.Addr().Unmap(); !ip.IsPrivate() && !ip.IsLoopback() {
		return a, errors.New("adresse IP du réseau de la maison attendue")
	}
	return a, nil
}

// durees de l'adaptateur ; les tests les raccourcissent.
type durees struct {
	accuse, connexion, ping, pingMax       time.Duration
	rafraichir                             time.Duration // Tydom_refresh_values : 12 min
	mouvement, repos                       time.Duration // AD-6, AD-7
	demande, relance                       time.Duration // AD-14
	attenteMin, attenteMax, reprise, acces time.Duration // AD-8, AD-4
	entretien                              time.Duration
}

var dureesDefaut = durees{
	accuse: DelaiAccuse, connexion: 45 * time.Second, ping: 30 * time.Second, pingMax: 5 * time.Second,
	rafraichir: 12 * time.Minute, mouvement: 90 * time.Second, repos: 10 * time.Second,
	demande: 5 * time.Minute, relance: time.Minute,
	attenteMin: time.Second, attenteMax: 30 * time.Second, reprise: 5 * time.Minute, acces: 5 * time.Second,
	entretien: time.Second,
}

// Options de connexion à la box.
type Options struct {
	Hote        netip.AddrPort // zéro : adresse absente, volets injoignables et alerte
	Cle         secrets.Cle    // déchiffre l'accès ; nil : absente
	CheminAcces string         // tydom.acces
	Relais      string         // programme nestor-ia-tydom-tls
	// Initial : derniers états et positions mémorisées, repris au démarrage (AD-27).
	Initial map[string]modele.Instantane

	durees *durees
}

type attente struct{ annule chan error }

// volet déclaré et ce que la box en dit.
type volet struct {
	equipement modele.Equipement
	envoi      sync.Mutex // garde l'ordre des commandes jusqu'à la box

	position  *int
	misAJour  time.Time
	stableLe  time.Time // dernière variation de position
	memoire   *int
	joignable bool
	mouvement *modele.Mouvement
	attente   *attente // commande qui attend la réponse de la box
	derniere  *attente // dernière commande envoyée, même sans réponse
}

// Adaptateur relie les volets et thermostats déclarés à la box.
type Adaptateur struct {
	o       Options
	d       durees
	log     *slog.Logger
	arreter context.CancelFunc
	fini    chan struct{}

	mu          sync.Mutex
	volets      map[string]*volet      // par id
	adresses    map[string]*volet      // par « appareil/endpoint »
	thermostats map[string]*thermostat // par id
	thAdresses  map[string]*thermostat // par « appareil/endpoint »
	inconnus    map[string]modele.Inconnu
	noms        map[string]nomEndpoint
	liaison     *liaison // nil : pas de connexion utilisable
	essaye      bool     // un essai de connexion au moins depuis le démarrage
	echec       error    // cause de l'indisponibilité
}

// Nouveau crée l'adaptateur et lance la connexion en tâche de fond : une box
// absente ou qui refuse l'accès n'empêche pas le hub de démarrer (AD-4).
func Nouveau(o Options, equipements []modele.Equipement, log *slog.Logger) *Adaptateur {
	a := &Adaptateur{
		o: o, d: dureesDefaut, log: log, fini: make(chan struct{}), volets: map[string]*volet{},
		adresses: map[string]*volet{}, thermostats: map[string]*thermostat{}, thAdresses: map[string]*thermostat{}, inconnus: map[string]modele.Inconnu{}, noms: map[string]nomEndpoint{},
		echec: modele.ErrInjoignable,
	}
	if o.durees != nil {
		a.d = *o.durees
	}
	for _, e := range equipements {
		if e.Type == modele.Thermostat {
			t := nouveauThermostat(e, o.Initial, time.Now())
			a.thermostats[e.ID], a.thAdresses[e.Adresse] = t, t
			continue
		}
		v := &volet{equipement: e}
		if i, ok := o.Initial[e.ID]; ok {
			if p, ok := i.Etat[modele.Position].(int); ok {
				v.position, v.misAJour = &p, i.MisAJour
			}
			v.memoire = i.PositionMemorisee
		}
		a.volets[e.ID], a.adresses[e.Adresse] = v, v
	}
	ctx, arreter := context.WithCancel(context.Background())
	a.arreter = arreter
	go a.boucle(ctx)
	return a
}

// Fermer coupe la connexion et arrête les nouveaux essais.
func (a *Adaptateur) Fermer() {
	a.arreter()
	<-a.fini
}

// boucle garde la connexion ouverte (AD-8) : nouvel essai après 1 s, puis
// jusqu'à 30 s ; toutes les 5 min si l'accès est refusé (AD-4).
func (a *Adaptateur) boucle(ctx context.Context) {
	defer close(a.fini)
	go a.entretenir(ctx)
	attente := a.d.attenteMin
	for {
		acces, err := a.lireAcces()
		connecte := false
		if err == nil {
			connecte, err = a.session(ctx, acces)
		}
		if ctx.Err() != nil {
			return
		}
		err = acces.masquer(err) // jamais d'identifiant dans un log ou une erreur
		a.deconnecter(err)
		if errors.Is(err, modele.ErrNonAutorisee) {
			a.log.Warn("box Tydom : accès absent ou refusé, volets injoignables", "erreur", err, "nouvelEssai", a.d.reprise.String())
			a.attendreAcces(ctx, acces)
			attente = a.d.attenteMin
			continue
		}
		if connecte {
			attente = a.d.attenteMin
		}
		a.log.Warn("box Tydom injoignable : volets injoignables jusqu'à la reconnexion", "erreur", err, "nouvelEssai", attente.String())
		select {
		case <-ctx.Done():
			return
		case <-time.After(attente):
		}
		attente = min(2*attente, a.d.attenteMax)
	}
}

func (a *Adaptateur) lireAcces() (Acces, error) {
	if !a.o.Hote.IsValid() {
		return Acces{}, fmt.Errorf("%w : NESTOR_IA_TYDOM_HOTE absente", modele.ErrNonAutorisee)
	}
	acces, err := LireAcces(a.o.Cle, a.o.CheminAcces)
	if err != nil {
		return acces, fmt.Errorf("%w : %w", modele.ErrNonAutorisee, err)
	}
	return acces, nil
}

// attendreAcces rend la main après 5 min, ou dès qu'un nouvel accès est
// enregistré par « tydom autoriser ».
func (a *Adaptateur) attendreAcces(ctx context.Context, refuse Acces) {
	fin := time.After(a.d.reprise)
	t := time.NewTicker(a.d.acces)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-fin:
			return
		case <-t.C:
			if acces, err := a.lireAcces(); err == nil && acces != refuse {
				return
			}
		}
	}
}

// deconnecter rend les volets injoignables, efface leur mouvement et libère
// les commandes en attente de réponse.
func (a *Adaptateur) deconnecter(cause error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.liaison, a.essaye, a.echec = nil, true, cause
	for _, t := range a.thermostats {
		t.joignable = false
		t.abandonner(modele.ErrInjoignable)
	}
	for _, v := range a.volets {
		v.joignable, v.mouvement = false, nil
		if v.attente != nil {
			v.attente.annule <- modele.ErrInjoignable
			v.attente = nil
		}
	}
}

// entretenir applique les règles liées au temps : fin d'un mouvement sans
// arrivée (AD-6) et mémoire d'une position au repos (AD-7).
func (a *Adaptateur) entretenir(ctx context.Context) {
	t := time.NewTicker(a.d.entretien)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if l := a.appliquerTemps(time.Now()); l != nil {
				a.relancer(ctx, l)
			}
		}
	}
}

// appliquerTemps rend la liaison quand une demande attend trop : la box est à
// relancer (AD-14).
func (a *Adaptateur) appliquerTemps(maintenant time.Time) (relancer *liaison) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, t := range a.thermostats {
		if a.echoirDemande(t, maintenant) {
			relancer = a.liaison
		}
	}
	for _, v := range a.volets {
		if m := v.mouvement; m != nil && maintenant.Sub(m.Depuis) >= a.d.mouvement {
			v.mouvement = nil
			a.log.Warn(v.equipement.Nom+" : volet non arrivé à la position visée", "cible", m.Cible, "position", v.etat()[modele.Position])
		}
		if v.joignable && v.mouvement == nil && v.position != nil && maintenant.Sub(v.stableLe) >= a.d.repos {
			v.memoriser(*v.position)
		}
	}
	return relancer
}

// memoriser garde une position d'ouverture ; fermé, ou à 1 % près de la
// mémoire, rien ne change.
func (v *volet) memoriser(position int) {
	if position <= tolerance || (v.memoire != nil && proche(*v.memoire, position)) {
		return
	}
	v.memoire = &position
}

func proche(a, b int) bool { return a-b <= tolerance && b-a <= tolerance }

// recevoir applique une position donnée par la box. Appelé sous a.mu.
func (v *volet) recevoir(recue int, maintenant time.Time) {
	position := pleine(recue)
	if v.position == nil || *v.position != position || v.stableLe.IsZero() {
		v.stableLe = maintenant
	}
	v.position, v.misAJour = &position, maintenant.UTC()
	if m := v.mouvement; m != nil && proche(m.Cible, recue) {
		v.mouvement = nil
		v.memoriser(m.Cible)
	}
}

func (v *volet) etat() modele.Etat {
	if v.position == nil {
		return modele.Etat{}
	}
	return modele.Etat{modele.Ouvert: *v.position > 0, modele.Position: *v.position}
}

// dispo : appelé sous a.mu.
func (a *Adaptateur) dispo(joignable bool) modele.Disponibilite {
	switch {
	case !a.essaye:
		return modele.Inconnue
	case a.liaison == nil || !joignable:
		return modele.Injoignable
	}
	return modele.Disponible
}

// Etat d'un volet ou d'un thermostat déclaré.
func (a *Adaptateur) Etat(id string) modele.Instantane {
	a.mu.Lock()
	defer a.mu.Unlock()
	if t, ok := a.thermostats[id]; ok {
		i := modele.Instantane{Etat: t.etat(), Disponibilite: a.dispo(t.joignable), MisAJour: t.misAJour}
		if t.demande != nil {
			d := *t.demande
			i.Demande = &d
		}
		return i
	}
	v, ok := a.volets[id]
	if !ok {
		return modele.Instantane{Etat: modele.Etat{}, Disponibilite: modele.Inconnue}
	}
	i := modele.Instantane{Etat: v.etat(), Disponibilite: a.dispo(v.joignable), MisAJour: v.misAJour}
	if v.mouvement != nil {
		m := *v.mouvement
		i.Mouvement = &m
	}
	if v.memoire != nil {
		p := *v.memoire
		i.PositionMemorisee = &p
	}
	return i
}

// HorsInventaire : équipements de la box absents de la configuration (E02-REQ-20).
func (a *Adaptateur) HorsInventaire() []modele.Inconnu {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]modele.Inconnu, 0, len(a.inconnus))
	for _, i := range a.inconnus {
		out = append(out, i)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UniqueID < out[j].UniqueID })
	return out
}

// cible traduit une commande en position (Tydom_volets_setPosition.lua) :
// fermer vise 0, ouvrir rend la position mémorisée, ou 100.
func (v *volet) cible(c modele.Capacite, valeur any) (int, error) {
	switch x := valeur.(type) {
	case int:
		if c == modele.Position {
			return pleine(x), nil
		}
	case bool:
		if c != modele.Ouvert {
			break
		}
		switch {
		case !x:
			return 0, nil
		case v.memoire != nil:
			return pleine(*v.memoire), nil
		}
		return 100, nil
	}
	return 0, fmt.Errorf("commande %s = %v non prévue pour un volet", c, valeur)
}

// Commander envoie la position et rend la main dès que la box l'accepte (AD-5) :
// le mouvement se lit ensuite dans Etat. La valeur doit être normalisée.
func (a *Adaptateur) Commander(ctx context.Context, id string, c modele.Capacite, valeur any) (modele.Etat, error) {
	if t, ok := a.thermostats[id]; ok {
		return a.commanderThermostat(ctx, t, c, valeur)
	}
	v, ok := a.volets[id]
	if !ok {
		return nil, fmt.Errorf("équipement %q inconnu", id)
	}
	ctx, annuler := context.WithTimeoutCause(ctx, a.d.accuse, modele.ErrSansAccuse)
	defer annuler()

	v.envoi.Lock() // jusqu'à l'écriture vers la box, pas jusqu'à sa réponse
	a.mu.Lock()
	cible, err := v.cible(c, valeur)
	if err == nil && a.dispo(v.joignable) != modele.Disponible {
		err = modele.ErrInjoignable
	}
	if err != nil {
		a.mu.Unlock()
		v.envoi.Unlock()
		return nil, err
	}
	if v.attente != nil { // remplacée avant la réponse de la box
		v.attente.annule <- modele.ErrRemplacee
		v.attente = nil
	} else if v.mouvement == nil && v.position != nil && proche(cible, *v.position) {
		v.memoriser(*v.position) // cible déjà atteinte (AD-7)
		etat := v.etat()
		a.mu.Unlock()
		v.envoi.Unlock()
		return etat, nil
	}
	at := &attente{annule: make(chan error, 1)}
	v.attente, v.derniere = at, at
	l := a.liaison
	a.mu.Unlock()

	reponse := make(chan error, 1)
	err = l.commander(ctx, v.equipement.Adresse, "position", float64(cible), func(statut int) { reponse <- a.accepter(v, at, cible, statut) })
	v.envoi.Unlock()
	defer func() {
		a.mu.Lock()
		if v.attente == at {
			v.attente = nil
		}
		a.mu.Unlock()
	}()
	if err != nil {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		return nil, fmt.Errorf("%w : %w", modele.ErrInjoignable, err)
	}
	select {
	case err := <-reponse:
		if err != nil {
			return nil, err
		}
		return a.Etat(id).Etat, nil
	case err := <-at.annule:
		return nil, err
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
}

// accepter traite la réponse de la box dans la boucle de lecture, donc avant
// toute position reçue ensuite. Une réponse tardive vaut encore mouvement, sauf
// si une autre commande a suivi.
func (a *Adaptateur) accepter(v *volet, at *attente, cible, statut int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if statut < 200 || statut > 299 {
		a.log.Warn(v.equipement.Nom+" : commande refusée par la box Tydom", "statut", statut)
		return fmt.Errorf("%w : la box répond %d", modele.ErrInjoignable, statut)
	}
	if v.derniere == at {
		v.mouvement = &modele.Mouvement{Cible: cible, Depuis: time.Now().UTC()}
	}
	return nil
}
