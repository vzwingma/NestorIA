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
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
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

type attente struct {
	depuis   time.Time // début de l'envoi : un état reçu avant ne confirme rien (AD-13)
	attendu  modele.Etat
	fin      chan modele.Etat
	remplace chan struct{}
	coupe    chan struct{} // fermé quand le flux se coupe (ErrInjoignable)
}

// Adaptateur relie les équipements deCONZ déclarés à l'API REST et au flux
// d'événements de deCONZ.
type Adaptateur struct {
	rest        *client
	delaiAccuse time.Duration
	log         *slog.Logger
	arreter     context.CancelFunc
	fini        chan struct{}

	mu         sync.Mutex
	equipement map[string]modele.Equipement // par id
	ressources map[cleRessource]string      // ressource deCONZ -> id d'équipement
	joignables map[cleRessource]bool        // disponibilité par ressource
	lumiere    map[string]string            // id d'équipement -> id de la lumière deCONZ commandée
	etats      map[string]modele.Etat       // par id
	misAJour   map[string]time.Time         // par id
	attentes   map[string][]*attente        // par id
	inconnus   map[string]modele.Inconnu    // par adresse (MAC et endpoint)
	connecte   bool                         // flux ouvert et état relu
	relu       bool                         // une relecture au moins depuis le démarrage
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
		rest:        &client{base: u.Scheme + "://" + u.Host, cle: opts.Cle, http: &http.Client{Timeout: delaiReseau}},
		delaiAccuse: opts.DelaiAccuse,
		log:         log,
		fini:        make(chan struct{}),
		equipement:  map[string]modele.Equipement{},
		ressources:  map[cleRessource]string{},
		joignables:  map[cleRessource]bool{},
		lumiere:     map[string]string{},
		etats:       map[string]modele.Etat{},
		misAJour:    map[string]time.Time{},
		attentes:    map[string][]*attente{},
		inconnus:    map[string]modele.Inconnu{},
	}
	for _, e := range equipements {
		a.equipement[e.ID] = e
		a.etats[e.ID] = modele.Etat{}
		// Dernier état connu, repris sans rien envoyer (AD-27).
		if i, ok := opts.Initial[e.ID]; ok {
			for c, v := range i.Etat {
				a.etats[e.ID][c] = v
			}
			a.misAJour[e.ID] = i.MisAJour
		}
	}
	ctx, arreter := context.WithCancel(context.Background())
	a.arreter = arreter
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
		a.deconnecter()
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

// session ouvre le flux, relit l'état puis traite les événements jusqu'à la
// coupure. etaitConnecte indique que la relecture a abouti.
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
	conn, _, err := websocket.Dial(cctx, cible, nil)
	annuler()
	if err != nil {
		return false, fmt.Errorf("flux deCONZ %s : %w", cible, err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)

	// Flux ouvert d'abord, relecture ensuite : aucun changement n'est perdu
	// entre les deux (AD-4).
	if err := a.relire(ctx); err != nil {
		return false, err
	}
	a.mu.Lock()
	a.connecte, a.relu = true, true
	a.mu.Unlock()
	a.log.Info("connecté au flux deCONZ", "flux", cible, "equipements", len(a.equipement))

	sctx, fin := context.WithCancel(ctx)
	defer fin()
	go surveiller(sctx, conn)
	for {
		_, data, err := conn.Read(sctx)
		if err != nil {
			return true, err
		}
		if err := a.traiter(sctx, data); err != nil {
			return true, err
		}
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
func (a *Adaptateur) deconnecter() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.connecte = false
	for id, l := range a.attentes {
		for _, at := range l {
			close(at.coupe)
		}
		delete(a.attentes, id)
	}
}

// relire lit /lights et /sensors : correspondance uniqueid → ressources,
// état initial et équipements hors inventaire.
func (a *Adaptateur) relire(ctx context.Context) error {
	recu := time.Now() // avant la lecture : l'état lu date au plus tôt d'ici
	lus := map[string]map[string]ressource{}
	for _, genre := range []string{genreLumieres, genreCapteurs} {
		var l map[string]ressource
		if err := a.rest.lire(ctx, "/"+genre, &l); err != nil {
			return err
		}
		lus[genre] = l
	}
	maintenant := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ressources = map[cleRessource]string{}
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
			if _, deja := a.lumiere[eqID]; !deja && genre == genreLumieres {
				a.lumiere[eqID] = idr
			}
			if j, connue := joignable(genre, r.State, r.Config); connue {
				a.joignables[k] = j
			}
			heure, ok := heureDeconz(fmt.Sprint(r.State["lastupdated"]))
			if !ok {
				heure, ok = heureDeconz(r.LastSeen)
			}
			if !ok {
				heure = maintenant
			}
			a.appliquer(eqID, genre, r.State, heure, recu)
		}
	}
	for adr := range a.inconnus {
		if !vus[adr] {
			delete(a.inconnus, adr)
		}
	}
	return nil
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
	T      string         `json:"t"`
	E      string         `json:"e"`
	R      string         `json:"r"`
	ID     string         `json:"id"`
	State  map[string]any `json:"state"`
	Config map[string]any `json:"config"`
}

