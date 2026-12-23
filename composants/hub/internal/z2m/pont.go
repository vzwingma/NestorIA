package z2m

// Zigbee2MQTT lui-même (« bridge ») : en service ou non, équipements appairés,
// santé, carte et archive (E04 AD-9, AD-10). Le hub ne lui demande que la carte
// et l'archive.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// CleBroker : mesure technique du broker MQTT.
const CleBroker = "mosquitto"

const (
	sujetPont      = Racine + "/bridge/state"
	sujetAppaires  = Racine + "/bridge/devices"
	sujetDemandes  = Racine + "/bridge/request/"
	sujetReponses  = Racine + "/bridge/response/"
	demandeCarte   = "networkmap"
	demandeArchive = "backup"
	// delaiCarte : le relevé interroge chaque routeur, jusqu'à 2 min.
	delaiCarte = 3 * time.Minute
	// delaiArchive, puis delaiPont si la liaison vient de démarrer.
	delaiArchive = 30 * time.Second
	delaiPont    = 30 * time.Second
	coordinateur = "Coordinator"
)

var errPontArrete = errors.New("Zigbee2MQTT n'est pas en service")

// appaire : un équipement du réseau Zigbee (bridge/devices).
type appaire struct {
	IEEE       string `json:"ieee_address"`
	Nom        string `json:"friendly_name"`
	Type       string `json:"type"`
	ModeleBrut string `json:"model_id"`
	Fabricant  string `json:"manufacturer"`
	Definition *struct {
		Modele string `json:"model"`
		Marque string `json:"vendor"`
	} `json:"definition"`
}

// reponse à une demande faite à Zigbee2MQTT.
type reponse struct {
	donnees json.RawMessage
	err     error
}

// recevoirPont traite un message de Zigbee2MQTT lui-même ; faux si le sujet est
// celui d'un équipement.
func (a *Adaptateur) recevoirPont(sujet string, charge []byte) bool {
	switch {
	case sujet == sujetPont:
		a.majPont(lireDispo(charge))
	case sujet == sujetAppaires:
		var l []appaire
		if err := json.Unmarshal(charge, &l); err != nil {
			a.log.Warn("liste des équipements Zigbee2MQTT illisible", "erreur", err)
			return true
		}
		a.majAppaires(l)
	case strings.HasPrefix(sujet, sujetReponses):
		a.repondre(charge)
	default:
		return false
	}
	return true
}

func (a *Adaptateur) majPont(d modele.Disponibilite) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if d != a.pont {
		a.log.Info("Zigbee2MQTT", "disponibilite", d)
	}
	a.pont = d
	if d == modele.Injoignable {
		a.libererDemandes()
	}
}

func (a *Adaptateur) majAppaires(l []appaire) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.appaires = append([]appaire{}, l...)
	vus := map[string]time.Time{}
	for _, e := range l {
		if _, declare := a.parAdresse[e.Nom]; declare || e.Type == coordinateur {
			continue
		}
		vus[e.IEEE] = time.Now().UTC()
		if t, deja := a.vus[e.IEEE]; deja {
			vus[e.IEEE] = t
		}
	}
	a.vus = vus
}

// HorsInventaire renvoie les équipements appairés mais non déclarés. Renommé
// dans Zigbee2MQTT, un équipement déclaré y paraît sous son nouveau nom.
func (a *Adaptateur) HorsInventaire() []modele.Inconnu {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []modele.Inconnu
	for _, e := range a.appaires {
		vu, ok := a.vus[e.IEEE]
		if !ok {
			continue
		}
		i := modele.Inconnu{Protocole: Protocole, UniqueID: e.Nom, NomPasserelle: e.Nom, Modele: e.ModeleBrut, Fabricant: e.Fabricant, VuLe: vu}
		if e.Definition != nil {
			i.Modele, i.Fabricant = e.Definition.Modele, e.Definition.Marque
		}
		out = append(out, i)
	}
	return out
}

// enService : liaison ouverte et Zigbee2MQTT annoncé en ligne.
func (a *Adaptateur) enService() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case !a.connecte:
		return fmt.Errorf("%w : broker MQTT injoignable", ErrInjoignable)
	case a.pont != modele.Disponible:
		return errPontArrete
	}
	return nil
}

