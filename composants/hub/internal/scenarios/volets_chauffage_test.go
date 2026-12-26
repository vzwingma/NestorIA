package scenarios_test

// Story 3.4 : volets et chauffage de config/. Parité avec les scènes Scene_0 à
// Scene_4 et les rejeux de Device_Presence_Domicile.lua et
// Device_Mode_Domicile.lua (E03-REQ-30). Le 22/12/2026 est un mardi.

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/phases"
)

const (
	tousVolets      = "01a29b0c-8aae-79c5-8eee-acca855c4ca9"
	voletsChambres  = "01a29b0c-8aab-7019-9df6-c777206a00ab"
	chauffage       = "01a2a037-548c-75fd-9bab-bbd5fb4fed07"
	voletsDuSoir    = "01a2a47b-1b90-708e-9592-3a4676c02216"
	chauffageDuJour = "01a2a47b-1bb5-765f-b0a1-0bbbf478bd8d"
	chauffageDuSoir = "01a2a47b-1bda-753c-84ec-5d83ead008c3"
)

func (b *banc) membres(groupe string) []string {
	for _, g := range b.cfg.Groupes {
		if g.ID == groupe {
			return g.EquipementIDs
		}
	}
	b.t.Fatalf("groupe %s absent", groupe)
	return nil
}

func (b *banc) volets() []string   { return b.membres(tousVolets) }
func (b *banc) chambres() []string { return b.membres(voletsChambres) }

func (b *banc) placer(id string, position int) {
	b.maison.mu.Lock()
	defer b.maison.mu.Unlock()
	b.maison.etats[id] = modele.Instantane{Etat: modele.Etat{modele.Position: position}, Disponibilite: modele.Disponible}
}

func (b *banc) thermostat(consigne float64, regime string) {
	b.maison.mu.Lock()
	defer b.maison.mu.Unlock()
	b.maison.etats[chauffage] = modele.Instantane{
		Etat: modele.Etat{modele.Consigne: consigne, modele.Regime: regime}, Disponibilite: modele.Disponible}
}

func (b *banc) position(id string) any { return b.maison.Etat(id).Etat[modele.Position] }
func (b *banc) consigne() any          { return b.maison.Etat(chauffage).Etat[modele.Consigne] }

func (b *banc) attendre(quoi string, positions []string, attendue int) {
	b.t.Helper()
	for _, id := range positions {
		if p := b.position(id); p != attendue {
			b.t.Fatalf("%s : volet %s à %v, attendu %d", quoi, id, p, attendue)
		}
	}
}

// envois vers un volet ou le thermostat depuis le dernier appel.
func (b *banc) envois() (out []envoi) {
	b.maison.mu.Lock()
	defer b.maison.mu.Unlock()
	for _, e := range b.maison.envois {
		if slices.ContainsFunc(b.cfg.Equipements, func(x modele.Equipement) bool {
			return x.ID == e.id && (x.Type == modele.Volet || x.Type == modele.Thermostat)
		}) {
			out = append(out, e)
		}
	}
	b.maison.envois = nil
	return out
}

func (b *banc) regler(cle, valeur string) {
	b.t.Helper()
	// Un choix arrive entre deux examens, jamais à l'instant du dernier.
	b.heure = b.heure.Add(time.Second)
	if _, err := b.cal.Choisir(cle, valeur); err != nil {
		b.t.Fatal(err)
	}
	b.moteur.Examiner(context.Background())
}

// maisonDeVolets : volets à une position, chauffage à 15 °C.
func maisonDeVolets(t *testing.T, debut time.Time, presence string, position int) *banc {
	t.Helper()
	b := nouveauBanc(t, debut, presence)
	for _, id := range b.volets() {
		b.placer(id, position)
	}
	b.thermostat(15, modele.RegimeNormal)
	b.envois()
	return b
}

