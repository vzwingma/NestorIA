// Package deconz pilote les vrais équipements Zigbee par deCONZ, en
// transition jusqu'à la bascule Zigbee2MQTT (ADR-0006) : commande par l'API
// REST (PUT /lights/<id>/state), état et accusé par le flux d'événements
// WebSocket (E01-REQ-35, E01-REQ-36).
//
// Tout le code propre à deCONZ vit ici et dans faux/ ; seuls cmd/nestor-ia-hub
// et cmd/nestor-ia-sim importent ce paquet (AD-10, isolation_test.go). Le
// retirer revient à supprimer ces dossiers, les lignes d'enregistrement des
// commandes et les entrées deconz des YAML.
package deconz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Délais de reconnexion du flux (AD-4) et de surveillance de la connexion.
const (
	attenteMin  = time.Second
	attenteMax  = 30 * time.Second
	periodePing = 20 * time.Second
	delaiReseau = 10 * time.Second
)

// Options de connexion à deCONZ.
type Options struct {
	URL         string        // API REST, ex. http://192.168.1.83:9102
	Cle         string        // clé API propre au hub (NESTOR_IA_DECONZ_CLE), jamais journalisée
	DelaiAccuse time.Duration // attente de l'accusé d'une commande
	// Initial : derniers états connus, repris au démarrage (AD-27). La
	// disponibilité reste inconnue jusqu'au premier message.
	Initial map[string]modele.Instantane
}

type cleRessource struct{ genre, id string }

type identiteLumiere struct{ id, uniqueID string }

type attente struct {
	depuis      time.Time // début de l'envoi : un état reçu avant ne confirme rien (AD-13)
	ordreEnvoi  uint64
	finEnvoi    uint64
	lumiere     identiteLumiere
	attendu     modele.Etat
	observes    modele.Etat
	dejaAtteint bool
	confirme    modele.Etat
	fin         chan struct{}
	annule      chan struct{}
	erreur      error
}

// Champs affectés ; vrai si observé sur le flux depuis la dernière invalidation.
type preuveReprise map[modele.Capacite]bool

type incertitude struct {
	apres      uint64
	enCours    *attente                 // PUT abandonné dont le résultat local est encore inconnu
	ressources map[string]preuveReprise // par uniqueid, indépendamment de l'id REST
}

// Adaptateur relie les équipements deCONZ déclarés à l'API REST et au flux
// d'événements de deCONZ.
type Adaptateur struct {
	rest        *client
	delaiAccuse time.Duration
	log         *slog.Logger
	ferme       <-chan struct{} // fermé par Fermer
	arreter     context.CancelFunc
	fini        chan struct{}
	ordre       atomic.Uint64

	mu         sync.Mutex
	equipement map[string]modele.Equipement // par id
	ressources map[cleRessource]string      // ressource deCONZ -> id d'équipement
	joignables map[cleRessource]bool        // disponibilité par ressource
	lumiere    map[string]string            // id d'équipement -> id de la lumière deCONZ commandée
	etats      map[string]modele.Etat       // par id
	misAJour   map[string]time.Time         // par id
	suivi      map[cleRessource]*suiviRessource
	attentes   map[string]*attente       // dernière commande non terminée, par id
	emissions  map[string]chan struct{}  // un seul PUT en vol par id, pas d'attente d'accusé
	incertains map[string]*incertitude   // confiance dans le cache, indépendante de la disponibilité
	inconnus   map[string]modele.Inconnu // par adresse (MAC et endpoint)
	connecte   bool                      // flux ouvert et état relu
	relu       bool                      // une relecture au moins depuis le démarrage
}

