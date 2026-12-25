package tydom

// Thermostat déclaré (E02 AD-13 à AD-16) : consigne commandée, température et
// régime lus, supervisé. Reprend Tydom_heat_setPoint.lua et
// Tydom_heat_getTemp.lua.

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type thermostat struct {
	equipement  modele.Equipement
	consigne    *float64
	temperature *float64
	regime      string
	hvacInconnu string    // dernier « hvacMode » non reconnu, journalisé une fois
	misAJour    time.Time // dernière valeur reçue
	mesureLe    time.Time // dernière température à jour, ou démarrage
	joignable   bool

	envoi    sync.Mutex // garde l'ordre des commandes jusqu'à la box
	demande  *modele.Demande
	relances int        // « refresh/all » dus pour la demande et déjà demandés
	attente  *attenteTh // commande qui attend la réponse de la box
	derniere *attenteTh // dernière commande envoyée, même sans réponse
}

type attenteTh struct {
	annule    chan error
	cible     float64
	confirmee bool // la box a publié la cible avant sa réponse
}

// nouveauThermostat reprend le dernier état conservé (AD-27). Sans température
// conservée, le silence se compte à partir du démarrage.
func nouveauThermostat(e modele.Equipement, initial map[string]modele.Instantane, maintenant time.Time) *thermostat {
	t := &thermostat{equipement: e, mesureLe: maintenant}
	i, ok := initial[e.ID]
	if !ok {
		return t
	}
	t.misAJour = i.MisAJour
	if f, ok := i.Etat[modele.Consigne].(float64); ok {
		t.consigne = &f
	}
	if f, ok := i.Etat[modele.Temperature].(float64); ok {
		t.temperature = &f
		if !i.MisAJour.IsZero() {
			t.mesureLe = i.MisAJour
		}
	}
	if r, ok := i.Etat[modele.Regime].(string); ok {
		t.regime = r
	}
	return t
}

func (t *thermostat) etat() modele.Etat {
	etat := modele.Etat{}
	if t.consigne != nil {
		etat[modele.Consigne] = *t.consigne
	}
	if t.temperature != nil {
		etat[modele.Temperature] = *t.temperature
	}
	if t.regime != "" {
		etat[modele.Regime] = t.regime
	}
	return etat
}

// recevoirThermostat applique ce que la box dit ; une valeur absente garde la
// dernière connue. Appelé sous a.mu.
func (a *Adaptateur) recevoirThermostat(t *thermostat, e etatEndpoint, maintenant time.Time) {
	t.joignable = !e.erreur
	if e.erreur {
		return
	}
	if e.consigne != nil {
		t.consigne, t.misAJour = e.consigne, maintenant.UTC()
		if at := t.derniere; at != nil && *e.consigne == at.cible {
			at.confirmee = true
			if t.demande != nil && t.demande.Valeur == at.cible {
				t.demande = nil
			}
		}
	}
	if e.temperature != nil {
		t.temperature, t.misAJour, t.mesureLe = e.temperature, maintenant.UTC(), maintenant
	}
	if e.regime != "" {
		t.regime, t.misAJour = e.regime, maintenant.UTC()
	}
	if e.hvacInconnu != "" && e.hvacInconnu != t.hvacInconnu {
		a.log.Warn(t.equipement.Nom+" : régime du thermostat non reconnu", "hvacMode", e.hvacInconnu)
	}
	t.hvacInconnu = e.hvacInconnu
}

// abandonner efface la demande et libère la commande en attente. Sous a.mu.
func (t *thermostat) abandonner(cause error) {
	t.demande = nil
	if t.attente != nil {
		t.attente.annule <- cause
		t.attente = nil
	}
}

