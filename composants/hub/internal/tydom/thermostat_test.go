package tydom

import (
	"context"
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
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(-99.9), Consigne: ptr(4.0), HvacMode: ptr("AUTO")})
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(12.0), Consigne: ptr(12.0), Validite: ptr("expired")})
	b.box.ReglerThermostat(faux.ReglagesThermostat{Temperature: ptr(20.0), Consigne: ptr(31.0), HvacMode: ptr("NORMAL"), Validite: ptr("upToDate")})
	b.thermostat(t, 20, 21, "normal") // repère : tout ce qui précède est lu
	if !strings.Contains(b.logs.String(), "hvacMode=AUTO") {
		t.Error("ligne de log attendue pour un régime inconnu")
	}
}

// AD-12 : le lot 1 ne commande rien au thermostat.
func TestThermostatSansCommande(t *testing.T) {
	b := monter(t, nil).pret(t)
	if _, err := b.Commander(context.Background(), chauffage, modele.Consigne, 19.0); err == nil {
		t.Fatal("commande acceptée")
	}
	for _, a := range b.box.Journal() {
		if a.Methode == "PUT" {
			t.Fatalf("écriture vers la box : %+v", a)
		}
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

// AD-12 : la description lit les champs sans rien commander.
func TestDecrire(t *testing.T) {
	box, hote, arreter := servirBox(time.Millisecond)
	defer arreter()
	acces := Acces{Identifiant: faux.Identifiant, MotDePasse: faux.MotDePasse, Empreinte: box.Empreinte()}
	champs, err := Decrire(context.Background(), relais, hote, acces, faux.AdresseThermostat)
	if err != nil {
		t.Fatal(err)
	}
	lus := map[string]Champ{}
	for _, c := range champs {
		lus[c.Nom] = c
	}
	s := lus["setpoint"]
	if s.Valeur != "21" || s.Validite != "upToDate" || strings.Join(s.Attributs, " ") != "max=30 min=5 permission=rw step=0.5 type=numeric unit=degC validity=DATA_POLLING" {
		t.Fatalf("%+v", s)
	}
	if !strings.Contains(strings.Join(lus["hvacMode"].Attributs, " "), "ANTI_FROST") {
		t.Fatalf("%+v", lus["hvacMode"])
	}
	var appels []string
	for _, a := range box.Journal() {
		appels = append(appels, a.Methode+" "+a.Chemin+a.Corps)
	}
	if strings.Join(appels, ", ") != "GET /devices/meta, GET /devices/data" {
		t.Fatalf("appels : %v", appels)
	}
	for _, adresse := range []string{"9/9", "abc"} {
		if _, err := Decrire(context.Background(), relais, hote, acces, adresse); err == nil {
			t.Errorf("%s accepté", adresse)
		}
	}
}