// Repond vérifie que Zigbee2MQTT est en service.
func (a *Adaptateur) Repond(context.Context) error { return a.enService() }

// Sante d'après les derniers messages. Un équipement déclaré mais non appairé
// est injoignable, comme chez deCONZ.
func (a *Adaptateur) Sante(context.Context) (map[string]modele.Sante, error) {
	if err := a.enService(); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	presents := map[string]bool{}
	for _, e := range a.appaires {
		if id, ok := a.parAdresse[e.Nom]; ok {
			presents[id] = true
		}
	}
	out := make(map[string]modele.Sante, len(a.equipement))
	for id := range a.equipement {
		s := modele.Sante{
			Joignable:        a.dispo[id] != modele.Injoignable && (a.appaires == nil || presents[id]),
			DerniereEmission: a.misAJour[id],
		}
		if p, ok := a.piles[id]; ok {
			s.Pile = &p
		}
		out[id] = s
	}
	return out, nil
}

// Broker : le broker MQTT, supervisé à part de Zigbee2MQTT.
type Broker struct{ a *Adaptateur }

// Broker de l'adaptateur.
func (a *Adaptateur) Broker() Broker { return Broker{a} }

// Repond vérifie que la liaison avec le broker est ouverte.
func (b Broker) Repond(context.Context) error {
	b.a.mu.Lock()
	defer b.a.mu.Unlock()
	if !b.a.connecte {
		return fmt.Errorf("%w : broker MQTT", ErrInjoignable)
	}
	return nil
}

// Sante : le broker n'a pas d'équipement à lui.
func (b Broker) Sante(context.Context) (map[string]modele.Sante, error) { return nil, nil }

// demander envoie une demande à Zigbee2MQTT et attend sa réponse. Un délai
// dépassé donne context.DeadlineExceeded.
func (a *Adaptateur) demander(ctx context.Context, nom string, charge map[string]any, delai time.Duration) (json.RawMessage, error) {
	if err := a.enService(); err != nil {
		return nil, err
	}
	transaction := uuid.NewString()
	demande := map[string]any{"transaction": transaction}
	for k, v := range charge {
		demande[k] = v
	}
	corps, err := json.Marshal(demande)
	if err != nil {
		return nil, err
	}
	recue := make(chan reponse, 1)
	a.mu.Lock()
	a.demandes[transaction] = recue
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.demandes, transaction)
		a.mu.Unlock()
	}()
	ctx, annuler := context.WithTimeout(ctx, delai)
	defer annuler()
	a.client.Publish(sujetDemandes+nom, 0, false, corps)
	select {
	case r := <-recue:
		return r.donnees, r.err
	case <-ctx.Done():
		return nil, fmt.Errorf("Zigbee2MQTT, %s sans réponse : %w", nom, ctx.Err())
	}
}