// Nouveau crée l'adaptateur et lance, en tâche de fond, la connexion au flux
// d'événements, la relecture de l'état et la reconnexion (AD-4). deCONZ
// absent au démarrage n'empêche pas le hub de démarrer : ses équipements
// restent indisponibles jusqu'à la connexion.
func Nouveau(opts Options, equipements []modele.Equipement, log *slog.Logger) (*Adaptateur, error) {
	u, err := url.Parse(opts.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("URL deCONZ %q invalide (attendu : http://hôte:port)", opts.URL)
	}
	if opts.Cle == "" {
		return nil, errors.New("clé API deCONZ absente (NESTOR_IA_DECONZ_CLE)")
	}
	if opts.DelaiAccuse <= 0 {
		opts.DelaiAccuse = 2 * time.Second
	}
	a := &Adaptateur{
		rest: &client{base: u.Scheme + "://" + u.Host, cle: opts.Cle, http: &http.Client{
			Timeout: delaiReseau,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}},
		delaiAccuse: opts.DelaiAccuse,
		log:         log,
		fini:        make(chan struct{}),
		equipement:  map[string]modele.Equipement{},
		ressources:  map[cleRessource]string{},
		joignables:  map[cleRessource]bool{},
		lumiere:     map[string]string{},
		etats:       map[string]modele.Etat{},
		misAJour:    map[string]time.Time{},
		suivi:       map[cleRessource]*suiviRessource{},
		attentes:    map[string]*attente{},
		emissions:   map[string]chan struct{}{},
		incertains:  map[string]*incertitude{},
		inconnus:    map[string]modele.Inconnu{},
	}
	for _, e := range equipements {
		a.equipement[e.ID] = e
		a.etats[e.ID] = modele.Etat{}
		a.emissions[e.ID] = make(chan struct{}, 1)
		// Dernier état connu, repris sans rien envoyer (AD-27).
		if i, ok := opts.Initial[e.ID]; ok {
			for c, v := range i.Etat {
				a.etats[e.ID][c] = v
			}
			a.misAJour[e.ID] = i.MisAJour
		}
	}
	ctx, arreter := context.WithCancel(context.Background())
	a.ferme, a.arreter = ctx.Done(), arreter
	go a.boucle(ctx)
	return a, nil
}

// Fermer coupe le flux et arrête la reconnexion.
func (a *Adaptateur) Fermer() {
	a.arreter()
	<-a.fini
}

// boucle : connexion, relecture, lecture du flux ; à la coupure, équipements
// injoignables et reconnexion après 1 s, 2 s, 4 s... 30 s au plus (AD-4).
func (a *Adaptateur) boucle(ctx context.Context) {
	defer close(a.fini)
	attente := attenteMin
	for {
		etaitConnecte, err := a.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if etaitConnecte {
			attente = attenteMin
		}
		a.log.Warn("flux deCONZ coupé : équipements deconz injoignables jusqu'à la reconnexion",
			"erreur", a.rest.masquerTexte(fmt.Sprint(err)), "reconnexion", attente.String())
		select {
		case <-ctx.Done():
			return
		case <-time.After(attente):
		}
		attente = min(2*attente, attenteMax)
	}
}

// session ouvre le flux, puis lit en parallèle les événements et l'inventaire.
// Les équipements ne sont disponibles qu'après la première relecture.
func (a *Adaptateur) session(ctx context.Context) (etaitConnecte bool, err error) {
	var conf struct {
		PortWebSocket int `json:"websocketport"`
	}
	if err := a.rest.lire(ctx, "/config", &conf); err != nil {
		return false, err
	}
	cible, err := urlFlux(a.rest.base, conf.PortWebSocket)
	if err != nil {
		return false, err
	}
	cctx, annuler := context.WithTimeout(ctx, delaiReseau)
	conn, _, err := websocket.Dial(cctx, cible, &websocket.DialOptions{HTTPClient: a.rest.http})
	annuler()
	if err != nil {
		return false, fmt.Errorf("flux deCONZ %s : %w", cible, err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)

	sctx, fin := context.WithCancel(ctx)
	relectures := &relectures{demandes: make(chan struct{}, 1)}
	relectures.demander()
	resultat := make(chan error, 1)
	go func() {
		err := a.recharger(sctx, relectures, cible)
		resultat <- err
		if err != nil {
			conn.CloseNow()
		}
	}()
	defer func() {
		fin()
		etaitConnecte = a.deconnecter()
		if erreurRelecture := <-resultat; erreurRelecture != nil && ctx.Err() == nil {
			err = erreurRelecture
		}
	}()
	go surveiller(sctx, conn)
	for {
		_, data, err := conn.Read(sctx)
		if err != nil {
			return false, err
		}
		a.traiter(relectures, data, a.horodater())
	}
}

// urlFlux construit l'adresse du flux WebSocket à partir de l'URL REST et du
// websocketport annoncé par /config (IPv6 compris).
func urlFlux(base string, port int) (string, error) {
	if port <= 0 {
		return "", errors.New("deCONZ n'annonce pas de port WebSocket (websocketport absent ou nul dans /config)")
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	schema := "ws"
	if u.Scheme == "https" {
		schema = "wss"
	}
	return schema + "://" + net.JoinHostPort(u.Hostname(), strconv.Itoa(port)), nil
}

// surveiller envoie un ping régulier : un deCONZ arrêté sans fermer la
// connexion coupe ainsi le flux au lieu de le laisser muet.
func surveiller(ctx context.Context, conn *websocket.Conn) {
	t := time.NewTicker(periodePing)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pctx, annuler := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pctx)
			annuler()
			if err != nil {
				conn.CloseNow()
				return
			}
		}
	}
}

