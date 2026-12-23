package integration

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Groupes de tests/config/ (story 1.2), repris de Groupes_Lampes.lua.
const (
	groupeSalon  = "01a29a9a-0001-7000-8000-000000000001"
	groupeToutes = "01a29a9a-0002-7000-8000-000000000002"
)

const commandesToutes = "/api/v1/groupes/" + groupeToutes + "/commandes"

func commanderGroupe(t *testing.T, capacite string, valeur any) reponse {
	t.Helper()
	return appeler(t, "POST", commandesToutes, map[string]any{"capacite": capacite, "valeur": valeur}, jetonOK)
}

// membres prêts : le groupe n'a aucun indisponible.
func attendreGroupeDisponible(t *testing.T) {
	t.Helper()
	g := appeler(t, "GET", "/api/v1/groupes/"+groupeToutes, nil, jetonOK).json(t)
	for _, id := range g["equipementIds"].([]any) {
		attendreDispo(t, id.(string), "disponible")
	}
}

func resultats(t *testing.T, r reponse) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, v := range r.json(t)["resultats"].([]any) {
		m := v.(map[string]any)
		out[m["equipementId"].(string)] = m
	}
	return out
}

// E01-REQ-12, INV-6 : « Toutes les lumières » contient « Lumières du salon » ;
// chaque lumière est éteinte, avec 1 + 3 lignes de journal.
func TestCommandeDeGroupe(t *testing.T) {
	attendreGroupeDisponible(t)
	for _, valeur := range []bool{true, false} {
		r := commanderGroupe(t, "marche", valeur)
		if r.statut != 200 {
			t.Fatalf("%d %s", r.statut, r.corps)
		}
		res, commandeID := resultats(t, r), r.json(t)["commandeId"]
		if len(res) != 3 {
			t.Fatalf("3 lumières attendues : %s", r.corps)
		}
		for id := range res {
			attendreEtat(t, id, "marche", valeur, time.Second)
		}
		l := appeler(t, "GET", "/api/v1/journal?limite=4", nil, jetonOK).json(t)["entrees"].([]any)
		groupe := l[0].(map[string]any)
		if groupe["action"] != "commande_groupe" || groupe["groupeId"] != groupeToutes || groupe["resultat"] != "succes" || groupe["commandeId"] != commandeID {
			t.Fatalf("ligne du groupe %v", groupe)
		}
		for _, v := range l[1:] {
			m := v.(map[string]any)
			if m["action"] != "commande" || m["commandeId"] != commandeID || res[m["equipementId"].(string)] == nil {
				t.Fatalf("ligne de membre %v", m)
			}
		}
	}
}

// Niveau : les lumières variables le prennent, le plafonnier s'allume.
func TestNiveauDeGroupe(t *testing.T) {
	attendreGroupeDisponible(t)
	if r := commanderGroupe(t, "niveau", 40); r.statut != 200 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreEtat(t, lumiereSalon, "niveau", 40.0, time.Second)
	attendreEtat(t, plafonnier, "marche", true, time.Second)
	if r := commanderGroupe(t, "niveau", 0); r.statut != 200 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	attendreEtat(t, plafonnier, "marche", false, time.Second)
}

// E01-REQ-14 : une lumière allumée seule met le groupe à jour sans commander
// les autres (Devices_Lampes_Groupe.lua).
func TestEtatDeGroupe(t *testing.T) {
	attendreGroupeDisponible(t)
	commanderGroupe(t, "marche", false)
	publiees := ecouterSet(t)
	if r := commander(t, lumiereSalon, "marche", true); r.statut != 200 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	groupes := appeler(t, "GET", "/api/v1/groupes", nil, jetonOK).json(t)["groupes"].([]any)
	lumieres := 0
	for _, v := range groupes {
		if id := v.(map[string]any)["id"]; id != groupeSalon && id != groupeToutes {
			continue
		}
		lumieres++
		etat := v.(map[string]any)["etat"].(map[string]any)["marche"].(map[string]any)
		if etat["valeur"] != true || etat["mixte"] != true {
			t.Fatalf("état %v", v)
		}
	}
	if lumieres != 2 {
		t.Fatalf("2 groupes de lumières attendus : %v", groupes)
	}
	if p := publiees(); len(p) != 1 {
		t.Fatalf("une seule commande attendue : %v", p)
	}
	commander(t, lumiereSalon, "marche", false)
}

func couper(t *testing.T, id, adresse string) {
	t.Helper()
	piloterSimulateur(t, adresse, map[string]any{"disponible": false})
	t.Cleanup(func() {
		piloterSimulateur(t, adresse, map[string]any{"disponible": true})
		attendreDispo(t, id, "disponible")
	})
	attendreDispo(t, id, "injoignable")
}

// E01-REQ-15 : une lumière coupée, les autres sont commandées et elle est listée.
func TestMembreEnEchec(t *testing.T) {
	attendreGroupeDisponible(t)
	commanderGroupe(t, "marche", false)
	couper(t, lumiereSalon, "sim_lumiere_salon")
	r := commanderGroupe(t, "marche", true)
	if r.statut != 207 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	for id, m := range resultats(t, r) {
		if id == lumiereSalon {
			if m["resultat"] != "echec" || m["motif"] != "injoignable" {
				t.Fatalf("%v", m)
			}
			continue
		}
		attendreEtat(t, id, "marche", true, time.Second)
	}
	if e := derniereEntree(t); e["resultat"] != "echec" || e["motif"] != "membres_en_echec" {
		t.Fatalf("journal %v", e)
	}
}

