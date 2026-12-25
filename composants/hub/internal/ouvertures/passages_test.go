package ouvertures

import (
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// La porte attend un retour 5 min ; la fenêtre, non (E03 AD-48).
var passages = []modele.Ouverture{
	{EquipementID: porte, Alerte: time.Hour, AttenteRetour: 5 * time.Minute},
	{EquipementID: fenetre, Alerte: time.Hour},
}

func vide(t *testing.T, conservees []alertes.Alerte) *maison {
	m := nouvelle(t, conservees, passages)
	m.vide = true
	return m
}

// bouger change l'état d'un capteur, puis laisse passer d.
func (m *maison) bouger(id string, ouvert bool, d time.Duration) *maison {
	m.s.Relever()
	m.ouverts[id] = ouvert
	return m.apres(d)
}

func (m *maison) nombre(n int) []alertes.Alerte {
	m.t.Helper()
	l := m.alertes()
	if len(l) != n {
		m.t.Fatalf("%d alertes, %d attendues : %+v", len(l), n, l)
	}
	return l
}

// E03-REQ-30, 79 et 81. Parité avec Devices_Ouvertures.lua, qui prévient à
// chaque ouverture et fermeture : ici, maison vide seulement.
func TestPassageMaisonVide(t *testing.T) {
	m := vide(t, nil)
	m.bouger(fenetre, true, 0)
	a := m.nombre(1)[0]
	if a.Type != alertes.OuvertureMaisonVide || a.Etat != alertes.Ouverte || a.Depuis == nil ||
		a.Message != "Fenêtre : ouverture, maison vide." || alertes.Gravite(a.Type) != alertes.Alarme {
		t.Fatalf("%+v", a)
	}
	m.vide = false // la fermeture après un retour résout aussi
	m.bouger(fenetre, false, 0)
	if a := m.nombre(1)[0]; a.Etat != alertes.Resolue || a.RefermeeLe == nil || !a.RefermeeLe.Equal(m.date) {
		t.Fatalf("%+v", a)
	}
	if err := m.registre.Arretable(a.ID); err != alertes.ErrSansRappel {
		t.Fatalf("laisser ouvert : %v", err)
	}
}

// E03-REQ-79 : la porte prévient à 5 min, pas avant.
func TestAttenteDeLaPorte(t *testing.T) {
	m := vide(t, nil)
	m.bouger(porte, true, 4*time.Minute+59*time.Second).nombre(0)
	debut := m.date.Add(-4*time.Minute - 59*time.Second)
	m.date = m.date.Add(-time.Hour) // AD-48 : l'heure recule, l'attente non
	a := m.apres(time.Second).nombre(1)[0]
	if !a.Depuis.Equal(debut) {
		t.Fatalf("ouverture à %v, %v attendu", a.Depuis, debut)
	}
}

// E03-REQ-80 : un téléphone revenu à 4 min, puis reparti, ne laisse rien.
func TestRetourPendantLAttente(t *testing.T) {
	m := vide(t, nil)
	m.bouger(porte, true, 10*time.Second)
	m.bouger(porte, false, 4*time.Minute)
	m.vide = false
	m.apres(time.Minute)
	m.vide = true
	m.apres(10 * time.Minute).nombre(0)
}

// E03-REQ-82 : plusieurs passages pendant l'attente donnent un signalement, avec
// la première ouverture et la dernière fermeture ; une fermeture ne relance pas
// l'attente.
func TestPassageBref(t *testing.T) {
	m := vide(t, nil)
	m.bouger(porte, true, time.Minute)
	debut := m.date.Add(-time.Minute)
	m.bouger(porte, false, time.Minute)
	m.bouger(porte, true, time.Minute)
	m.bouger(porte, false, time.Minute)
	m.apres(59 * time.Second).nombre(0)
	a := m.apres(time.Second).nombre(1)[0]
	if a.Etat != alertes.Resolue || a.ResolueLe == nil || !a.Depuis.Equal(debut) || !a.RefermeeLe.Equal(debut.Add(3*time.Minute)) {
		t.Fatalf("%+v", a)
	}
}

// E03-REQ-81 : laissée ouverte au départ, refermée maison vide.
func TestFermetureSeule(t *testing.T) {
	m := vide(t, nil)
	m.vide = false
	m.bouger(fenetre, true, time.Minute).nombre(0)
	m.vide = true
	a := m.bouger(fenetre, false, 0).nombre(1)[0]
	if a.Etat != alertes.Resolue || a.Depuis != nil || a.RefermeeLe == nil || a.Message != "Fenêtre : fermeture, maison vide." {
		t.Fatalf("%+v", a)
	}
}

// E03-REQ-84 : présents ou présence inconnue, aucun passage signalé ; sans
// fonction de présence non plus.
func TestMaisonOccupee(t *testing.T) {
	m := vide(t, nil)
	m.vide = false
	m.bouger(fenetre, true, time.Minute)
	m.bouger(fenetre, false, time.Minute).nombre(0)
	m.s.o.Vide = nil
	m.bouger(fenetre, true, time.Minute).nombre(0)
}

// AD-47 : au démarrage, une ouverture déjà là ne prévient pas, sa fermeture si ;
// une alerte conservée se résout.
func TestPassageAuRedemarrage(t *testing.T) {
	m := vide(t, nil)
	m.ouverts[fenetre] = true
	m.apres(time.Minute).nombre(0)
	m.bouger(fenetre, false, 0).nombre(1)

	m = vide(t, nil)
	m.bouger(fenetre, true, 0)
	conservees := m.registre.Conserver()
	m = vide(t, conservees)
	if a := m.apres(0).nombre(1)[0]; a.Etat != alertes.Resolue || a.RefermeeLe == nil {
		t.Fatalf("%+v", a)
	}
	// Ouverture plus déclarée.
	if a := nouvelle(t, conservees, nil).nombre(1)[0]; a.Etat != alertes.Resolue {
		t.Fatalf("%+v", a)
	}
}

// AD-47 : un capteur muet, revenu dans un autre état, est un passage.
func TestCapteurRevenuOuvert(t *testing.T) {
	m := vide(t, nil)
	m.apres(time.Second)
	m.perdus[fenetre], m.ouverts[fenetre] = true, true
	m.apres(time.Minute).nombre(0)
	m.perdus[fenetre] = false
	m.apres(0).nombre(1)
}