// deconnecter marque le flux coupé et libère les commandes en attente
// d'accusé : elles ne le recevront plus (503 injoignable, pas 504).
func (a *Adaptateur) deconnecter() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	etaitConnecte := a.connecte
	a.connecte = false
	for id, at := range a.attentes {
		a.invaliderConfiance(id, at)
		at.invalider(modele.ErrInjoignable)
	}
	clear(a.attentes)
	return etaitConnecte
}

type evenementRecu struct {
	evenement
	recu reception
}

type reception struct {
	heure time.Time
	ordre uint64
}

func (a *Adaptateur) horodater() reception {
	ordre := a.ordre.Add(1) // départage les observations dans le même tic d'horloge
	return reception{heure: time.Now(), ordre: ordre}
}

type relectures struct {
	demandes  chan struct{}
	enCours   bool
	enAttente []evenementRecu // changements sans association utilisable avant le prochain instantané
}

// demander regroupe les demandes reçues pendant une relecture. Sous a.mu
// dès que la lecture du WebSocket a démarré.
func (r *relectures) demander() {
	r.enCours = true
	select {
	case r.demandes <- struct{}{}:
	default:
	}
}

func (a *Adaptateur) recharger(ctx context.Context, r *relectures, cible string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-r.demandes:
			premiere, err := a.relire(ctx, r)
			if ctx.Err() != nil {
				return nil
			}
			if err != nil {
				return err
			}
			if premiere {
				a.log.Info("connecté au flux deCONZ : "+modele.Compter(len(a.equipement), "équipement"), "flux", cible)
			}
		}
	}
}

type fraicheur struct {
	date time.Time // date de la valeur sur la passerelle si elle est connue
	recu reception // ordre local pour une valeur non datée ou des dates égales
}

func (f fraicheur) precede(ancien fraicheur) bool {
	if !f.date.IsZero() && !ancien.date.IsZero() && !f.date.Equal(ancien.date) {
		return f.date.Before(ancien.date)
	}
	return f.recu.ordre < ancien.recu.ordre
}

type suiviRessource struct {
	uniqueID  string
	valeurs   map[modele.Capacite]fraicheur
	joignable uint64
}