// Scene_0_PreparationChauffage, Scene_1_Reveil, Scene_2a, 2b, 2c, Scene_3 et
// Scene_4 : les huit cas de présence, mode et Été (E03-REQ-35 à 38, 42, 43, 46,
// 59). 15 °C : consigne non envoyée.
func TestScenesLuaUneJournee(t *testing.T) {
	for _, c := range []struct {
		presence, mode, ete   string
		reveil, journee, soir int
		matin, nuit           float64
	}{
		{"presents", "normal", "inactif", 10, 100, 0, 21, 19},
		{"presents", "normal", "actif", 10, 10, 10, 15, 19},
		{"presents", "vacances", "inactif", 0, 100, 0, 21, 19},
		{"presents", "vacances", "actif", 0, 10, 10, 15, 19},
		{"absents", "normal", "inactif", 0, 100, 0, 17, 17},
		{"absents", "normal", "actif", 0, 10, 10, 15, 17},
		{"absents", "vacances", "inactif", 0, 20, 0, 10, 10},
		{"absents", "vacances", "actif", 0, 10, 10, 15, 10},
	} {
		nom := c.presence + " " + c.mode + " " + c.ete
		b := maisonDeVolets(t, le(12, 22, 5, 0), c.presence, 0)
		b.regler(phases.CleMode, c.mode)
		b.regler(phases.CleEte, c.ete)
		b.thermostat(15, modele.RegimeNormal) // oublie le rejeu de la nuit
		b.jusqua(le(12, 22, 7, 1))
		if b.consigne() != c.matin {
			t.Fatalf("%s, Petit matin : %v", nom, b.consigne())
		}
		b.jusqua(le(12, 22, 7, 46))
		b.attendre(nom+", Réveil", b.chambres(), c.reveil)
		b.jusqua(le(12, 22, 10, 1))
		b.attendre(nom+", Journée", b.volets(), c.journee)
		b.jusqua(le(12, 22, 18, 0))
		b.attendre(nom+", Soirée", b.volets(), c.soir)
		b.jusqua(le(12, 22, 23, 1))
		if b.consigne() != c.nuit {
			t.Fatalf("%s, Nuit : %v", nom, b.consigne())
		}
	}
}

// Scene_1_Reveil.lua : un volet de chambre plus ouvert ne bouge pas.
func TestSceneReveilLuaSansRefermer(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 7, 30), "presents", 0)
	chambres := b.chambres()
	b.placer(chambres[1], 40)
	b.jusqua(le(12, 22, 7, 46))
	if e := b.envois(); len(e) != 1 || e[0].id != chambres[0] || e[0].valeur != 10 {
		t.Fatalf("envois : %+v", e)
	}
}

// Scene_3_Soiree.lua : aucun volet ne se rouvre (E03-REQ-42, AD-20).
func TestSceneSoireeLuaSansRouvrir(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 16, 0), "presents", 100)
	v := b.volets()
	b.placer(v[0], 0)
	b.placer(v[1], 50)
	b.maison.mu.Lock() // en course vers 0 %, puis position inconnue
	b.maison.etats[v[2]] = modele.Instantane{Etat: modele.Etat{modele.Position: 60}, Disponibilite: modele.Disponible,
		Mouvement: &modele.Mouvement{Cible: 0}}
	b.maison.etats[v[3]] = modele.Instantane{Disponibilite: modele.Disponible}
	b.maison.mu.Unlock()
	b.jusqua(le(12, 22, 18, 0))
	var vises []string
	for _, e := range b.envois() {
		if e.valeur != 0 {
			t.Fatalf("envoi : %+v", e)
		}
		vises = append(vises, e.id)
	}
	if slices.Contains(vises, v[0]) || slices.Contains(vises, v[2]) || !slices.Contains(vises, v[1]) || !slices.Contains(vises, v[3]) {
		t.Fatalf("volets commandés : %v", vises)
	}

	ete := maisonDeVolets(t, le(12, 22, 16, 0), "presents", 100)
	ete.regler(phases.CleEte, "actif")
	ete.placer(v[0], 5)
	ete.placer(v[1], 100)
	ete.jusqua(le(12, 22, 18, 0))
	if ete.position(v[0]) != 5 || ete.position(v[1]) != 10 {
		t.Fatalf("Été : %v, %v", ete.position(v[0]), ete.position(v[1]))
	}
}

