package tydom

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom/faux"
)

func (b *banc) thermostat(t *testing.T, temperature, consigne float64, regime string) {
	t.Helper()
	attendre(t, "thermostat", func() bool {
		e := b.Etat(chauffage).Etat
		return e[modele.Temperature] == temperature && e[modele.Consigne] == consigne && e[modele.Regime] == regime
	})
}

// Tydom_heat_getTemp.lua : la température et la consigne sont lues sur la box,
// puis suivies quand elles changent hors du hub (E02-REQ-21, 23, 24, 31).
func TestLectureTydomHeatGetTempLua(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.thermostat(t, 19.5, 21, "normal")
	if b.Etat(chauffage).Disponibilite != modele.Disponible {
		t.Fatalf("%+v", b.Etat(chauffage))
	}
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(18.4), Consigne: ptr(17.0), HvacMode: ptr("STOP")})
	b.thermostat(t, 18.4, 17, "arret")
	b.box.ReglerThermostat(faux.ReglagesThermostat{HvacMode: ptr("ANTI_FROST")})
	b.thermostat(t, 18.4, 17, "hors_gel")
}

// AD-13, AD-15 : valeurs périmées, hors bornes ou inconnues ignorées.
func TestThermostatValeursNonSures(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.thermostat(t, 19.5, 21, "normal")
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(-99.9), Consigne: ptr(9.0), HvacMode: ptr("AUTO")})
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(12.0), Consigne: ptr(12.0), Validite: ptr("expired")})
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(20.0), Consigne: ptr(31.0), HvacMode: ptr("NORMAL"), Validite: ptr("upToDate")})
	b.thermostat(t, 20, 21, "normal") // repère : tout ce qui précède est lu
	if !strings.Contains(b.logs.String(), "hvacMode=AUTO") {
		t.Error("ligne de log attendue pour un régime inconnu")
	}
}

func (b *banc) consignesEnvoyees() (out []string) {
	for _, a := range b.box.Journal() {
		if a.Methode == "PUT" {
			out = append(out, a.Corps)
		}
	}
	return out
}

func (b *banc) confirmee(t *testing.T, consigne float64) {
	t.Helper()
	attendre(t, "consigne confirmée", func() bool {
		i := b.Etat(chauffage)
		return i.Demande == nil && i.Etat[modele.Consigne] == consigne
	})
}

// Tydom_heat_setPoint.lua : la consigne va à la box, puis le thermostat la
// confirme (E02-REQ-22, 25, 28).
func TestConsigneTydomHeatSetPointLua(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.thermostat(t, 19.5, 21, "normal")
	b.commander(t, chauffage, modele.Consigne, 21.0) // déjà en place
	if e := b.consignesEnvoyees(); e != nil {
		t.Fatalf("rien à envoyer : %v", e)
	}
	b.commander(t, chauffage, modele.Consigne, 19.5)
	if d := b.Etat(chauffage).Demande; d == nil || d.Valeur != 19.5 || b.Etat(chauffage).Etat[modele.Consigne] != 21.0 {
		t.Fatalf("demande de 19,5 attendue : %+v", b.Etat(chauffage))
	}
	b.confirmee(t, 19.5)
	b.commander(t, chauffage, modele.Consigne, 10.0) // hors gel
	b.confirmee(t, 10)
	attendu := `[[{"name":"setpoint","value":19.5}] [{"name":"setpoint","value":10}]]`
	if e := fmt.Sprint(b.consignesEnvoyees()); e != attendu {
		t.Fatalf("envoyé : %s", e)
	}
}

// AD-14 : sans confirmation, la box est relancée, puis la demande
// s'efface.
func TestConsigneNonConfirmee(t *testing.T) {
	b := monter(t, func(o *Options, _ *Acces) {
		o.durees.relances, o.durees.demande = []time.Duration{100 * time.Millisecond}, 400*time.Millisecond
	}).pret(t)
	b.thermostat(t, 19.5, 21, "normal")
	relances := func() (n int) {
		for _, a := range b.box.Journal() {
			if a.Chemin == "/refresh/all" {
				n++
			}
		}
		return n
	}
	attendre(t, "première relecture", func() bool { return relances() == 1 })
	b.box.ReglerThermostat(faux.ReglagesThermostat{Sourd: ptr(true)})
	b.commander(t, chauffage, modele.Consigne, 18.0)
	attendre(t, "demande abandonnée", func() bool { return b.Etat(chauffage).Demande == nil })
	if b.Etat(chauffage).Etat[modele.Consigne] != 21.0 || relances() != 2 {
		t.Fatalf("relances : %d, %+v", relances(), b.Etat(chauffage))
	}
	if !strings.Contains(b.logs.String(), "non confirmée") {
		t.Error("ligne de log attendue")
	}
}