// relire lit /lights et /sensors : correspondance uniqueid → ressources,
// état initial et équipements hors inventaire.
func (a *Adaptateur) relire(ctx context.Context, relectures *relectures) (bool, error) {
	recu := a.horodater() // avant la lecture : l'état lu date au plus tôt d'ici
	lus := map[string]map[string]ressource{}
	for _, genre := range []string{genreLumieres, genreCapteurs} {
		var l map[string]ressource
		if err := a.rest.lire(ctx, "/"+genre, &l); err != nil {
			return false, err
		}
		lus[genre] = l
	}
	maintenant := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	ancienSuivi, anciennesDispos := a.suivi, a.joignables
	a.ressources = map[cleRessource]string{}
	a.suivi = map[cleRessource]*suiviRessource{}
	a.joignables = map[cleRessource]bool{}
	a.lumiere = map[string]string{}
	vus := map[string]bool{}
	for _, genre := range []string{genreLumieres, genreCapteurs} {
		ids := make([]string, 0, len(lus[genre]))
		for id := range lus[genre] {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return numero(ids[i]) < numero(ids[j]) })
		for _, idr := range ids {
			r := lus[genre][idr]
			if ignoree(r) {
				continue
			}
			k := cleRessource{genre, idr}
			eqID, ok := a.rattacher(r.UniqueID)
			if !ok {
				adr := adresseDe(r.UniqueID)
				vus[adr] = true
				if _, deja := a.inconnus[adr]; !deja {
					a.inconnus[adr] = modele.Inconnu{
						Protocole: Protocole, UniqueID: adr, NomPasserelle: r.Nom,
						Modele: r.Modele, Fabricant: r.Fabricant, VuLe: maintenant.UTC(),
					}
				}
				continue
			}
			a.ressources[k] = eqID
			if suivi := ancienSuivi[k]; suivi != nil && suivi.uniqueID == r.UniqueID {
				a.suivi[k] = suivi
				if suivi.joignable > recu.ordre {
					a.joignables[k] = anciennesDispos[k]
				}
			} else {
				a.suivi[k] = &suiviRessource{uniqueID: r.UniqueID, valeurs: map[modele.Capacite]fraicheur{}}
			}
			if _, deja := a.lumiere[eqID]; !deja && genre == genreLumieres {
				a.lumiere[eqID] = idr
			}
			a.noterDisponibilite(k, r.State, r.Config, recu)
			lastseen, _ := heureDeconz(r.LastSeen)
			valeurs := a.fusionnerEtat(k, eqID, r.State, lastseen, recu)
			if genre == genreLumieres {
				a.noterPreuveReprise(eqID, r.UniqueID, valeurs, recu, true)
			}
		}
	}
	for adr := range a.inconnus {
		if !vus[adr] {
			delete(a.inconnus, adr)
		}
	}
	premiere := !a.connecte
	enCours := len(relectures.demandes) > 0
	restants := relectures.enAttente[:0]
	for _, ev := range relectures.enAttente {
		if !a.appliquerEvenement(ev) && enCours && ev.recu.ordre > recu.ordre {
			restants = append(restants, ev)
		}
	}
	clear(relectures.enAttente[len(restants):])
	relectures.enAttente, relectures.enCours = restants, enCours
	a.connecte, a.relu = true, true
	return premiere, nil
}

func numero(id string) int {
	n, err := strconv.Atoi(id)
	if err != nil {
		return 1 << 30
	}
	return n
}

// rattacher trouve l'équipement déclaré d'une ressource (AD-2). Appelé sous a.mu.
func (a *Adaptateur) rattacher(uniqueid string) (string, bool) {
	for id, e := range a.equipement {
		if rattachee(uniqueid, e.Adresse) {
			return id, true
		}
	}
	return "", false
}

// evenement du flux deCONZ.
type evenement struct {
	T        string         `json:"t"`
	E        string         `json:"e"`
	R        string         `json:"r"`
	ID       string         `json:"id"`
	UniqueID string         `json:"uniqueid"`
	State    map[string]any `json:"state"`
	Config   map[string]any `json:"config"`
	Attr     struct {
		LastSeen string `json:"lastseen"`
	} `json:"attr"`
}

// traiter applique un événement : « changed » met à jour l'état ou la
// disponibilité (E01-REQ-36), « added » et « deleted » relancent la relecture.
func (a *Adaptateur) traiter(r *relectures, data []byte, recu reception) {
	ev := evenementRecu{recu: recu}
	if err := json.Unmarshal(data, &ev.evenement); err != nil {
		a.log.Warn("événement deCONZ illisible", "erreur", err)
		return
	}
	if ev.T != "event" || (ev.R != genreLumieres && ev.R != genreCapteurs) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch ev.E {
	case "added", "deleted":
		r.demander()
	case "changed":
		if (!a.connecte || !a.appliquerEvenement(ev)) && r.enCours {
			r.enAttente = append(r.enAttente, ev)
		}
	}
}