// Device_Presence_Domicile.lua : seules les valeurs qui changent sont
// envoyées (E03-REQ-44, 58), et le journal le dit (E03-REQ-29).
func TestDevicePresenceDomicileLuaEnJournee(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 0)
	b.jusqua(le(12, 22, 12, 0))
	ferme := b.volets()[0]
	b.placer(ferme, 0)
	b.envois()
	lignesDuJour := len(b.lignes(chauffageDuJour))
	b.devient("absents")
	if e := b.envois(); len(e) != 1 || e[0].valeur != 17.0 {
		t.Fatalf("départ : %+v", e)
	}
	b.devient("presents")
	if e := b.envois(); len(e) != 1 || e[0].valeur != 21.0 || b.position(ferme) != 0 {
		t.Fatalf("retour : %+v", e)
	}
	l := b.lignes(chauffageDuJour)
	if len(l) != lignesDuJour+2 || l[0].Declencheur != "rejeu:presence" || l[0].Resultat != "succes" || l[0].Valeur != 1 {
		t.Fatalf("journal : %+v", l)
	}
	// Rejeu sans effet : les volets du jour n'ont aucune ligne de plus.
	if n := len(b.lignes("01a2a47b-1b6b-7e50-8a0e-a85b2d3b8d6b")); n != 1 {
		t.Fatalf("volets du jour : %d lignes", n)
	}
}

// Device_Presence_Domicile.lua : 19 °C au retour dès la Soirée.
func TestDevicePresenceDomicileLuaEnSoiree(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 0)
	b.jusqua(le(12, 22, 19, 0))
	b.envois()
	b.jusqua(le(12, 22, 20, 0))
	if e := b.envois(); len(e) != 0 || b.consigne() != 21.0 {
		t.Fatalf("sans départ : %+v", e)
	}
	b.devient("absents")
	if b.consigne() != 17.0 {
		t.Fatalf("départ : %v", b.consigne())
	}
	b.devient("presents")
	if b.consigne() != 19.0 {
		t.Fatalf("retour en Soirée : %v", b.consigne())
	}
	b.jusqua(le(12, 22, 23, 30))
	b.devient("absents")
	b.devient("presents")
	if b.consigne() != 19.0 {
		t.Fatalf("retour en Nuit : %v", b.consigne())
	}
}

// Device_Mode_Domicile.lua : Vacances et Été prennent effet tout de suite, dans
// les deux sens (E03-REQ-45).
func TestDeviceModeDomicileLua(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 0)
	b.jusqua(le(12, 22, 12, 0))
	b.regler(phases.CleEte, "actif")
	b.attendre("Été activé", b.volets(), 10)
	b.regler(phases.CleEte, "inactif")
	b.attendre("Été désactivé", b.volets(), 100)

	b.devient("absents")
	b.regler(phases.CleMode, "vacances")
	b.attendre("Vacances", b.volets(), 20)
	if b.consigne() != 10.0 {
		t.Fatalf("Vacances : %v", b.consigne())
	}
	b.regler(phases.CleMode, "normal")
	b.attendre("Normal", b.volets(), 100)
	if b.consigne() != 17.0 {
		t.Fatalf("Normal : %v", b.consigne())
	}
}

// Un retour en Normal qui fait commencer la Journée : une seule commande par
// volet (E03-REQ-45).
func TestRetourEnNormalQuiCommenceLaJournee(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 0)
	b.regler(phases.CleMode, "vacances")
	b.jusqua(le(12, 22, 9, 0))
	b.envois()
	b.regler(phases.CleMode, "normal")
	b.jusqua(le(12, 22, 9, 5))
	vus := map[string]int{}
	for _, e := range b.envois() {
		vus[e.id]++
	}
	for _, id := range b.volets() {
		if vus[id] != 1 {
			t.Fatalf("volet %s : %d commandes", id, vus[id])
		}
	}
}

