package supervision

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type faussePasserelle struct {
	muette   bool
	sante    map[string]modele.Sante
	maillage *modele.Maillage
	erreur   error // du maillage
}

func (f *faussePasserelle) Repond(context.Context) error {
	if f.muette {
		return errors.New("muette")
	}
	return nil
}
func (f *faussePasserelle) Sante(context.Context) (map[string]modele.Sante, error) {
	return f.sante, f.Repond(context.Background())
}
func (f *faussePasserelle) Maillage(context.Context) (*modele.Maillage, error) {
	return f.maillage, f.erreur
}

type pilote map[string]modele.Disponibilite

func (p pilote) Etat(id string) modele.Instantane {
	return modele.Instantane{Disponibilite: p[id]}
}

var (
	climat    = modele.Equipement{ID: "climat", Nom: "Climat", PieceID: "salon", Type: modele.CapteurClimat, Protocole: "deconz"}
	porte     = modele.Equipement{ID: "porte", Nom: "Porte", PieceID: "salon", Type: modele.CapteurOuverture, Protocole: "deconz"}
	lampe     = modele.Equipement{ID: "lampe", Nom: "Lampe", PieceID: "salon", Type: modele.Lumiere, Protocole: "deconz"}
	plafonnie = modele.Equipement{ID: "plafonnier", Nom: "Plafonnier", PieceID: "salon", Type: modele.Lumiere, Protocole: "deconz", Murale: true}
	seuils    = modele.SeuilsZigbee{PileFaiblePct: 20, LienFaibleLqi: 100, SilenceClimat: 24 * time.Hour,
		SilenceOuverture: 168 * time.Hour, LumiereHorsReseauDelais: 24 * time.Hour}
	depart = time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
)

type banc struct {
	s *Superviseur
	p *faussePasserelle
	a *alertes.Registre
}

func nouveauBanc(t *testing.T, conservees ...alertes.Alerte) banc {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := &faussePasserelle{sante: map[string]modele.Sante{}}
	for _, id := range []string{"climat", "porte", "lampe", "plafonnier"} {
		p.sante[id] = modele.Sante{Joignable: true, DerniereEmission: depart}
	}
	a := alertes.Nouveau(conservees)
	s := Nouveau(Options{
		Pieces: []modele.Piece{{ID: "salon"}, {ID: "vide"}}, Equipements: []modele.Equipement{climat, porte, lampe, plafonnie},
		Seuils: seuils, Passerelles: map[string]Passerelle{"deconz": p},
		Pilote:  pilote{"climat": modele.Disponible, "plafonnier": modele.Injoignable},
		Alertes: a, Depot: etats.Ouvrir("", log), Log: log,
	})
	return banc{s, p, a}
}

func (b banc) ouvertes() []string {
	out := []string{}
	for _, a := range b.a.Toutes() {
		if a.Etat == alertes.Ouverte {
			out = append(out, a.Cible.ID+":"+a.Type)
		}
	}
	slices.Sort(out)
	return out
}

func (b banc) controler(t *testing.T, apres time.Duration, attendu ...string) {
	t.Helper()
	b.s.Controler(context.Background(), depart.Add(apres))
	if got := b.ouvertes(); !slices.Equal(got, attendu) {
		t.Fatalf("après %v : %v, attendu %v", apres, got, attendu)
	}
}

func (b banc) regler(id string, f func(*modele.Sante)) {
	s := b.p.sante[id]
	f(&s)
	b.p.sante[id] = s
}

// E01-REQ-26, parité Zigbee_health.lua : deux contrôles avant d'alerter.
func TestCapteurInjoignableZigbeeHealthLua(t *testing.T) {
	b := nouveauBanc(t)
	b.controler(t, 0)
	b.regler("climat", func(s *modele.Sante) { s.Joignable = false })
	b.controler(t, 10*time.Minute)
	b.controler(t, 20*time.Minute, "climat:equipement_injoignable")
	b.regler("climat", func(s *modele.Sante) { s.Joignable = true })
	b.controler(t, 30*time.Minute)
}

