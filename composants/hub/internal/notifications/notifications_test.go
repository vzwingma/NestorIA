package notifications

import (
	"bytes"
	"context"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications/faux"
)

const tel = "01a2bb10-0000-7000-8000-000000000001"

type banc struct {
	t        *testing.T
	f        *faux.Faux
	s        *Service
	o        Options
	registre *alertes.Registre
	heure    time.Time
	journal  *bytes.Buffer
}

// nouveauBanc : un téléphone inscrit, à midi (heure universelle).
func nouveauBanc(t *testing.T) *banc {
	t.Helper()
	b := &banc{t: t, f: &faux.Faux{}, registre: alertes.Nouveau(nil), journal: &bytes.Buffer{}}
	srv := httptest.NewServer(b.f)
	t.Cleanup(srv.Close)
	cle, err := faux.Cle(srv.URL + "/jeton")
	if err != nil {
		t.Fatal(err)
	}
	compte, err := LireCompte(cle)
	if err != nil {
		t.Fatal(err)
	}
	// Les alertes portent l'heure réelle : l'horloge du banc en part.
	b.heure = time.Date(2030, 1, 10, 12, 0, 0, 0, time.UTC)
	b.o = Options{
		Compte: compte, URL: srv.URL, Chemin: filepath.Join(t.TempDir(), Fichier), Alertes: b.registre,
		Fuseau: time.UTC, Log: slog.New(slog.NewTextHandler(b.journal, nil)),
		Maintenant: func() time.Time { return b.heure },
	}
	b.s = Nouveau(b.o)
	// Inscrit avant toute alerte, qui porte l'heure réelle.
	b.heure = time.Now().Add(-time.Hour)
	if _, err := b.s.Inscrire(tel, "adresse-secrete", true, "adulte"); err != nil {
		t.Fatal(err)
	}
	b.heure = time.Now()
	return b
}

func (b *banc) tour(apres time.Duration) []faux.Message {
	b.t.Helper()
	b.heure = b.heure.Add(apres)
	avant := len(b.f.Recus())
	b.s.tour(context.Background())
	return b.f.Recus()[avant:]
}

// midi ramène l'horloge à midi du lendemain : pas de résumé en cours de test.
func (b *banc) aMidi() {
	d := time.Now().UTC().AddDate(0, 0, 1)
	b.heure = time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)
}

func cible(id string) *alertes.Cible {
	return &alertes.Cible{Genre: alertes.GenreEquipement, ID: id}
}

// E06-REQ-75 : chaque rappel remplace la notification, une seule fois ; « laisser
// ouvert » n'en ajoute pas, et la fermeture donne « Terminé ».
func TestRappelsDOuverture(t *testing.T) {
	b := nouveauBanc(t)
	depuis := time.Now().Add(-10 * time.Minute)
	b.registre.OuvrirOubli(cible("porte"), "Porte : restée ouverte.", depuis, nil)
	m := b.tour(0)
	heure := depuis.UTC().Format("15:04")
	if len(m) != 1 || m[0].Android.Notification["channel_id"] != CanalOuvertures || !strings.Contains(m[0].Notification["body"], heure) {
		t.Fatalf("ouverture : %+v", m)
	}
	etiquette := m[0].Android.Notification["tag"]
	a, _ := b.registre.OuverteDe(alertes.OuvertureOubliee, cible("porte"))
	b.registre.Rappeler(a.ID, 1, nil, "")
	m = b.tour(time.Minute)
	if len(m) != 1 || m[0].Android.Notification["tag"] != etiquette || m[0].Android.Priority == "normal" {
		t.Fatalf("rappel : %+v", m)
	}
	b.s = Nouveau(b.o)
	if m := b.tour(time.Minute); len(m) != 0 {
		t.Fatalf("rappel envoyé deux fois : %+v", m)
	}
	b.registre.Resoudre(alertes.OuvertureOubliee, cible("porte"))
	if m := b.tour(time.Minute); len(m) != 1 || m[0].Notification["title"] != "Terminé" {
		t.Fatalf("fermeture : %+v", m)
	}
}