func (a *Adaptateur) repondre(charge []byte) {
	var r struct {
		Donnees     json.RawMessage `json:"data"`
		Statut      string          `json:"status"`
		Erreur      string          `json:"error"`
		Transaction string          `json:"transaction"`
	}
	if err := json.Unmarshal(charge, &r); err != nil {
		a.log.Warn("réponse de Zigbee2MQTT illisible", "erreur", err)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	recue, ok := a.demandes[r.Transaction]
	if !ok {
		return // demande d'un autre client, ou réponse trop tardive
	}
	delete(a.demandes, r.Transaction)
	if r.Statut != "ok" {
		recue <- reponse{err: fmt.Errorf("Zigbee2MQTT : %s", r.Erreur)}
		return
	}
	recue <- reponse{donnees: r.Donnees}
}

// libererDemandes : elles n'auront plus de réponse. Appelé sous a.mu.
func (a *Adaptateur) libererDemandes() {
	for t, recue := range a.demandes {
		recue <- reponse{err: errPontArrete}
		delete(a.demandes, t)
	}
}

// Maillage relève la carte du réseau Zigbee (Zigbee_map.lua).
func (a *Adaptateur) Maillage(ctx context.Context) (*modele.Maillage, error) {
	donnees, err := a.demander(ctx, demandeCarte, map[string]any{"type": "raw", "routes": false}, delaiCarte)
	if err != nil {
		return nil, err
	}
	type bout struct {
		IEEE string `json:"ieeeAddr"`
	}
	var r struct {
		Carte struct {
			Noeuds []struct {
				IEEE string `json:"ieeeAddr"`
				Nom  string `json:"friendlyName"`
				Type string `json:"type"`
			} `json:"nodes"`
			Liens []struct {
				Source bout `json:"source"`
				Cible  bout `json:"target"`
				Lqi    int  `json:"lqi"`
			} `json:"links"`
		} `json:"value"`
	}
	if err := json.Unmarshal(donnees, &r); err != nil {
		return nil, fmt.Errorf("carte de Zigbee2MQTT illisible : %w", err)
	}
	m := &modele.Maillage{ReleveLe: time.Now().UTC(), Noeuds: []modele.Noeud{}, Liens: []modele.Lien{}}
	vus := map[string]bool{}
	ajouter := func(n modele.Noeud) {
		if n.ID != "" && !vus[n.ID] {
			vus[n.ID] = true
			m.Noeuds = append(m.Noeuds, n)
		}
	}
	for _, n := range r.Carte.Noeuds {
		noeud := modele.Noeud{ID: n.IEEE, Genre: modele.NoeudInconnu}
		if id, ok := a.parAdresse[n.Nom]; ok {
			noeud.Genre, noeud.EquipementID = modele.NoeudEquipement, id
		} else if n.Type == coordinateur {
			noeud.Genre = modele.NoeudCoordinateur
		}
		ajouter(noeud)
	}
	for _, l := range r.Carte.Liens {
		if l.Source.IEEE == "" || l.Cible.IEEE == "" {
			continue
		}
		// Un voisin retiré du réseau peut encore paraître dans un lien.
		ajouter(modele.Noeud{ID: l.Source.IEEE, Genre: modele.NoeudInconnu})
		ajouter(modele.Noeud{ID: l.Cible.IEEE, Genre: modele.NoeudInconnu})
		m.Liens = append(m.Liens, modele.Lien{Source: l.Source.IEEE, Cible: l.Cible.IEEE, Lqi: l.Lqi})
	}
	sort.Slice(m.Noeuds, func(i, j int) bool { return m.Noeuds[i].ID < m.Noeuds[j].ID })
	return m, nil
}

// Archive demande à Zigbee2MQTT sa sauvegarde : base, réseau et configuration,
// en zip. Au démarrage du hub, elle attend un peu que la liaison s'ouvre.
func (a *Adaptateur) Archive(ctx context.Context) ([]byte, error) {
	if err := a.attendrePont(ctx); err != nil {
		return nil, err
	}
	donnees, err := a.demander(ctx, demandeArchive, nil, delaiArchive)
	if err != nil {
		return nil, err
	}
	var r struct {
		Zip []byte `json:"zip"` // base64
	}
	if err := json.Unmarshal(donnees, &r); err != nil {
		return nil, fmt.Errorf("archive de Zigbee2MQTT illisible : %w", err)
	}
	if _, err := zip.NewReader(bytes.NewReader(r.Zip), int64(len(r.Zip))); err != nil {
		return nil, fmt.Errorf("archive de Zigbee2MQTT illisible : %w", err)
	}
	return r.Zip, nil
}

func (a *Adaptateur) attendrePont(ctx context.Context) error {
	fin := time.NewTimer(a.delaiPont)
	defer fin.Stop()
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		err := a.enService()
		if err == nil {
			return nil
		}
		select {
		case <-t.C:
		case <-fin.C:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// appuis pris en charge : action Zigbee2MQTT -> vocabulaire des scénarios.
var appuis = map[string]string{"single": modele.AppuiSimple, "double": modele.AppuiDouble}

// SurAppui donne la fonction appelée à chaque appui simple ou double d'un
// bouton déclaré. Elle ne doit pas bloquer.
func (a *Adaptateur) SurAppui(f func(equipementID, appui string)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.appui = f
}

// signalerAppui transmet un appui reçu en direct ; un message retenu rejoue un
// appui passé et les autres appuis sont ignorés (E04 AD-5, AD-6).
func (a *Adaptateur) signalerAppui(id string, brut map[string]any, retenu bool) {
	action, _ := brut["action"].(string)
	appui, connu := appuis[action]
	if retenu || !connu || a.equipement[id].Type != modele.Bouton {
		return
	}
	a.mu.Lock()
	f := a.appui
	a.mu.Unlock()
	if f != nil {
		f(id, appui)
	}
}