// E01-REQ-25 : 24 h pour le climat, 7 jours pour l'ouverture ; une lumière
// n'est jamais muette.
func TestCapteurMuet(t *testing.T) {
	b := nouveauBanc(t)
	b.controler(t, 0)
	b.controler(t, 25*time.Hour, "climat:equipement_muet")
	b.controler(t, 169*time.Hour, "climat:equipement_muet", "porte:equipement_muet")
	b.regler("climat", func(s *modele.Sante) { s.DerniereEmission = depart.Add(170 * time.Hour) })
	b.controler(t, 170*time.Hour, "porte:equipement_muet")
	// Injoignable prend le relais de muet (AD-33).
	b.regler("porte", func(s *modele.Sante) { s.Joignable = false })
	b.controler(t, 171*time.Hour, "porte:equipement_muet")
	b.controler(t, 172*time.Hour, "porte:equipement_injoignable")
}

// E01-REQ-26, 43 : une lumière après 24 h, jamais une lumière murale.
func TestLumiereHorsReseau(t *testing.T) {
	b := nouveauBanc(t)
	for _, id := range []string{"lampe", "plafonnier"} {
		b.regler(id, func(s *modele.Sante) { s.Joignable = false })
	}
	b.regler("climat", func(s *modele.Sante) { s.DerniereEmission = time.Time{} }) // jamais vu : pas muet
	b.controler(t, time.Hour)
	b.controler(t, 25*time.Hour, "lampe:equipement_injoignable")
	b.regler("lampe", func(s *modele.Sante) { s.Joignable = true })
	b.controler(t, 26*time.Hour)

	// Sans date d'émission, le délai court depuis le premier constat.
	b.regler("lampe", func(s *modele.Sante) { *s = modele.Sante{} })
	b.controler(t, 27*time.Hour)
	b.controler(t, 52*time.Hour, "lampe:equipement_injoignable")
}

// E01-REQ-27 : sous 20 %, résolue à 25 %.
func TestPileFaible(t *testing.T) {
	b := nouveauBanc(t)
	pile := func(p int) { b.regler("porte", func(s *modele.Sante) { s.Pile = &p }) }
	pile(20)
	b.controler(t, 0)
	pile(19)
	b.controler(t, 10*time.Minute, "porte:pile_faible")
	pile(24)
	b.controler(t, 20*time.Minute, "porte:pile_faible")
	pile(25)
	b.controler(t, 30*time.Minute)
}

// E01-REQ-37, AD-33 : passerelle_muette seule après 5 min, alertes gelées.
func TestPasserelleMuette(t *testing.T) {
	b := nouveauBanc(t)
	b.regler("porte", func(s *modele.Sante) { p := 5; s.Pile = &p })
	b.controler(t, 0, "porte:pile_faible")
	b.p.muette = true
	b.regler("porte", func(s *modele.Sante) { p := 90; s.Pile = &p })
	b.controler(t, time.Minute, "porte:pile_faible")
	b.controler(t, 6*time.Minute, "deconz:passerelle_muette", "porte:pile_faible")
	if m := b.s.Mesures(); m[0].Etat != "injoignable" {
		t.Fatalf("%+v", m)
	}
	if err := b.s.Demander(); !errors.Is(err, ErrInjoignable) {
		t.Fatalf("%v", err)
	}
	// Au retour, l'état est relu tout de suite.
	b.p.muette = false
	b.controler(t, 7*time.Minute)
	if m := b.s.Mesures(); m[0].Etat != "normale" {
		t.Fatalf("%+v", m)
	}
}

func maillage(lqi int) *modele.Maillage {
	return &modele.Maillage{
		Noeuds: []modele.Noeud{{ID: "c", Genre: modele.NoeudCoordinateur}, {ID: "p", Genre: modele.NoeudEquipement, EquipementID: "porte"}},
		Liens:  []modele.Lien{{Source: "p", Cible: "c", Lqi: lqi}, {Source: "c", Cible: "p", Lqi: 40}},
	}
}

