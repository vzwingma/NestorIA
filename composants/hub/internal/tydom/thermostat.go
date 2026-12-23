package tydom

// Thermostat déclaré (E02 AD-13, AD-15, AD-16) : lu et supervisé, jamais
// commandé au lot 1 (AD-12). Reprend la lecture de Tydom_heat_getTemp.lua.

import (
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
	}
	if e.temperature != nil {
		t.temperature, t.misAJour, t.mesureLe = e.temperature, maintenant.UTC(), maintenant
	}
	if e.regime != "" {
		t.regime, t.misAJour = e.regime, maintenant.UTC()
	}
	if e.hvacInconnu != "" && e.hvacInconnu != t.hvacInconnu {
		a.log.Warn("régime du thermostat non reconnu", "equipement", t.equipement.ID, "hvacMode", e.hvacInconnu)
	}
	t.hvacInconnu = e.hvacInconnu
}