// E06-REQ-70 : les pannes attendent 2 minutes, partent ensemble, puis
// « Terminé » remplace la notification quand toutes sont résolues.
func TestPannesGroupeesPuisTerminees(t *testing.T) {
	b := nouveauBanc(t)
	b.registre.Ouvrir(alertes.EquipementMuet, cible("a"), "Porte : sans nouvelles.")
	b.registre.Ouvrir(alertes.EquipementInjoignable, cible("b"), "Prise : injoignable.")
	if m := b.tour(time.Minute); len(m) != 0 {
		t.Fatalf("avant 2 minutes : %+v", m)
	}
	m := b.tour(2 * time.Minute)
	if len(m) != 1 || m[0].Notification["title"] != "2 pannes dans la maison" || m[0].Android.Notification["channel_id"] != CanalPannes {
		t.Fatalf("groupe : %+v", m)
	}
	etiquette := m[0].Android.Notification["tag"]
	// Un redémarrage ne renvoie rien.
	b.s = Nouveau(b.o)
	if m := b.tour(time.Minute); len(m) != 0 {
		t.Fatalf("renvoi après redémarrage : %+v", m)
	}
	b.registre.Resoudre(alertes.EquipementMuet, cible("a"))
	if m := b.tour(time.Minute); len(m) != 0 {
		t.Fatalf("une alerte encore ouverte : %+v", m)
	}
	b.registre.Resoudre(alertes.EquipementInjoignable, cible("b"))
	m = b.tour(time.Minute)
	if len(m) != 1 || m[0].Notification["title"] != "Terminé" || m[0].Android.Notification["tag"] != etiquette || m[0].Android.Priority != "normal" {
		t.Fatalf("terminé : %+v", m)
	}
	if m := b.tour(time.Minute); len(m) != 0 {
		t.Fatalf("terminé deux fois : %+v", m)
	}
	if s := b.journal.String(); strings.Contains(s, "adresse-secrete") {
		t.Fatalf("adresse dans les logs : %s", s)
	}
}

// Une alerte résolue avant son envoi n'est jamais notifiée ; la même condition
// qui revient ne l'est qu'une fois par 24 h.
func TestResolueAvantEnvoiEtRepetition(t *testing.T) {
	b := nouveauBanc(t)
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	b.registre.Resoudre(alertes.NasInjoignable, nil)
	if m := b.tour(time.Hour); len(m) != 0 {
		t.Fatalf("résolue avant envoi : %+v", m)
	}
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	if m := b.tour(time.Hour); len(m) != 1 {
		t.Fatalf("premier envoi : %+v", m)
	}
	b.registre.Resoudre(alertes.NasInjoignable, nil)
	b.tour(time.Minute) // Terminé
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	if m := b.tour(time.Hour); len(m) != 0 {
		t.Fatalf("répétée dans les 24 h : %+v", m)
	}
	if m := b.tour(24 * time.Hour); len(m) != 1 {
		t.Fatalf("après 24 h, toujours ouverte : %+v", m)
	}
}

// E06-REQ-69 : les alertes à surveiller partent en un résumé silencieux à 19 h.
func TestResumeQuotidien(t *testing.T) {
	b := nouveauBanc(t)
	b.registre.Ouvrir(alertes.PileFaible, cible("a"), "Porte : pile à 19 %.")
	b.registre.Ouvrir(alertes.PiDisque, &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesurePi}, "Disque plein.")
	b.aMidi()
	if m := b.tour(0); len(m) != 0 {
		t.Fatalf("avant 19 h : %+v", m)
	}
	m := b.tour(7*time.Hour + time.Minute)
	if len(m) != 1 || m[0].Android.Notification["channel_id"] != CanalASurveiller || strings.Count(m[0].Notification["body"], "\n") != 1 {
		t.Fatalf("résumé : %+v", m)
	}
	b.registre.Ouvrir(alertes.LienFaible, cible("c"), "Lien faible.")
	if m := b.tour(time.Hour); len(m) != 0 {
		t.Fatalf("second résumé le même jour : %+v", m)
	}
	if m := b.tour(23 * time.Hour); len(m) != 1 {
		t.Fatalf("résumé du lendemain : %+v", m)
	}
}

// Un résumé refusé est retenté le soir même.
func TestResumeRetenteApresEchec(t *testing.T) {
	b := nouveauBanc(t)
	b.registre.Ouvrir(alertes.PileFaible, cible("a"), "Porte : pile à 19 %.")
	b.aMidi()
	b.tour(0)
	b.f.Refuser(true)
	b.tour(7*time.Hour + time.Minute)
	b.f.Refuser(false)
	if m := b.tour(20 * time.Minute); len(m) != 1 {
		t.Fatalf("résumé perdu : %+v", m)
	}
}

// E06-REQ-71, 73 : un envoi refusé est retenté avec un délai croissant ; après
// une heure d'échec, l'alerte du canal s'ouvre, et se ferme au retour.
func TestEchecRepriseEtAlerte(t *testing.T) {
	b := nouveauBanc(t)
	b.tour(0)
	b.f.Refuser(true)
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	b.tour(3 * time.Minute)
	if got := b.s.Mesures()[0].Etat; got != "injoignable" {
		t.Fatalf("mesure : %s", got)
	}
	canal := &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}
	if b.registre.EstOuverte(alertes.NotificationsEnEchec, canal) {
		t.Fatal("alerte ouverte trop tôt")
	}
	b.tour(time.Hour)
	if !b.registre.EstOuverte(alertes.NotificationsEnEchec, canal) {
		t.Fatal("alerte non ouverte après une heure")
	}
	b.f.Refuser(false)
	m := b.tour(16 * time.Minute)
	if len(m) != 1 || !strings.Contains(m[0].Notification["body"], "depuis") {
		t.Fatalf("rattrapage : %+v", m)
	}
	if b.registre.EstOuverte(alertes.NotificationsEnEchec, canal) || b.s.Mesures()[0].Etat != "normale" {
		t.Fatal("canal non revenu")
	}
}