// E01-REQ-28, 40, 42, AD-34.
func TestMaillageEtLienFaible(t *testing.T) {
	b := nouveauBanc(t)
	b.p.maillage = maillage(99)
	b.controler(t, 0, "porte:lien_faible")
	c := b.s.Carte()
	if len(c.Pieces) != 1 || c.Maillage == nil || c.ReleveLe == nil {
		t.Fatalf("%+v", c)
	}
	if p := c.Pieces[0].Equipements[1]; *p.MeilleurLien != 99 || !slices.Equal(p.Anomalies, []string{"lien_faible"}) {
		t.Fatalf("%+v", p)
	}
	if !c.Pieces[0].Equipements[3].CoupeAuMur {
		t.Fatal("plafonnier non signalé coupé au mur")
	}
	// Meilleur lien des deux sens ; prochain relevé à 3 h UTC.
	b.p.maillage = maillage(100)
	b.controler(t, time.Hour, "porte:lien_faible")
	b.controler(t, 18*time.Hour)
	// Liste vide : le précédent est gardé ; 404 : plus de maillage.
	b.p.maillage = &modele.Maillage{}
	b.controler(t, 42*time.Hour, "climat:equipement_muet")
	if b.s.Carte().Maillage == nil {
		t.Fatal("maillage perdu sur une liste vide")
	}
	b.p.maillage = nil
	b.s.releverMaillages(context.Background(), depart.Add(43*time.Hour))
	if b.s.Carte().Maillage != nil {
		t.Fatal("maillage gardé sans topologie")
	}
}

func TestDemandeDeReleve(t *testing.T) {
	b := nouveauBanc(t)
	if err := b.s.Demander(); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Demander(); !errors.Is(err, ErrReleveEnCours) {
		t.Fatalf("%v", err)
	}
}

// E01-REQ-50 et AD-33 : comptage, et alertes d'un équipement retiré résolues.
func TestStatutEtEquipementRetire(t *testing.T) {
	b := nouveauBanc(t, alertes.Alerte{ID: "1", Type: alertes.PileFaible, Etat: alertes.Ouverte,
		Cible: &alertes.Cible{Genre: alertes.GenreEquipement, ID: "retire"}})
	if o := b.ouvertes(); len(o) != 0 {
		t.Fatalf("%v", o)
	}
	s := b.s.Statuts()[0]
	if s.Valeur != "1" || *s.Equipements != (modele.ComptageEquipements{Declares: 4, Connectes: 1, CoupesAuMur: 1}) {
		t.Fatalf("%+v %+v", s, s.Equipements)
	}
}

// AD-43 : le bouton suit les règles d'un capteur, muet après 7 jours.
func TestBouton(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := &faussePasserelle{sante: map[string]modele.Sante{"bouton": {Joignable: true, DerniereEmission: depart}}}
	a := alertes.Nouveau(nil)
	bouton := modele.Equipement{ID: "bouton", Nom: "Bouton", PieceID: "salon", Type: modele.Bouton, Protocole: "deconz"}
	b := banc{Nouveau(Options{
		Pieces: []modele.Piece{{ID: "salon"}}, Equipements: []modele.Equipement{bouton}, Seuils: seuils,
		Passerelles: map[string]Passerelle{"deconz": p}, Pilote: pilote{}, Alertes: a, Depot: etats.Ouvrir("", log), Log: log,
	}), p, a}
	b.controler(t, 7*24*time.Hour)
	b.controler(t, 7*24*time.Hour+10*time.Minute, "bouton:equipement_muet")
	b.regler("bouton", func(s *modele.Sante) { s.Joignable = false })
	b.controler(t, 7*24*time.Hour+20*time.Minute, "bouton:equipement_muet")
	b.controler(t, 7*24*time.Hour+30*time.Minute, "bouton:equipement_injoignable")
}

// boxTydom : passerelle sans maillage, donc hors de la carte Zigbee.
type boxTydom struct {
	erreur error
	sante  map[string]modele.Sante
}

func (b *boxTydom) Repond(context.Context) error { return b.erreur }
func (b *boxTydom) Sante(context.Context) (map[string]modele.Sante, error) {
	return b.sante, b.erreur
}

func bancTydom(t *testing.T) (banc, *boxTydom) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	volet := modele.Equipement{ID: "volet", Nom: "Volet", PieceID: "salon", Type: modele.Volet, Protocole: "tydom"}
	p := &faussePasserelle{sante: map[string]modele.Sante{"lampe": {Joignable: true, DerniereEmission: depart}}}
	box := &boxTydom{sante: map[string]modele.Sante{"volet": {Joignable: true}}}
	a := alertes.Nouveau(nil)
	return banc{Nouveau(Options{
		Pieces: []modele.Piece{{ID: "salon"}}, Equipements: []modele.Equipement{lampe, volet}, Seuils: seuils,
		Passerelles: map[string]Passerelle{"deconz": p, "tydom": box}, Pilote: pilote{}, Alertes: a, Depot: etats.Ouvrir("", log), Log: log,
	}), p, a}, box
}

