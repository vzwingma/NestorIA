package tydom

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"sort"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// session : une connexion, de l'ouverture à la coupure (AD-8). Les volets ne
// deviennent disponibles qu'après la relecture des états.
func (a *Adaptateur) session(ctx context.Context, acces Acces) (connecte bool, err error) {
	cctx, annuler := context.WithTimeout(ctx, a.d.connexion)
	l, err := connecter(cctx, a.o.Relais, a.o.Hote, acces)
	annuler()
	if err != nil {
		return false, err
	}
	defer l.conn.CloseNow()
	sctx, fin := context.WithCancel(ctx)
	defer fin()
	suivi := make(chan error, 1)
	go func() {
		suivi <- a.suivre(sctx, l)
		_ = l.conn.CloseNow() // rend la main à la lecture
	}()
	errLecture := l.lire(sctx, func(corps []byte) { a.appliquerEtats(corps, false) })
	fin()
	if errSuivi := <-suivi; errSuivi != nil && !errors.Is(errSuivi, context.Canceled) {
		errLecture = errSuivi
	}
	a.mu.Lock()
	connecte = a.liaison == l
	a.mu.Unlock()
	return connecte, errLecture
}

// suivre lit les noms et les états, puis surveille la connexion.
func (a *Adaptateur) suivre(ctx context.Context, l *liaison) error {
	// Sans les noms, l'inventaire reste utilisable : ce n'est pas une panne.
	if corps, err := l.demander(ctx, a.d.connexion, http.MethodGet, cheminNoms); err == nil {
		if noms, err := lireNoms(corps); err == nil {
			a.mu.Lock()
			a.noms = noms
			a.mu.Unlock()
		}
	}
	if err := a.relire(ctx, l); err != nil {
		return err
	}
	a.mu.Lock()
	a.liaison, a.essaye, a.echec = l, true, nil
	a.mu.Unlock()
	a.log.Info("connecté à la box Tydom : " + modele.Compter(len(a.volets), "volet") + ", " + modele.Compter(len(a.thermostats), "thermostat"))
	if err := a.rafraichir(ctx, l); err != nil {
		return err
	}
	ping, relecture := time.NewTicker(a.d.ping), time.NewTicker(a.d.rafraichir)
	defer ping.Stop()
	defer relecture.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ping.C:
			_, err = l.demander(ctx, a.d.pingMax, http.MethodGet, cheminPing)
		case <-relecture.C:
			if err = a.relire(ctx, l); err == nil {
				err = a.rafraichir(ctx, l)
			}
		}
		if err != nil {
			return err
		}
	}
}

func (a *Adaptateur) relire(ctx context.Context, l *liaison) error {
	corps, err := l.demander(ctx, a.d.connexion, http.MethodGet, cheminEtats)
	if err != nil {
		return err
	}
	return a.appliquerEtats(corps, true)
}

// rafraichir demande à la box de réinterroger les moteurs, comme
// Tydom_refresh_values.lua ; les positions arrivent ensuite d'elles-mêmes.
func (a *Adaptateur) rafraichir(ctx context.Context, l *liaison) error {
	_, err := l.demander(ctx, a.d.connexion, http.MethodPost, cheminRafraichir)
	return err
}

// appliquerEtats met à jour les équipements déclarés et l'inventaire. Une
// lecture complète rend injoignable celui que la box ne présente plus (AD-8).
func (a *Adaptateur) appliquerEtats(corps []byte, complete bool) error {
	etats, err := lireEtats(corps)
	if err != nil {
		return errors.New("états de la box illisibles")
	}
	maintenant := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	vus := map[string]bool{}
	for _, e := range etats {
		vus[e.adresse] = true
		if t, ok := a.thAdresses[e.adresse]; ok {
			a.recevoirThermostat(t, e, maintenant)
			continue
		}
		v, declare := a.adresses[e.adresse]
		if !declare {
			if !complete { // l'inventaire ne suit que les lectures demandées par le hub
				continue
			}
			a.noterInconnu(e.adresse, maintenant)
			continue
		}
		v.joignable = !e.erreur
		if e.position != nil && !e.erreur {
			v.recevoir(*e.position, maintenant)
		}
	}
	if !complete {
		return nil
	}
	for adresse, v := range a.adresses {
		v.joignable = v.joignable && vus[adresse]
	}
	for adresse, t := range a.thAdresses {
		t.joignable = t.joignable && vus[adresse]
	}
	for adresse := range a.inconnus {
		if !vus[adresse] {
			delete(a.inconnus, adresse)
		}
	}
	return nil
}

func (a *Adaptateur) noterInconnu(adresse string, maintenant time.Time) {
	i, connu := a.inconnus[adresse]
	if !connu {
		i = modele.Inconnu{Protocole: Protocole, UniqueID: adresse, VuLe: maintenant.UTC()}
	}
	n := a.noms[adresse]
	i.NomPasserelle, i.Modele = n.Nom, n.Usage
	a.inconnus[adresse] = i
}

// Repond : la box est connectée et ses états sont relus ; sinon la cause,
// modele.ErrNonAutorisee si l'accès manque ou est refusé (AD-10).
func (a *Adaptateur) Repond(context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.liaison != nil {
		return nil
	}
	return a.echec
}

// Sante des équipements ; la box ne donne pas de pile. La date d'émission d'un
// thermostat est celle de sa dernière température à jour (AD-16).
func (a *Adaptateur) Sante(context.Context) (map[string]modele.Sante, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]modele.Sante, len(a.volets))
	for id, v := range a.volets {
		out[id] = modele.Sante{Joignable: v.joignable}
	}
	for id, t := range a.thermostats {
		out[id] = modele.Sante{Joignable: t.joignable, DerniereEmission: t.mesureLe}
	}
	return out, nil
}

// Endpoint vu sur la box, pour « tydom autoriser ».
type Endpoint struct{ Adresse, Nom, Usage string }

// Verifier se connecte avec l'accès donné et liste les équipements de la box,
// sans rien commander.
func Verifier(ctx context.Context, relais string, hote netip.AddrPort, acces Acces) (_ []Endpoint, err error) {
	defer func() { err = acces.masquer(err) }()
	l, err := connecter(ctx, relais, hote, acces)
	if err != nil {
		return nil, err
	}
	defer l.conn.CloseNow()
	lctx, fin := context.WithCancel(ctx)
	defer fin()
	ignorer := func([]byte) {
		// Vérification seule : les messages poussés par la box ne servent pas.
	}
	go func() { _ = l.lire(lctx, ignorer) }()
	corps, err := l.demander(ctx, dureesDefaut.connexion, http.MethodGet, cheminNoms)
	if err != nil {
		return nil, err
	}
	noms, err := lireNoms(corps)
	if err != nil {
		return nil, errors.New("inventaire de la box illisible")
	}
	out := make([]Endpoint, 0, len(noms))
	for adresse, n := range noms {
		out = append(out, Endpoint{adresse, n.Nom, n.Usage})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nom+out[i].Adresse < out[j].Nom+out[j].Adresse })
	return out, nil
}