// Internet coupé n'est pas un échec du canal ; au retour, l'envoi repart aussitôt.
func TestInternetCoupe(t *testing.T) {
	b := nouveauBanc(t)
	internet := &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	b.tour(0)
	b.registre.Ouvrir(alertes.InternetCoupe, internet, "Internet est coupé.")
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	b.f.Refuser(true)
	for range 8 {
		b.tour(15 * time.Minute)
	}
	if b.registre.EstOuverte(alertes.NotificationsEnEchec, &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}) {
		t.Fatal("alerte du canal pendant une coupure d'internet")
	}
	b.f.Refuser(false)
	b.registre.Resoudre(alertes.InternetCoupe, internet)
	m := b.tour(time.Second)
	if len(m) != 1 || !strings.Contains(m[0].Notification["body"], "NAS") || strings.Contains(m[0].Notification["body"], "Internet") {
		t.Fatalf("au retour : %+v", m)
	}
}

// E06-REQ-74 : adresse inconnue de Firebase, 90 jours sans réinscription,
// téléphone coupé.
func TestOubliEtCoupure(t *testing.T) {
	b := nouveauBanc(t)
	if _, err := b.s.Inscrire(tel, "adresse-secrete", false, "adulte"); err != nil {
		t.Fatal(err)
	}
	b.registre.Ouvrir(alertes.NasInjoignable, nil, "NAS injoignable.")
	if m := b.tour(time.Hour); len(m) != 0 {
		t.Fatalf("téléphone coupé : %+v", m)
	}
	if _, err := b.s.Inscrire(tel, "inconnue", true, "adulte"); err != nil {
		t.Fatal(err)
	}
	b.registre.Ouvrir(alertes.TydomNonAutorisee, nil, "Box Tydom refusée.")
	b.heure = time.Now().Add(-time.Minute)
	b.s.c.Telephones[0].InscritLe = b.heure.Add(-time.Hour)
	b.tour(time.Hour)
	if a := b.s.Appareils(); len(a) != 0 {
		t.Fatalf("adresse inconnue gardée : %+v", a)
	}
	if _, err := b.s.Inscrire(tel, "adresse-secrete", true, "adulte"); err != nil {
		t.Fatal(err)
	}
	b.tour(91 * 24 * time.Hour)
	if a := b.s.Appareils(); len(a) != 0 {
		t.Fatalf("téléphone oublié gardé : %+v", a)
	}
}

// Sans clé, le service ne fait rien et ne publie aucune mesure.
func TestSansCle(t *testing.T) {
	registre := alertes.Nouveau(nil)
	canal := &alertes.Cible{Genre: alertes.GenreMesure, ID: CleMesure}
	registre.Ouvrir(alertes.NotificationsEnEchec, canal, "ancienne")
	s := Nouveau(Options{Chemin: filepath.Join(t.TempDir(), Fichier), Alertes: registre, Log: slog.New(slog.NewTextHandler(os.Stderr, nil))})
	s.Surveiller(context.Background())
	if s.Reglees() || len(s.Mesures()) != 0 || registre.EstOuverte(alertes.NotificationsEnEchec, canal) {
		t.Fatal("sans clé, rien ne doit être publié")
	}
}

func TestCleInvalide(t *testing.T) {
	for _, v := range []string{"pas-du-base64!", "e30=", "c2VjcmV0"} {
		if _, err := LireCompte(v); err == nil || strings.Contains(err.Error(), v) {
			t.Errorf("%q : %v", v, err)
		}
	}
}

// E06-REQ-93 : un téléphone inscrit dont la personne est devenue invitée ne
// reçoit plus rien ; redevenue utilisateur, elle reçoit la suite.
func TestInviteNeRecoitRien(t *testing.T) {
	b := nouveauBanc(t)
	admis := false
	b.o.Admis = func(sujet string) bool { return admis && sujet == "adulte" }
	b.s = Nouveau(b.o)
	b.registre.OuvrirOubli(cible("porte"), "Porte : restée ouverte.", time.Now(), nil)
	if m := b.tour(0); len(m) != 0 {
		t.Fatalf("invité : %+v", m)
	}
	admis = true
	if m := b.tour(time.Minute); len(m) != 1 {
		t.Fatalf("utilisateur : %+v", m)
	}
}