func (b banc) mesure(t *testing.T, cle, etat string) {
	t.Helper()
	for _, m := range b.s.Mesures() {
		if m.Cle == cle && m.Etat == etat {
			return
		}
	}
	t.Fatalf("mesure %s %s attendue : %+v", cle, etat, b.s.Mesures())
}

// E02-REQ-15, 17, 18 : box coupée 6 min puis rétablie, une seule alerte ;
// aucune alerte par volet.
func TestBoxTydomMuette(t *testing.T) {
	b, box := bancTydom(t)
	b.controler(t, 0)
	b.mesure(t, "tydom", "normale")
	box.erreur = errors.New("coupée")
	b.controler(t, time.Minute)
	b.mesure(t, "tydom", "normale")
	b.controler(t, 7*time.Minute, "tydom:passerelle_muette")
	b.mesure(t, "tydom", "injoignable")
	b.mesure(t, "deconz", "normale")
	box.erreur = nil
	b.controler(t, 8*time.Minute)
	b.mesure(t, "tydom", "normale")
}

// E02-REQ-14 : un accès refusé s'ouvre tout de suite et remplace
// passerelle_muette.
func TestBoxTydomNonAutorisee(t *testing.T) {
	b, box := bancTydom(t)
	box.erreur = errors.New("coupée")
	b.controler(t, 0)
	b.controler(t, 6*time.Minute, "tydom:passerelle_muette")
	box.erreur = modele.ErrNonAutorisee
	b.controler(t, 7*time.Minute, "tydom:tydom_non_autorisee")
	b.mesure(t, "tydom", "injoignable")
	box.erreur = nil
	b.controler(t, 8*time.Minute)
}

// Un volet que la box ne joint plus alerte après deux contrôles ; il n'est
// jamais sur la carte Zigbee.
func TestVoletInjoignable(t *testing.T) {
	b, box := bancTydom(t)
	box.sante["volet"] = modele.Sante{}
	b.controler(t, 0)
	b.controler(t, 10*time.Minute, "volet:equipement_injoignable")
	box.sante["volet"] = modele.Sante{Joignable: true}
	b.controler(t, 20*time.Minute)
	if e := b.s.Carte().Pieces[0].Equipements; len(e) != 1 || e[0].EquipementID != "lampe" {
		t.Fatalf("carte : %+v", e)
	}
}

// E02-REQ-30, AD-16 : le thermostat est muet au seuil d'un capteur climat, et
// injoignable comme un volet.
func TestThermostatMuetEtInjoignable(t *testing.T) {
	b, box := bancTydom(t)
	b.s.o.Equipements = append(b.s.o.Equipements, modele.Equipement{ID: "th", Nom: "Chauffage", PieceID: "salon", Type: modele.Thermostat, Protocole: "tydom"})
	box.sante["th"] = modele.Sante{Joignable: true, DerniereEmission: depart}
	b.controler(t, seuils.SilenceClimat-10*time.Minute)
	b.controler(t, seuils.SilenceClimat+10*time.Minute, "th:equipement_muet")
	box.sante["th"] = modele.Sante{Joignable: true, DerniereEmission: depart.Add(seuils.SilenceClimat)}
	b.controler(t, seuils.SilenceClimat+20*time.Minute)
	box.sante["th"] = modele.Sante{}
	b.controler(t, seuils.SilenceClimat+30*time.Minute)
	b.controler(t, seuils.SilenceClimat+40*time.Minute, "th:equipement_injoignable")
}

func bancZ2M(t *testing.T) (b banc, broker *boxTydom) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	porteZ := porte
	porteZ.Protocole = "zigbee2mqtt"
	p := &faussePasserelle{sante: map[string]modele.Sante{"porte": {Joignable: true, DerniereEmission: depart}}}
	broker = &boxTydom{}
	a := alertes.Nouveau(nil)
	return banc{Nouveau(Options{
		Pieces: []modele.Piece{{ID: "salon"}}, Equipements: []modele.Equipement{porteZ}, Seuils: seuils,
		Passerelles: map[string]Passerelle{"zigbee2mqtt": p, "mosquitto": broker}, Pilote: pilote{}, Alertes: a, Depot: etats.Ouvrir("", log), Log: log,
	}), p, a}, broker
}