// appliquerEvenement renvoie faux si l'inventaire ne connaît pas la ressource.
// Seul ce chemin peut accuser réception d'une commande par le flux.
func (a *Adaptateur) appliquerEvenement(ev evenementRecu) bool {
	k := cleRessource{ev.R, ev.ID}
	eqID, ok := a.ressources[k]
	if !ok || (ev.UniqueID != "" && ev.UniqueID != a.suivi[k].uniqueID) {
		return false
	}
	a.noterDisponibilite(k, ev.State, ev.Config, ev.recu)
	a.noterActivite(eqID, ev.Attr.LastSeen)
	valeurs := a.fusionnerEtat(k, eqID, ev.State, time.Time{}, ev.recu)
	if k.genre != genreLumieres || len(valeurs) == 0 {
		return true
	}
	lumiere := identiteLumiere{k.id, a.suivi[k].uniqueID}
	a.noterPreuveReprise(eqID, lumiere.uniqueID, valeurs, ev.recu, false)
	at := a.attentes[eqID]
	if at != nil && at.lumiere == lumiere && !at.depuis.IsZero() &&
		!ev.recu.heure.Before(at.depuis) && ev.recu.ordre > at.ordreEnvoi && at.confirme == nil {
		maps.Copy(at.observes, valeurs)
		if satisfait(at.observes, at.attendu) && satisfait(a.etats[eqID], at.attendu) {
			at.confirme = copie(a.etats[eqID])
			close(at.fin)
		}
	}
	return true
}

// invaliderConfiance conserve les champs de tous les envois encore en cause,
// mais écarte les preuves antérieures. Appelé sous a.mu.
func (a *Adaptateur) invaliderConfiance(id string, at *attente) {
	if at.ordreEnvoi == 0 {
		return
	}
	i := a.incertains[id]
	if i == nil {
		i = &incertitude{ressources: map[string]preuveReprise{}}
		a.incertains[id] = i
	}
	if at.finEnvoi == 0 {
		i.enCours = at
		return
	}
	i.invalider(at, a.horodater().ordre)
}

func (i *incertitude) invalider(at *attente, apres uint64) {
	i.apres = apres
	champs := i.ressources[at.lumiere.uniqueID]
	if champs == nil {
		champs = preuveReprise{}
		i.ressources[at.lumiere.uniqueID] = champs
	}
	for c := range at.attendu {
		champs[c] = false
	}
	for _, preuve := range i.ressources {
		for c := range preuve {
			preuve[c] = false
		}
	}
}

// noterPreuveReprise ne complète jamais les observations d'une commande.
// Toute preuve doit suivre la fin de l'ancien PUT ; une relecture doit être complète à elle seule.
func (a *Adaptateur) noterPreuveReprise(id, uniqueID string, valeurs modele.Etat, recu reception, instantane bool) {
	i := a.incertains[id]
	if i == nil || i.enCours != nil || recu.ordre <= i.apres || uniqueID == "" {
		return
	}
	preuve, ok := i.ressources[uniqueID]
	if !ok {
		return
	}
	complet := true
	for c, vu := range preuve {
		_, present := valeurs[c]
		if !instantane && present {
			preuve[c] = true
		}
		complet = complet && (present || (!instantane && vu))
	}
	if complet {
		delete(i.ressources, uniqueID)
		if len(i.ressources) == 0 {
			delete(a.incertains, id)
		}
	}
}

func (a *Adaptateur) noterDisponibilite(k cleRessource, state, config map[string]any, recu reception) {
	suivi := a.suivi[k]
	if j, connue := joignable(k.genre, state, config); connue && recu.ordre >= suivi.joignable {
		a.joignables[k] = j
		suivi.joignable = recu.ordre
	}
}

func (a *Adaptateur) noterActivite(id, lastseen string) {
	if heure, ok := heureDeconz(lastseen); ok && heure.After(a.misAJour[id]) {
		a.misAJour[id] = heure
	}
}

