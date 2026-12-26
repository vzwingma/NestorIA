package notifications

import (
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications/faux"
)

func bancPassages(t *testing.T) (*banc, *bool) {
	b, vide := nouveauBanc(t), true
	b.o.Noms, b.o.Vide = modele.Noms{"porte": "Porte"}, func() bool { return vide }
	b.s = Nouveau(b.o)
	return b, &vide
}

// texte vérifie une notification, et qu'elle ne dit pas l'absence (E03-REQ-83).
func texte(t *testing.T, m []faux.Message, titre, canal string, extraits ...string) faux.Message {
	t.Helper()
	if len(m) != 1 {
		t.Fatalf("%d envois : %+v", len(m), m)
	}
	n, corps := m[0], m[0].Notification["body"]
	if n.Notification["title"] != titre || n.Android.Notification["channel_id"] != canal {
		t.Fatalf("%+v", n)
	}
	for _, e := range extraits {
		if !strings.Contains(corps, e) {
			t.Errorf("%q sans %q", corps, e)
		}
	}
	for _, mot := range []string{"vide", "absent", "présent"} {
		if strings.Contains(strings.ToLower(titre+corps), mot) {
			t.Errorf("%q dit %q", corps, mot)
		}
	}
	return n
}

// E03-REQ-79 et 83 : l'ouverture, puis la fermeture sonnent, dans la même
// notification ; un redémarrage ne renvoie rien.
func TestPassageNotifie(t *testing.T) {
	b, _ := bancPassages(t)
	depuis := b.heure
	b.registre.SignalerPassage(cible("porte"), "Porte : ouverture, maison vide.", &depuis, nil)
	n := texte(t, b.tour(0), "Ouverture : Porte", CanalOuvertures, depuis.UTC().Format("15:04"))
	b.s = Nouveau(b.o)
	if m := b.tour(time.Second); len(m) != 0 {
		t.Fatalf("deux fois : %+v", m)
	}
	b.registre.Refermer(cible("porte"), depuis.Add(time.Second))
	f := texte(t, b.tour(time.Second), "Fermeture : Porte", CanalOuvertures, "Ouverture à", "fermeture à")
	if f.Android.Notification["tag"] != n.Android.Notification["tag"] || f.Android.Priority != "high" {
		t.Fatalf("%+v", f)
	}
	b.s = Nouveau(b.o)
	if m := b.tour(time.Second); len(m) != 0 {
		t.Fatalf("fermeture deux fois : %+v", m)
	}
}

// AD-49 : refermée après un retour, sans son.
func TestPassageRefermeApresRetour(t *testing.T) {
	b, vide := bancPassages(t)
	depuis := b.heure
	b.registre.SignalerPassage(cible("porte"), "", &depuis, nil)
	b.tour(0)
	*vide = false
	b.registre.Refermer(cible("porte"), depuis)
	if n := texte(t, b.tour(time.Second), "Fermeture : Porte", CanalASurveiller); n.Android.Priority != "normal" {
		t.Fatalf("%+v", n)
	}
}

// E03-REQ-82 : terminé avant l'envoi, un passage part quand même, une fois ;
// plus après 24 h.
func TestPassageBrefOuCoupure(t *testing.T) {
	b, _ := bancPassages(t)
	depuis, fin := b.heure.Add(-3*time.Minute), b.heure
	b.registre.SignalerPassage(cible("porte"), "", &depuis, &fin)
	b.f.Refuser(true)
	b.tour(0)
	b.f.Refuser(false)
	texte(t, b.tour(time.Hour), "Fermeture : Porte", CanalOuvertures, depuis.UTC().Format("15:04"), fin.UTC().Format("15:04"))
	if m := b.tour(time.Hour); len(m) != 0 {
		t.Fatalf("deux fois : %+v", m)
	}

	b, _ = bancPassages(t)
	b.registre.SignalerPassage(cible("porte"), "", nil, &fin)
	if m := b.tour(25 * time.Hour); len(m) != 0 {
		t.Fatalf("trop ancien : %+v", m)
	}
}

// Une fermeture seule ; une date quand ce n'est plus le même jour ; une
// ouverture qui n'est plus déclarée.
func TestTextePassage(t *testing.T) {
	b, _ := bancPassages(t)
	le := time.Date(2027, 1, 5, 14, 2, 0, 0, time.UTC)
	porte := cible("porte")
	for _, cas := range []struct {
		a            alertes.Alerte
		maintenant   time.Time
		titre, corps string
	}{
		{alertes.Alerte{Cible: porte, RefermeeLe: &le}, le, "Fermeture : Porte", "À 14:02."},
		{alertes.Alerte{Cible: porte, Depuis: &le}, le.Add(12 * time.Hour), "Ouverture : Porte", "À 14:02 le 05/01."},
		{alertes.Alerte{Cible: porte, Depuis: &le, Etat: alertes.Resolue}, le, "Ouverture : Porte", "Plus surveillée."},
	} {
		if titre, corps := b.s.textePassage(cas.a, cas.maintenant); titre != cas.titre || corps != cas.corps {
			t.Errorf("%q %q", titre, corps)
		}
	}
}
