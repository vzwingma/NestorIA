package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/vzwingma/nestoria/hub/internal/jeton"
)

// E01-REQ-01 : les pièces déclarées sont servies.
func TestListerPieces(t *testing.T) {
	r := appeler(t, "GET", "/api/v1/pieces", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	if p := r.json(t)["pieces"].([]any); len(p) != 2 {
		t.Fatalf("2 pièces attendues : %v", p)
	}
}

// E01-REQ-01, E01-REQ-03, E01-REQ-04 : les 4 équipements avec pièce, type,
// capacités communes et disponibilité.
func TestListerEquipements(t *testing.T) {
	attendreDispo(t, "lumiere-salon", "disponible")
	r := appeler(t, "GET", "/api/v1/equipements", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	eqs := r.json(t)["equipements"].([]any)
	if len(eqs) != 4 {
		t.Fatalf("4 équipements attendus, obtenu %d", len(eqs))
	}
	attendu := map[string]string{"lumiere-salon": "marche,niveau", "prise-salon": "marche", "climat-chambre": "temperature,humidite", "fenetre-chambre": "ouverture"}
	for _, x := range eqs {
		e := x.(map[string]any)
		var caps []string
		for _, c := range e["capacites"].([]any) {
			caps = append(caps, c.(string))
		}
		if strings.Join(caps, ",") != attendu[e["id"].(string)] {
			t.Errorf("%s : capacités %v", e["id"], caps)
		}
	}
}

func TestLireEquipement(t *testing.T) {
	attendreDispo(t, "climat-chambre", "disponible")
	r := appeler(t, "GET", "/api/v1/equipements/climat-chambre", nil, jetonOK)
	e := r.json(t)
	etat := e["etat"].(map[string]any)
	if e["piece"] != "chambre" || etat["temperature"] == nil || etat["humidite"] == nil {
		t.Fatalf("équipement %v", e)
	}
	if _, ok := etat["pressure"]; ok {
		t.Fatal("la pression ne doit pas apparaître")
	}
	if r := appeler(t, "GET", "/api/v1/equipements/inconnu", nil, jetonOK); r.statut != 404 {
		t.Fatalf("équipement inconnu : statut %d", r.statut)
	}
}

func commander(t *testing.T, id, capacite string, valeur any) reponse {
	t.Helper()
	return appeler(t, "POST", "/api/v1/equipements/"+id+"/commandes", map[string]any{"capacite": capacite, "valeur": valeur}, jetonOK)
}

// E01-REQ-05, E01-REQ-09 : allumer la lumière simulée renvoie l'état confirmé et le délai.
func TestAllumerLumiere(t *testing.T) {
	attendreDispo(t, "lumiere-salon", "disponible")
	for _, c := range []struct {
		capacite string
		valeur   any
		cle      string
	}{{"marche", true, "marche"}, {"niveau", 40, "niveau"}, {"marche", false, "marche"}} {
		r := commander(t, "lumiere-salon", c.capacite, c.valeur)
		if r.statut != 200 {
			t.Fatalf("%s=%v : statut %d %s", c.capacite, c.valeur, r.statut, r.corps)
		}
		m := r.json(t)
		etat := m["equipement"].(map[string]any)["etat"].(map[string]any)
		got := etat[c.cle]
		if f, ok := got.(float64); ok {
			got = int(f)
		}
		if got != c.valeur {
			t.Fatalf("%s confirmé à %v, attendu %v", c.cle, got, c.valeur)
		}
		if d := m["delaiMs"].(float64); d <= 0 || d > 2000 {
			t.Fatalf("délai %v ms", d)
		}
	}
	r := commander(t, "prise-salon", "marche", true)
	if r.statut != 200 || r.json(t)["equipement"].(map[string]any)["etat"].(map[string]any)["marche"] != true {
		t.Fatalf("prise : %d %s", r.statut, r.corps)
	}
}

// E01-REQ-06 : capacité absente, sans message vers l'équipement.
func TestCapaciteAbsente(t *testing.T) {
	recus := ecouterSet(t)
	for _, c := range []struct {
		id, capacite string
		valeur       any
	}{{"lumiere-salon", "consigne", 20}, {"climat-chambre", "temperature", 20}, {"prise-salon", "niveau", 50}} {
		r := commander(t, c.id, c.capacite, c.valeur)
		if r.statut != 422 || r.json(t)["motif"] != "capacite_absente" {
			t.Fatalf("%s/%s : %d %s", c.id, c.capacite, r.statut, r.corps)
		}
	}
	if m := recus(); len(m) != 0 {
		t.Fatalf("aucune commande ne doit partir : %v", m)
	}
}

func TestValeurEtRequeteInvalides(t *testing.T) {
	if r := commander(t, "lumiere-salon", "niveau", 150); r.statut != 422 || r.json(t)["motif"] != "valeur_invalide" {
		t.Fatalf("niveau 150 : %d %s", r.statut, r.corps)
	}
	if r := commander(t, "lumiere-salon", "couleur", "rouge"); r.statut != 400 {
		t.Fatalf("capacité inconnue : %d", r.statut)
	}
	if r := appeler(t, "POST", "/api/v1/equipements/lumiere-salon/commandes", map[string]any{"capacite": "marche"}, jetonOK); r.statut != 400 {
		t.Fatalf("valeur absente : %d", r.statut)
	}
	if r := commander(t, "inconnu", "marche", true); r.statut != 404 {
		t.Fatalf("équipement inconnu : %d", r.statut)
	}
}

// E01-REQ-06 : équipement simulé coupé, refus « injoignable ».
func TestEquipementInjoignable(t *testing.T) {
	piloterSimulateur(t, "sim_prise_salon", map[string]any{"disponible": false})
	t.Cleanup(func() {
		piloterSimulateur(t, "sim_prise_salon", map[string]any{"disponible": true})
		attendreDispo(t, "prise-salon", "disponible")
	})
	attendreDispo(t, "prise-salon", "injoignable")
	r := commander(t, "prise-salon", "marche", true)
	if r.statut != 503 || r.json(t)["motif"] != "injoignable" {
		t.Fatalf("statut %d %s", r.statut, r.corps)
	}
}

// E01-REQ-10 : un changement publié par un capteur simulé remonte au hub.
func TestCapteurOuverture(t *testing.T) {
	piloterSimulateur(t, "sim_fenetre_chambre", map[string]any{"etat": map[string]any{"contact": false}})
	t.Cleanup(func() {
		piloterSimulateur(t, "sim_fenetre_chambre", map[string]any{"etat": map[string]any{"contact": true}})
	})
	fin := time.Now().Add(3 * time.Second)
	for time.Now().Before(fin) {
		e := appeler(t, "GET", "/api/v1/equipements/fenetre-chambre", nil, jetonOK).json(t)
		if e["etat"].(map[string]any)["ouverture"] == true {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("fenêtre ouverte non vue par le hub")
}

func signer(t *testing.T, m jwt.SigningMethod, cle any, kid string, modif func(*jeton.Revendications)) string {
	t.Helper()
	now := time.Now()
	rev := jeton.Revendications{Type: jeton.TypeAppareil, Role: jeton.RoleAdmin, Appareil: "pirate", Generation: 1,
		RegisteredClaims: jwt.RegisteredClaims{Issuer: emetteur.HubID, Subject: "pirate",
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}
	if modif != nil {
		modif(&rev)
	}
	tok := jwt.NewWithClaims(m, rev)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(cle)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// E01-REQ-07, INV-3 : sans jeton valide, 401 sur chaque route, aucune commande émise.
func TestRequeteSansIdentite(t *testing.T) {
	kid := emetteur.Cle.KID
	jetons := map[string]string{
		"sans jeton":  "",
		"expiré":      signer(t, jwt.SigningMethodEdDSA, emetteur.Cle.Privee, kid, func(r *jeton.Revendications) { r.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute)) }),
		"kid inconnu": signer(t, jwt.SigningMethodEdDSA, emetteur.Cle.Privee, "inconnu", nil),
		"alg none":    signer(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, kid, nil),
		"HS256":       signer(t, jwt.SigningMethodHS256, []byte(emetteur.Cle.Publique), kid, nil),
	}
	routes := []struct{ methode, chemin string }{
		{"GET", "/api/v1/pieces"}, {"GET", "/api/v1/equipements"}, {"GET", "/api/v1/equipements/lumiere-salon"},
		{"POST", "/api/v1/equipements/lumiere-salon/commandes"}, {"GET", "/api/v1/journal"}, {"GET", "/api/v1/openapi.yaml"},
	}
	recus := ecouterSet(t)
	for nom, j := range jetons {
		for _, rt := range routes {
			var corps any
			if rt.methode == "POST" {
				corps = map[string]any{"capacite": "marche", "valeur": true}
			}
			r := appeler(t, rt.methode, rt.chemin, corps, j)
			if r.statut != 401 || !strings.HasPrefix(r.entete.Get("WWW-Authenticate"), "Bearer") {
				t.Errorf("%s, %s %s : statut %d", nom, rt.methode, rt.chemin, r.statut)
			}
		}
	}
	if m := recus(); len(m) != 0 {
		t.Fatalf("aucune commande ne doit partir sans identité : %v", m)
	}
	// Refus journalisé.
	entrees := appeler(t, "GET", "/api/v1/journal?limite=500", nil, jetonOK).json(t)["entrees"].([]any)
	trouve := false
	for _, x := range entrees {
		e := x.(map[string]any)
		if e["type"] == "securite" && e["resultat"] == "refus" && strings.Contains(e["action"].(string), "/commandes") {
			trouve = true
		}
	}
	if !trouve {
		t.Fatal("refus d'identité absent du journal")
	}
}

// E01-REQ-08, INV-6 : une commande acceptée et une refusée donnent 2 entrées complètes.
func TestJournalDesCommandes(t *testing.T) {
	attendreDispo(t, "lumiere-salon", "disponible")
	if r := commander(t, "lumiere-salon", "marche", true); r.statut != 200 {
		t.Fatalf("commande : %d", r.statut)
	}
	if r := commander(t, "lumiere-salon", "consigne", 19); r.statut != 422 {
		t.Fatalf("refus : %d", r.statut)
	}
	r := appeler(t, "GET", "/api/v1/journal?limite=2", nil, jetonOK)
	entrees := r.json(t)["entrees"].([]any)
	if len(entrees) != 2 {
		t.Fatalf("2 entrées attendues : %v", entrees)
	}
	refus, succes := entrees[0].(map[string]any), entrees[1].(map[string]any)
	for _, e := range []map[string]any{refus, succes} {
		auteur := e["auteur"].(map[string]any)
		origine := e["origine"].(map[string]any)
		if e["heure"] == "" || auteur["sujet"] != "admin-test" || auteur["role"] != "admin" ||
			origine["canal"] != "locale" || origine["appareil"] != "tests-integration" || e["nature"] != "humain" {
			t.Errorf("entrée incomplète : %v", e)
		}
	}
	if succes["resultat"] != "succes" || succes["delaiMs"] == nil || succes["capacite"] != "marche" {
		t.Errorf("succès : %v", succes)
	}
	if refus["resultat"] != "refus" || refus["motif"] != "capacite_absente" {
		t.Errorf("refus : %v", refus)
	}
	if r := appeler(t, "GET", "/api/v1/journal?limite=0", nil, jetonOK); r.statut != 400 {
		t.Fatalf("limite 0 : %d", r.statut)
	}
}

// E01-REQ-44 : le document OpenAPI est publié par le hub.
func TestOpenAPIPublie(t *testing.T) {
	r := appeler(t, "GET", "/api/v1/openapi.yaml", nil, jetonOK)
	if r.statut != 200 || !strings.HasPrefix(string(r.corps), "openapi: 3.") {
		t.Fatalf("statut %d", r.statut)
	}
}
