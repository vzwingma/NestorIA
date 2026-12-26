package ouvertures

import (
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	porte   = "porte"
	fenetre = "fenetre"
	autre   = "non_declare"
)

var declarees = []modele.Ouverture{
	{EquipementID: porte, Alerte: 30 * time.Second, Rappels: []time.Duration{5 * time.Minute, 30 * time.Minute}},
	{EquipementID: fenetre, Alerte: 15 * time.Minute, Rappels: []time.Duration{45 * time.Minute}},
}

// maison : des capteurs et deux horloges réglés par le test.
type maison struct {
	t            *testing.T
	ouverts      map[string]bool
	perdus       map[string]bool
	date         time.Time
	ecoule       time.Duration
	synchronisee bool
	vide         bool
	registre     *alertes.Registre
	faits        []string
	s            *Surveillance
}

func nouvelle(t *testing.T, conservees []alertes.Alerte, liste []modele.Ouverture) *maison {
	m := &maison{t: t, ouverts: map[string]bool{}, perdus: map[string]bool{}, synchronisee: true,
		date: time.Now().UTC().Truncate(time.Second), registre: alertes.Nouveau(conservees)}
	m.registre.Abonner(func(fait string, _ alertes.Alerte) { m.faits = append(m.faits, fait) })
	m.s = Nouvelle(Options{
		Ouvertures: liste, Noms: modele.Noms{porte: "Porte", fenetre: "Fenêtre"}, Alertes: m.registre,
		Etat: func(id string) modele.Instantane {
			i := modele.Instantane{Etat: modele.Etat{modele.Ouvert: m.ouverts[id]}, Disponibilite: modele.Disponible}
			if m.perdus[id] {
				i.Disponibilite = modele.Injoignable
			}
			return i
		},
		Horloge: func() time.Time { return m.date }, Ecoule: func() time.Duration { return m.ecoule },
		Synchronisee: func() (bool, error) { return m.synchronisee, nil },
		Vide:         func() bool { return m.vide },
	})
	return m
}

// apres fait passer le temps, seconde par seconde.
func (m *maison) apres(d time.Duration) *maison {
	m.s.Relever()
	for fin := m.ecoule + d; m.ecoule < fin; {
		m.ecoule += time.Second
		m.date = m.date.Add(time.Second)
		m.s.Relever()
	}
	return m
}

func (m *maison) alertes() []alertes.Alerte { return m.registre.Lister("", 100) }

// attendu : le nombre d'alertes, et l'état et le compte de rappels de la
// dernière.
func (m *maison) attendu(n int, etat string, rappels int) {
	m.t.Helper()
	l := m.alertes()
	if len(l) != n {
		m.t.Fatalf("%d alertes, %d attendues : %+v", len(l), n, l)
	}
	if n > 0 && (l[0].Etat != etat || l[0].Rappels.Nombre != rappels) {
		m.t.Fatalf("alerte %s à %d rappels, %s à %d attendu", l[0].Etat, l[0].Rappels.Nombre, etat, rappels)
	}
}

// E03-REQ-30, 31, 32 et 34. Parité avec Devices_Ouvertures.lua : la porte
// restée ouverte prévient à 30 s ; les rappels sans fin du script sont
// remplacés par les délais déclarés.
func TestDevicesOuvertures(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	m.ouverts[porte] = true
	m.apres(29*time.Second).attendu(0, "", 0)
	m.apres(time.Second).attendu(1, alertes.Ouverte, 0)
	a := m.alertes()[0]
	if a.Message != "Porte : restée ouverte." || !a.OuverteLe.After(time.Time{}) ||
		m.date.Sub(*a.Depuis) != 30*time.Second || !a.Rappels.ProchainLe.Equal(a.Depuis.Add(5*time.Minute)) {
		t.Fatalf("%+v %+v", a, a.Rappels)
	}
	m.apres(5*time.Minute).attendu(1, alertes.Ouverte, 1)
	m.apres(24*time.Hour).attendu(1, alertes.Ouverte, 2)
	if r := m.alertes()[0].Rappels; r.ProchainLe != nil || r.DernierLe == nil {
		t.Fatalf("%+v", r)
	}
	m.ouverts[porte] = false
	m.apres(time.Second).attendu(1, alertes.Resolue, 2)
	if m.alertes()[0].Rappels.ProchainLe != nil {
		t.Fatal("une alerte résolue annonce encore un rappel")
	}
	if len(m.faits) != 4 || m.faits[0] != alertes.FaitOuverte || m.faits[1] != alertes.FaitRappel || m.faits[3] != alertes.FaitResolue {
		t.Fatalf("%v", m.faits)
	}
}

// E03-REQ-30 et 78 : contrairement à Devices_Ouvertures.lua, dont le minuteur
// survit à la fermeture, chaque ouverture repart de zéro.
func TestNouvelleOuverture(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	for range 2 {
		m.ouverts[porte] = true
		m.apres(20 * time.Second)
		m.ouverts[porte] = false
		m.apres(2 * time.Second)
	}
	m.attendu(0, "", 0)
	m.ouverts[porte] = true
	m.apres(30*time.Second).attendu(1, alertes.Ouverte, 0)
}