// echoirDemande applique les délais d'une demande non confirmée ; vrai quand la
// box est à relancer (AD-14). Sous a.mu.
func (a *Adaptateur) echoirDemande(t *thermostat, maintenant time.Time) bool {
	d := t.demande
	if d == nil {
		return false
	}
	switch age := maintenant.Sub(d.Depuis); {
	case age >= a.d.demande:
		t.demande = nil
		a.log.Warn(t.equipement.Nom+" : consigne non confirmée par le thermostat", "consigne", d.Valeur)
	default:
		// Plusieurs relances dues d'un coup n'en font qu'une.
		dues := t.relances
		for dues < len(a.d.relances) && age >= a.d.relances[dues] {
			dues++
		}
		relancer := dues > t.relances
		t.relances = dues
		return relancer
	}
	return false
}

// relancer demande à la box de réinterroger ses équipements ; la
// réponse arrive par la boucle de lecture.
func (a *Adaptateur) relancer(ctx context.Context, l *liaison) {
	ctx, annuler := context.WithTimeout(ctx, a.d.accuse)
	defer annuler()
	if err := l.envoyer(ctx, http.MethodPost, cheminRafraichir, "", func(int, []byte) {
		// Rien à faire : les nouvelles valeurs arrivent par la boucle de lecture.
	}); err != nil {
		a.log.Warn("relance de la box Tydom impossible", "erreur", err)
	}
}

// commanderThermostat envoie la consigne et rend la main dès que la box
// l'accepte (AD-14) : la confirmation se lit ensuite dans Etat.
func (a *Adaptateur) commanderThermostat(ctx context.Context, t *thermostat, c modele.Capacite, valeur any) (modele.Etat, error) {
	cible, ok := valeur.(float64)
	if !ok || c != modele.Consigne {
		return nil, fmt.Errorf("commande %s = %v non prévue pour un thermostat", c, valeur)
	}
	ctx, annuler := context.WithTimeoutCause(ctx, a.d.accuse, modele.ErrSansAccuse)
	defer annuler()

	t.envoi.Lock() // jusqu'à l'écriture vers la box, pas jusqu'à sa réponse
	a.mu.Lock()
	if a.dispo(t.joignable) != modele.Disponible {
		a.mu.Unlock()
		t.envoi.Unlock()
		return nil, modele.ErrInjoignable
	}
	if t.attente != nil { // remplacée avant la réponse de la box
		t.attente.annule <- modele.ErrRemplacee
		t.attente = nil
	} else if t.demande == nil && t.consigne != nil && *t.consigne == cible {
		etat := t.etat() // déjà en place : rien n'est envoyé
		a.mu.Unlock()
		t.envoi.Unlock()
		return etat, nil
	}
	at := &attenteTh{annule: make(chan error, 1), cible: cible}
	t.attente, t.derniere = at, at
	l := a.liaison
	a.mu.Unlock()

	reponse := make(chan error, 1)
	err := l.commander(ctx, t.equipement.Adresse, "setpoint", cible, func(statut int) { reponse <- a.accepterConsigne(t, at, statut) })
	t.envoi.Unlock()
	defer func() {
		a.mu.Lock()
		if t.attente == at {
			t.attente = nil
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
		return a.Etat(t.equipement.ID).Etat, nil
	case err := <-at.annule:
		return nil, err
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
}

// accepterConsigne traite la réponse de la box dans la boucle de lecture. Une
// réponse tardive vaut encore demande, sauf si une autre commande a suivi.
func (a *Adaptateur) accepterConsigne(t *thermostat, at *attenteTh, statut int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if statut < 200 || statut > 299 {
		a.log.Warn(t.equipement.Nom+" : commande refusée par la box Tydom", "statut", statut)
		return fmt.Errorf("%w : la box répond %d", modele.ErrInjoignable, statut)
	}
	if t.derniere == at {
		t.demande, t.relances = nil, 0
		if !at.confirmee {
			t.demande = &modele.Demande{Capacite: modele.Consigne, Valeur: at.cible, Depuis: time.Now().UTC()}
		}
	}
	return nil
}