// AD-14 : la box est relancée de plus en plus rarement, puis plus du tout ; une
// nouvelle demande reprend au début.
func TestRelancesDeLaDemande(t *testing.T) {
	a := &Adaptateur{d: dureesDefaut, log: slog.New(slog.DiscardHandler)}
	debut := time.Now()
	th := &thermostat{demande: &modele.Demande{Valeur: 19.5, Depuis: debut}}
	var dues []int
	for s := range 300 {
		if a.echoirDemande(th, debut.Add(time.Duration(s)*time.Second)) {
			dues = append(dues, s)
		}
	}
	if !slices.Equal(dues, []int{3, 10, 20, 40, 90}) {
		t.Fatalf("relances à %v s", dues)
	}
	// Entretien en retard : une seule relance pour les échéances passées.
	th.relances = 0
	if !a.echoirDemande(th, debut.Add(25*time.Second)) || a.echoirDemande(th, debut.Add(26*time.Second)) {
		t.Fatal("une seule relance attendue")
	}
}

// AD-5, AD-14 : refus, silence et coupure ne laissent aucune demande.
func TestConsigneEnEchec(t *testing.T) {
	b := monter(t, nil).pret(t)
	b.thermostat(t, 19.5, 21, "normal")
	envoyer := func() error {
		_, err := b.Commander(context.Background(), chauffage, modele.Consigne, 18.0)
		return err
	}
	b.box.Regler(faux.Reglages{RefuserCommandes: ptr(true)})
	if err := envoyer(); !errors.Is(err, modele.ErrInjoignable) {
		t.Fatalf("refus : %v", err)
	}
	b.box.Regler(faux.Reglages{RefuserCommandes: ptr(false), TaireCommandes: ptr(true)})
	if err := envoyer(); !errors.Is(err, modele.ErrSansAccuse) {
		t.Fatalf("silence : %v", err)
	}
	premiere := make(chan error, 1)
	go func() { premiere <- envoyer() }()
	attendre(t, "première consigne partie", func() bool { return len(b.consignesEnvoyees()) == 3 })
	b.box.Regler(faux.Reglages{TaireCommandes: ptr(false)})
	b.commander(t, chauffage, modele.Consigne, 17.0)
	if err := <-premiere; !errors.Is(err, modele.ErrRemplacee) {
		t.Fatalf("remplacée : %v", err)
	}
	b.confirmee(t, 17)
	b.box.Regler(faux.Reglages{RefuserConnexions: ptr(true), Couper: true})
	attendre(t, "thermostat injoignable", func() bool { return b.Etat(chauffage).Disponibilite == modele.Injoignable })
	if err := envoyer(); !errors.Is(err, modele.ErrInjoignable) || b.Etat(chauffage).Demande != nil {
		t.Fatalf("coupure : %v", err)
	}
}

// AD-16 : en erreur, le thermostat est injoignable ; sa date d'émission est
// celle de la dernière température à jour.
func TestThermostatSante(t *testing.T) {
	b := monter(t, nil).pret(t)
	avant := time.Now()
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(20.0)})
	b.thermostat(t, 20, 21, "normal")
	s, _ := b.Sante(context.Background())
	if !s[chauffage].Joignable || s[chauffage].DerniereEmission.Before(avant) {
		t.Fatalf("%+v", s[chauffage])
	}
	b.box.ReglerThermostat(faux.ReglagesThermostat{Erreur: ptr(1)})
	attendre(t, "thermostat injoignable", func() bool { return b.Etat(chauffage).Disponibilite == modele.Injoignable })
}

// INV-1, AD-27 : le dernier état survit au redémarrage ; le silence se compte
// depuis la dernière mesure conservée.
func TestThermostatReprise(t *testing.T) {
	mesure := time.Now().Add(-48 * time.Hour)
	th := nouveauThermostat(declares[2], map[string]modele.Instantane{chauffage: {
		Etat: modele.Etat{modele.Temperature: 18.0, modele.Consigne: 17.0, modele.Regime: "normal"}, MisAJour: mesure,
	}}, time.Now())
	if e := th.etat(); e[modele.Temperature] != 18.0 || e[modele.Consigne] != 17.0 || e[modele.Regime] != "normal" || !th.mesureLe.Equal(mesure) {
		t.Fatalf("%+v", th)
	}
}