// E03-REQ-70 : chacune à son délai ; un capteur non déclaré n'alerte pas.
func TestDelaisParOuverture(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	m.ouverts[fenetre], m.ouverts[autre] = true, true
	m.apres(15*time.Minute-time.Second).attendu(0, "", 0)
	m.apres(time.Second).attendu(1, alertes.Ouverte, 0)
}

// E03-REQ-33 et 34.
func TestLaisserOuvert(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	m.ouverts[porte] = true
	m.apres(2 * time.Minute)
	a, err := m.registre.Arreter(m.alertes()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	m.date = m.date.Add(time.Second)
	b, err := m.registre.Arreter(a.ID)
	if err != nil || !b.Rappels.ArretesLe.Equal(*a.Rappels.ArretesLe) || b.Rappels.ProchainLe != nil {
		t.Fatalf("%v %+v", err, b.Rappels)
	}
	m.apres(time.Hour).attendu(1, alertes.Ouverte, 0)
	m.ouverts[porte] = false
	m.apres(time.Second).attendu(1, alertes.Resolue, 0)
	if _, err := m.registre.Arreter(a.ID); err != alertes.ErrResolue {
		t.Fatalf("%v", err)
	}
	// L'ouverture suivante est surveillée normalement (AD-45).
	m.ouverts[porte] = true
	m.apres(6*time.Minute).attendu(2, alertes.Ouverte, 1)
}

// E03-REQ-74.
func TestCapteurPerdu(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	m.ouverts[porte] = true
	m.apres(20 * time.Second)
	m.perdus[porte] = true
	m.apres(time.Minute).attendu(0, "", 0)
	m.perdus[porte] = false
	m.apres(0).attendu(1, alertes.Ouverte, 0)
	if m.date.Sub(*m.alertes()[0].Depuis) != 80*time.Second {
		t.Fatal("l'heure d'ouverture d'origine est perdue")
	}
	m.perdus[porte], m.ouverts[porte] = true, false
	m.apres(10*time.Minute).attendu(1, alertes.Ouverte, 0)
	m.perdus[porte] = false
	m.apres(0).attendu(1, alertes.Resolue, 0)
}

// AD-41 : l'heure qui recule ou avance ne crée ni ne retarde rien.
func TestRecalageDeLHeure(t *testing.T) {
	m := nouvelle(t, nil, declarees)
	m.ouverts[porte] = true
	m.apres(20 * time.Second)
	m.date = m.date.Add(time.Hour)
	m.apres(9*time.Second).attendu(0, "", 0)
	m.date = m.date.Add(-2 * time.Hour)
	m.apres(time.Second).attendu(1, alertes.Ouverte, 0)
	m.date = m.date.Add(time.Hour)
	m.apres(time.Minute).attendu(1, alertes.Ouverte, 0)
}

// E03-REQ-73.
func TestRedemarrage(t *testing.T) {
	avant := nouvelle(t, nil, declarees)
	avant.ouverts[porte] = true
	avant.apres(time.Minute)
	conservees := avant.registre.Conserver()

	// Deux rappels échus : un seul part, au rang du dernier, et seulement une
	// fois l'heure sûre.
	m := nouvelle(t, conservees, declarees)
	m.date, m.synchronisee = avant.date.Add(40*time.Minute), false
	m.ouverts[porte] = true
	m.apres(time.Minute).attendu(1, alertes.Ouverte, 0)
	m.synchronisee = true
	m.apres(time.Minute).attendu(1, alertes.Ouverte, 2)
	if len(m.faits) != 1 || m.faits[0] != alertes.FaitRappel {
		t.Fatalf("%v", m.faits)
	}

	// Rappels arrêtés : ils le restent.
	if _, err := avant.registre.Arreter(conservees[0].ID); err != nil {
		t.Fatal(err)
	}
	m = nouvelle(t, avant.registre.Conserver(), declarees)
	m.date = avant.date.Add(40 * time.Minute)
	m.ouverts[porte] = true
	m.apres(time.Minute).attendu(1, alertes.Ouverte, 0)

	// Refermée pendant l'arrêt : résolue.
	m = nouvelle(t, conservees, declarees)
	m.apres(0).attendu(1, alertes.Resolue, 0)

	// Ouverture retirée de la configuration : résolue au démarrage.
	nouvelle(t, conservees, declarees[1:]).attendu(1, alertes.Resolue, 0)
}

func TestDuree(t *testing.T) {
	for d, attendu := range map[time.Duration]string{
		30 * time.Second: "30 s", 5 * time.Minute: "5 min", 2 * time.Hour: "2 h", 135 * time.Minute: "2 h 15 min",
	} {
		if got := Duree(d); got != attendu {
			t.Errorf("%v : %q", d, got)
		}
	}
}