// E04-REQ-11, 12 : Zigbee2MQTT arrêté 6 min, une seule alerte, résolue au retour.
func TestZigbee2MQTTMuet(t *testing.T) {
	b, _ := bancZ2M(t)
	b.controler(t, 0)
	b.mesure(t, "mosquitto", "normale")
	b.mesure(t, "zigbee2mqtt", "normale")
	b.p.muette = true
	b.regler("porte", func(s *modele.Sante) { s.Joignable = false })
	b.controler(t, time.Minute)
	b.controler(t, 7*time.Minute, "zigbee2mqtt:passerelle_muette")
	b.mesure(t, "mosquitto", "normale")
	b.mesure(t, "zigbee2mqtt", "injoignable")
	b.p.muette = false
	b.regler("porte", func(s *modele.Sante) { s.Joignable = true })
	b.controler(t, 8*time.Minute)
	b.mesure(t, "zigbee2mqtt", "normale")
}

// E04-REQ-12, AD-9 : Mosquitto arrêté, lui seul est signalé ; le délai de
// Zigbee2MQTT repart au retour du broker.
func TestMosquittoMuet(t *testing.T) {
	b, broker := bancZ2M(t)
	b.controler(t, 0)
	broker.erreur, b.p.muette = errors.New("coupé"), true
	b.controler(t, time.Minute)
	b.mesure(t, "zigbee2mqtt", "normale")
	b.controler(t, 10*time.Minute, "mosquitto:passerelle_muette")
	b.mesure(t, "mosquitto", "injoignable")
	b.mesure(t, "zigbee2mqtt", "injoignable")
	broker.erreur = nil
	b.controler(t, 11*time.Minute)
	b.controler(t, 16*time.Minute, "zigbee2mqtt:passerelle_muette")
	b.p.muette = false
	b.controler(t, 17*time.Minute)
	b.mesure(t, "zigbee2mqtt", "normale")
}

// E04-REQ-10 : relevé sans réponse, la carte est gardée et le réseau n'est
// sollicité de nouveau qu'à 3 h UTC ; une autre erreur est retentée aussitôt.
func TestCarteSansReponse(t *testing.T) {
	b, _ := bancZ2M(t)
	b.p.erreur = errors.New("arrêté")
	b.controler(t, 0)
	b.p.erreur, b.p.maillage = nil, maillage(200)
	b.controler(t, time.Minute)
	if b.s.Carte().Maillage == nil {
		t.Fatal("relevé non retenté après une erreur")
	}
	muet, _ := bancZ2M(t)
	muet.p.erreur = context.DeadlineExceeded
	muet.controler(t, 0)
	muet.p.erreur, muet.p.maillage = nil, maillage(200)
	muet.controler(t, time.Minute)
	if muet.s.Carte().Maillage != nil {
		t.Fatal("relevé retenté avant 3 h UTC")
	}
	muet.controler(t, 18*time.Hour)
	if muet.s.Carte().Maillage == nil {
		t.Fatal("aucun relevé à 3 h UTC")
	}
	muet.p.erreur = context.DeadlineExceeded
	muet.controler(t, 42*time.Hour)
	if muet.s.Carte().Maillage == nil {
		t.Fatal("carte précédente perdue")
	}
}

// Le silence du premier contrôle (liaison pas encore ouverte) n'est pas écrit ;
// un silence qui dure l'est une fois, son retour aussi.
func TestLogsDUnePasserelleMuette(t *testing.T) {
	b := nouveauBanc(t)
	var lignes bytes.Buffer
	b.s.o.Log = slog.New(slog.NewTextHandler(&lignes, nil))
	b.s.o.Logs = nil
	passer := func(apres time.Duration, muette bool, silences, retours int) {
		t.Helper()
		b.p.muette = muette
		b.s.Controler(context.Background(), depart.Add(apres))
		s, r := strings.Count(lignes.String(), "ne répond pas"), strings.Count(lignes.String(), "répond à nouveau")
		if s != silences || r != retours {
			t.Fatalf("après %v : %d silences et %d retours : %s", apres, s, r, lignes.String())
		}
	}
	passer(0, true, 0, 0)
	passer(10*time.Second, false, 0, 0)
	passer(20*time.Second, true, 1, 0)
	passer(30*time.Second, true, 1, 0)
	passer(40*time.Second, false, 1, 1)
	passer(50*time.Second, false, 1, 1)
}