// traiter applique un événement : « changed » met à jour l'état ou la
// disponibilité (E01-REQ-36), « added » et « deleted » relancent la relecture.
func (a *Adaptateur) traiter(ctx context.Context, data []byte) error {
	recu := time.Now()
	var ev evenement
	if err := json.Unmarshal(data, &ev); err != nil {
		a.log.Warn("événement deCONZ illisible", "erreur", err)
		return nil
	}
	if ev.T != "event" || (ev.R != genreLumieres && ev.R != genreCapteurs) {
		return nil
	}
	switch ev.E {
	case "added", "deleted":
		return a.relire(ctx)
	case "changed":
	default:
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	k := cleRessource{ev.R, ev.ID}
	eqID, ok := a.ressources[k]
	if !ok {
		return nil
	}
	if j, connue := joignable(ev.R, ev.State, ev.Config); connue {
		a.joignables[k] = j
	}
	if len(ev.State) > 0 {
		a.appliquer(eqID, ev.R, ev.State, recu, recu)
	}
	return nil
}

// appliquer fusionne un état reçu et libère les commandes qu'il confirme
// (AD-3) : celles envoyées avant sa réception recu (AD-13). heure est celle de
// l'état lui-même. Appelé sous a.mu.
func (a *Adaptateur) appliquer(eqID, genre string, state map[string]any, heure, recu time.Time) {
	valeurs := depuisDeconz(a.equipement[eqID], genre, state)
	if len(valeurs) == 0 {
		return
	}
	etat := a.etats[eqID]
	for c, v := range valeurs {
		etat[c] = v
	}
	// Plusieurs ressources par équipement : misAJour ne recule jamais.
	if heure.After(a.misAJour[eqID]) {
		a.misAJour[eqID] = heure
	}
	restantes := a.attentes[eqID][:0]
	for _, at := range a.attentes[eqID] {
		if !recu.Before(at.depuis) && concerne(valeurs, at.attendu) && satisfait(etat, at.attendu) {
			at.fin <- copie(etat)
			continue
		}
		restantes = append(restantes, at)
	}
	a.attentes[eqID] = restantes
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
func (a *Adaptateur) Commander(ctx context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	a.mu.Lock()
	eq, ok := a.equipement[id]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("équipement %q inconnu", id)
	}
	idLumiere, commandable := a.lumiere[id]
	if a.dispo(id) != modele.Disponible || !commandable {
		a.mu.Unlock()
		return nil, modele.ErrInjoignable
	}
	memoire, _ := a.etats[id][modele.Niveau].(int)
	corps, attendu, err := versDeconz(eq, c, v, memoire)
	if err != nil {
		a.mu.Unlock()
		return nil, err
	}
	// deCONZ n'émet pas d'événement quand rien ne change : un état déjà
	// atteint est confirmé par la réponse au PUT.
	dejaAtteint := satisfait(a.etats[id], attendu)
	// Une nouvelle commande remplace celle qui attend encore son accusé.
	for _, ancienne := range a.attentes[id] {
		close(ancienne.remplace)
	}
	at := &attente{depuis: time.Now(), attendu: attendu, fin: make(chan modele.Etat, 1), remplace: make(chan struct{}), coupe: make(chan struct{})}
	a.attentes[id] = []*attente{at}
	a.mu.Unlock()

	defer a.retirer(id, at)
	// Un seul délai couvre le PUT et l'accusé.
	dctx, annuler := context.WithTimeout(ctx, a.delaiAccuse)
	defer annuler()
	if err := a.rest.commanderEtat(dctx, idLumiere, corps); err != nil {
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case errors.Is(dctx.Err(), context.DeadlineExceeded):
			return nil, modele.ErrSansAccuse
		}
		return nil, fmt.Errorf("%w : %v", modele.ErrInjoignable, err)
	}
	if dejaAtteint {
		// Nouveau contrôle sous verrou : un événement contraire arrivé pendant
		// le PUT oblige à attendre l'événement de la commande.
		a.mu.Lock()
		if satisfait(a.etats[id], attendu) {
			etat := copie(a.etats[id])
			a.mu.Unlock()
			return etat, nil
		}
		a.mu.Unlock()
	}
	select {
	case etat := <-at.fin:
		return etat, nil
	case <-at.remplace:
		return nil, modele.ErrRemplacee
	case <-at.coupe:
		return nil, modele.ErrInjoignable
	case <-dctx.Done():
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, modele.ErrSansAccuse
	}
}

func (a *Adaptateur) retirer(id string, cible *attente) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l := a.attentes[id]
	for i, at := range l {
		if at == cible {
			a.attentes[id] = append(l[:i], l[i+1:]...)
			return
		}
	}
}