// E03-REQ-26 : un réglage manuel tient jusqu'au scénario suivant.
func TestReglageManuelDesVoletsEtDeLaConsigne(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 0)
	b.jusqua(le(12, 22, 20, 0))
	b.thermostat(23, modele.RegimeNormal)
	b.jusqua(le(12, 22, 21, 0))
	b.placer(b.volets()[0], 70)
	b.envois()
	b.jusqua(le(12, 22, 22, 59))
	if e := b.envois(); len(e) != 0 || b.consigne() != 23.0 {
		t.Fatalf("entre deux phases : %+v", e)
	}
	b.jusqua(le(12, 23, 8, 0))
	b.attendre("avant la Journée", b.volets()[:1], 70)
}

// E03-REQ-60 : un chauffage arrêté hors du hub n'est pas relancé.
func TestThermostatArrete(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 22, 30), "presents", 0)
	b.thermostat(10, modele.RegimeArret)
	b.jusqua(le(12, 22, 23, 1))
	if e := b.envois(); len(e) != 0 {
		t.Fatalf("envois : %+v", e)
	}
	l := b.lignes(chauffageDuSoir)
	if len(l) != 1 || l[0].Resultat != "refus" || l[0].Motif != "thermostat_arrete" || l[0].Valeur != 0 {
		t.Fatalf("journal : %+v", l)
	}
	// Un rejeu refusé est noté lui aussi.
	b.devient("absents")
	if l := b.lignes(chauffageDuSoir); len(l) != 2 || l[0].Motif != "thermostat_arrete" {
		t.Fatalf("rejeu : %+v", l)
	}
}

// AD-16 et AD-22 : sans heure sûre aucun rejeu, rien n'est rattrapé et un
// redémarrage ne commande rien.
func TestVoletsSansRattrapage(t *testing.T) {
	b := maisonDeVolets(t, le(12, 22, 6, 0), "presents", 100)
	b.sure = false
	b.demarrer()
	b.devient("absents")
	b.regler(phases.CleEte, "actif")
	if e := b.envois(); len(e) != 0 {
		t.Fatalf("rejeu sans heure sûre : %+v", e)
	}

	arrete := maisonDeVolets(t, le(12, 22, 16, 0), "presents", 100)
	arrete.jusqua(le(12, 22, 16, 30))
	arrete.envois()
	arrete.heure = le(12, 22, 18, 0)
	arrete.demarrer()
	arrete.jusqua(le(12, 22, 18, 30))
	if e := arrete.envois(); len(e) != 0 {
		t.Fatalf("au redémarrage : %+v", e)
	}
	if l := arrete.lignes(voletsDuSoir); len(l) != 1 || l[0].Motif != "manque" {
		t.Fatalf("journal : %+v", l)
	}
}

// E03-REQ-61 : la valeur retenue suit la présence, le mode et l'Été.
func TestValeurRetenue(t *testing.T) {
	b := nouveauBanc(t, le(12, 22, 12, 0), "presents")
	retenue := func() any {
		for _, v := range b.moteur.Lister() {
			if v.Alias == "volets-du-jour" {
				return v.Actions[0].ValeurRetenue
			}
		}
		return nil
	}
	if v := retenue(); v != 100 {
		t.Fatalf("présents : %v", v)
	}
	b.devient("absents")
	b.regler(phases.CleMode, "vacances")
	if v := retenue(); v != 20 {
		t.Fatalf("vacances, absents : %v", v)
	}
	for _, v := range b.moteur.Lister() {
		if v.Alias == "volets-du-reveil" && v.Actions[0].ValeurRetenue != nil {
			t.Fatal("conditions fausses : une valeur retenue")
		}
	}
	for _, s := range b.cfg.Scenarios {
		for _, a := range s.Actions {
			if a.ValeurRetenue != nil {
				t.Fatal("la configuration a été modifiée")
			}
		}
	}
}