// fusionnerEtat compare les valeurs d'une même ressource, et non l'heure
// globale de l'équipement (une autre ressource peut l'avoir déjà avancée).
// Le retour ne contient que les valeurs acceptées ; appelé sous a.mu.
func (a *Adaptateur) fusionnerEtat(k cleRessource, eqID string, state map[string]any, lastseen time.Time, recu reception) modele.Etat {
	valeurs := depuisDeconz(a.equipement[eqID], k.genre, state)
	date, _ := heureDeconz(fmt.Sprint(state["lastupdated"]))
	ordre := fraicheur{date: date, recu: recu}
	suivi := a.suivi[k]
	etat := a.etats[eqID]
	for c, v := range valeurs {
		if ordre.precede(suivi.valeurs[c]) {
			delete(valeurs, c)
			continue
		}
		suivi.valeurs[c] = ordre
		etat[c] = v
	}
	if len(valeurs) == 0 {
		return valeurs
	}
	heure := date
	if heure.IsZero() {
		heure = lastseen
	}
	if heure.IsZero() {
		heure = recu.heure
	}
	// Plusieurs ressources par équipement : misAJour ne recule jamais.
	if heure.After(a.misAJour[eqID]) {
		a.misAJour[eqID] = heure
	}
	if at := a.attentes[eqID]; at != nil && !satisfait(etat, at.attendu) {
		at.dejaAtteint = false
	}
	return valeurs
}

func copie(e modele.Etat) modele.Etat {
	c := make(modele.Etat, len(e))
	for k, v := range e {
		c[k] = v
	}
	return c
}

// dispo calcule la disponibilité d'un équipement. Appelé sous a.mu.
func (a *Adaptateur) dispo(id string) modele.Disponibilite {
	if !a.relu {
		return modele.Inconnue
	}
	if !a.connecte {
		return modele.Injoignable
	}
	trouve := false
	for k, eqID := range a.ressources {
		if eqID != id {
			continue
		}
		trouve = true
		if j, connue := a.joignables[k]; connue && !j {
			return modele.Injoignable
		}
	}
	if !trouve {
		return modele.Injoignable
	}
	return modele.Disponible
}

// Etat renvoie l'état connu, la disponibilité et l'heure du dernier état
// reçu d'un équipement.
func (a *Adaptateur) Etat(id string) modele.Instantane {
	a.mu.Lock()
	defer a.mu.Unlock()
	return modele.Instantane{Etat: copie(a.etats[id]), Disponibilite: a.dispo(id), MisAJour: a.misAJour[id]}
}

// HorsInventaire renvoie les équipements présentés par deCONZ sans entrée
// dans la configuration (E01-REQ-39).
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

// Commander envoie la commande par PUT /lights/<id>/state et attend
// l'événement du flux qui porte l'état demandé (AD-3). La valeur doit être
// normalisée (modele.NormaliserValeur).
func (a *Adaptateur) Commander(ctx context.Context, id string, c modele.Capacite, v any) (_ modele.Etat, err error) {
	a.mu.Lock()
	eq, ok := a.equipement[id]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("équipement %q inconnu", id)
	}
	if a.dispo(id) != modele.Disponible || a.lumiere[id] == "" {
		a.mu.Unlock()
		return nil, modele.ErrInjoignable
	}
	// Une nouvelle commande remplace celle qui attend encore son accusé.
	if ancienne := a.attentes[id]; ancienne != nil {
		a.invaliderConfiance(id, ancienne)
		ancienne.invalider(modele.ErrRemplacee)
	}
	at := &attente{fin: make(chan struct{}), annule: make(chan struct{})}
	a.attentes[id] = at
	emission := a.emissions[id]
	a.mu.Unlock()
	defer func() { a.retirer(id, at, err) }()
	// Un seul délai couvre le PUT et l'accusé.
	dctx, annuler := context.WithTimeout(ctx, a.delaiAccuse)
	defer annuler()
	select {
	case emission <- struct{}{}:
	case <-at.annule:
		return nil, at.erreur
	case <-dctx.Done():
		return nil, a.erreurAttente(ctx, at)
	}
	resultat := make(chan error, 1)
	go func() {
		err := a.envoyer(dctx, eq, at, c, v)
		<-emission
		resultat <- err
	}()
	select {
	case err := <-resultat:
		if err != nil {
			return nil, a.erreurEmission(ctx, dctx, at, err)
		}
	case <-at.annule:
		return nil, at.erreur
	case <-dctx.Done():
		return nil, a.erreurAttente(ctx, at)
	}
	if etat, err := a.accuse(id, at); etat != nil || err != nil {
		return etat, err
	}
	// La réponse deCONZ est valide, mais seul le flux confirme un changement.
	select {
	case <-at.fin:
		return a.accuse(id, at)
	case <-at.annule:
		return nil, at.erreur
	case <-dctx.Done():
		return nil, a.erreurAttente(ctx, at)
	}
}