// E01-REQ-15, AD-20 : un membre muet est signalé sans retarder les autres.
func TestMembreMuet(t *testing.T) {
	attendreGroupeDisponible(t)
	piloterSimulateur(t, "sim_lumiere_salon", map[string]any{"delaiMs": 2600})
	t.Cleanup(func() {
		time.Sleep(800 * time.Millisecond) // réponse tardive passée avant les tests suivants
		piloterSimulateur(t, "sim_lumiere_salon", map[string]any{"delaiMs": 0})
	})
	time.Sleep(100 * time.Millisecond)
	debut := time.Now()
	r := commanderGroupe(t, "marche", true)
	if r.statut != 207 || time.Since(debut) > 2500*time.Millisecond {
		t.Fatalf("%d en %v : %s", r.statut, time.Since(debut), r.corps)
	}
	for id, m := range resultats(t, r) {
		if (id == lumiereSalon) != (m["motif"] == "sans_accuse") {
			t.Fatalf("%v", m)
		}
	}
}

// E01-REQ-15, AD-21 : une lumière murale coupée au mur est signalée sans échec.
func TestLumiereCoupeeAuMur(t *testing.T) {
	attendreGroupeDisponible(t)
	couper(t, plafonnier, "sim_plafonnier_chambre")
	r := commanderGroupe(t, "marche", false)
	if m := resultats(t, r)[plafonnier]; r.statut != 200 || m["resultat"] != "refus" || m["motif"] != "coupee_au_mur" {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
}

// INV-6 : un refus avant l'envoi donne une ligne de groupe, sans commandeId.
func TestCommandeDeGroupeRefusee(t *testing.T) {
	inconnu := "01a29a9a-ffff-7000-8000-000000000000"
	for _, c := range []struct {
		chemin, motif string
		corps         any
		statut        int
	}{
		{"/api/v1/groupes/" + inconnu + "/commandes", "introuvable", map[string]any{"capacite": "marche", "valeur": true}, 404},
		{commandesToutes, "requete_invalide", map[string]any{"capacite": "marche"}, 400},
		{commandesToutes, "corps_trop_grand", map[string]any{"capacite": "marche", "valeur": strings.Repeat("x", 5000)}, 413},
		{commandesToutes, "capacite_absente", map[string]any{"capacite": "ouvert", "valeur": true}, 422},
		{commandesToutes, "valeur_invalide", map[string]any{"capacite": "niveau", "valeur": 101}, 422},
	} {
		r := appeler(t, "POST", c.chemin, c.corps, jetonOK)
		e := derniereEntree(t)
		if r.statut != c.statut || r.json(t)["motif"] != c.motif || e["action"] != "commande_groupe" || e["motif"] != c.motif || e["commandeId"] != nil {
			t.Errorf("%s : %d %s, journal %v", c.motif, r.statut, r.corps, e)
		}
	}
	if r := appeler(t, "GET", "/api/v1/groupes/"+inconnu, nil, jetonOK); r.statut != 404 {
		t.Fatalf("%d", r.statut)
	}
	if r := appeler(t, "POST", commandesToutes, map[string]any{}, ""); r.statut != http.StatusUnauthorized {
		t.Fatalf("%d", r.statut)
	}
}

// piloteLent attend qu'on le libère ; il note si son contexte a été annulé.
type piloteLent struct {
	piloteTemoin
	libre   chan struct{}
	annulee chan error
}

func (p *piloteLent) Commander(ctx context.Context, _ string, c modele.Capacite, v any) (modele.Etat, error) {
	p.recues <- c
	<-p.libre
	p.annulee <- ctx.Err()
	return modele.Etat{c: v}, nil
}

// INV-1, AD-20 : le client parti, la commande de groupe va à son terme.
func TestGroupeClientParti(t *testing.T) {
	p := &piloteLent{piloteTemoin{recues: make(chan modele.Capacite, 3)}, make(chan struct{}), make(chan error, 3)}
	ts, jl := hubIsole(t, p, "")
	ctx, abandonner := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "POST", ts.URL+commandesToutes, strings.NewReader(`{"capacite":"marche","valeur":true}`))
	req.Header.Set("Authorization", "Bearer "+jetonOK)
	fini := make(chan struct{})
	go func() {
		defer close(fini)
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
		}
	}()
	for range 3 {
		<-p.recues
	}
	abandonner()
	<-fini
	time.Sleep(100 * time.Millisecond) // le serveur voit le départ du client
	close(p.libre)
	for range 3 {
		if err := <-p.annulee; err != nil {
			t.Fatalf("commande annulée : %v", err)
		}
	}
	for fin := time.Now().Add(3 * time.Second); time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		if l := jl.Dernieres(10); len(l) == 4 {
			return
		}
	}
	t.Fatal("lignes absentes du journal")
}

// AD-14 : journal impossible à écrire, rien n'est envoyé au groupe.
func TestGroupeJournalIndisponible(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	p := &piloteTemoin{recues: make(chan modele.Capacite, 5)}
	ts, _ := hubIsole(t, p, chemin)
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(chemin, 0o700); err != nil {
		t.Fatal(err)
	}
	r, _, _ := envoyer(t, ts.URL, "POST", commandesToutes, `{"capacite":"marche","valeur":true}`, jetonOK)
	if r.statut != 503 || len(p.recues) != 0 {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
}