func (at *attente) invalider(err error) {
	at.erreur = err
	close(at.annule)
}

func (a *Adaptateur) envoyer(ctx context.Context, eq modele.Equipement, at *attente, c modele.Capacite, v any) error {
	a.mu.Lock()
	if at.erreur != nil || ctx.Err() != nil || a.dispo(eq.ID) != modele.Disponible || a.lumiere[eq.ID] == "" {
		a.mu.Unlock()
		return modele.ErrInjoignable
	}
	id := a.lumiere[eq.ID]
	etat := a.etats[eq.ID]
	memoire, _ := etat[modele.Niveau].(int)
	corps, attendu, err := versDeconz(eq, c, v, memoire)
	if err != nil {
		a.mu.Unlock()
		return err
	}
	at.lumiere = identiteLumiere{id, a.suivi[cleRessource{genreLumieres, id}].uniqueID}
	at.attendu = attendu
	at.observes = modele.Etat{}
	// Le flux peut ne publier que les valeurs qui changent.
	// Sur un état incertain, seuls les événements frais peuvent les fournir.
	if a.incertains[eq.ID] == nil {
		at.dejaAtteint = satisfait(etat, attendu)
		for capacite, valeur := range attendu {
			if connue, ok := etat[capacite]; ok && modele.MemeValeur(connue, valeur) {
				at.observes[capacite] = connue
			}
		}
	}
	envoi := a.horodater()
	at.depuis, at.ordreEnvoi = envoi.heure, envoi.ordre
	a.mu.Unlock()
	// Même remplacé, un PUT parti conserve le créneau jusqu'à la fin de son
	// émission bornée. Annuler l'attente du client n'annule pas cet envoi ;
	// fermer l'adaptateur, si.
	fin, _ := ctx.Deadline()
	contexteEnvoi, annuler := context.WithDeadline(context.WithoutCancel(ctx), fin)
	defer annuler()
	go func() {
		select {
		case <-a.ferme:
			annuler()
		case <-contexteEnvoi.Done():
		}
	}()
	err = a.rest.commanderEtat(contexteEnvoi, id, corps)
	a.mu.Lock()
	at.finEnvoi = a.horodater().ordre
	if i := a.incertains[eq.ID]; i != nil && i.enCours == at {
		i.enCours = nil
		i.invalider(at, at.finEnvoi)
	}
	a.mu.Unlock()
	if err != nil {
		if errors.Is(contexteEnvoi.Err(), context.DeadlineExceeded) {
			return modele.ErrSansAccuse
		}
		return fmt.Errorf("%w : %w", modele.ErrInjoignable, err)
	}
	return nil
}

func (a *Adaptateur) accuse(id string, at *attente) (modele.Etat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case at.erreur != nil:
		return nil, at.erreur
	case a.dispo(id) != modele.Disponible || a.lumiere[id] != at.lumiere.id:
		return nil, modele.ErrInjoignable
	case a.suivi[cleRessource{genreLumieres, at.lumiere.id}].uniqueID != at.lumiere.uniqueID:
		return nil, modele.ErrInjoignable
	case at.confirme != nil:
		delete(a.attentes, id)
		return at.confirme, nil
	case at.dejaAtteint:
		// deCONZ n'émet rien si l'état, déjà atteint au début du PUT, ne
		// change pas. Un événement contraire invalide ce raccourci.
		delete(a.attentes, id)
		return copie(a.etats[id]), nil
	default:
		return nil, nil
	}
}

func (a *Adaptateur) erreurEmission(ctx, dctx context.Context, at *attente, err error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case at.erreur != nil:
		return at.erreur
	case ctx.Err() != nil:
		return ctx.Err()
	case dctx.Err() != nil:
		return modele.ErrSansAccuse
	default:
		return err
	}
}

func (a *Adaptateur) erreurAttente(ctx context.Context, at *attente) error {
	return a.erreurEmission(ctx, ctx, at, modele.ErrSansAccuse)
}

func (a *Adaptateur) retirer(id string, cible *attente, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.attentes[id] == cible {
		var refus refusCommandeDeconz
		if !errors.As(err, &refus) {
			a.invaliderConfiance(id, cible)
		}
		delete(a.attentes, id)
	}
}
