package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// Identifiants de tests/config/ (UUID immuables, docs/hub/modele-donnees.md).
const (
	salon         = "01a28e1d-9f65-79de-990e-9a89139f2dbb"
	chambre       = "01a28e1d-9f68-793a-8213-af5fbae01a7c"
	lumiereSalon  = "01a28e1d-9f6a-7b74-b2cd-02d7616c5602"
	priseSalon    = "01a28e1d-9f6c-7d51-97db-840de01d761f"
	plafonnier    = "01a28e1d-9f72-7aa7-8de4-5fcfa35e9aaa"
	lampeLecture  = "01a2a300-0010-7000-8000-000000000010"
	climatChambre = "01a28e1d-9f6e-7649-a1cf-fb8613b9df11"
	fenetre       = "01a28e1d-9f70-783d-b9af-ab2a44c4abb2"
	inconnu       = "01a28e1d-0000-7000-8000-000000000000"
)

// capacitesAttendues : capacités de chaque équipement de tests/config/. Les
// passerelles transitoires y ajoutent les leurs dans leur init().
var capacitesAttendues = map[string]string{lumiereSalon: "marche,niveau", priseSalon: "marche", plafonnier: "marche", lampeLecture: "marche,niveau", veilleuse: "marche", boutonChambre: "", climatChambre: "temperature,humidite", fenetre: "ouvert"}

// E01-REQ-01, E01-REQ-51 : les pièces déclarées sont servies, chacune avec
// la mesure de son capteur climat (simulé Zigbee2MQTT dans la chambre).
func TestListerPieces(t *testing.T) {
	attendreDispo(t, climatChambre, "disponible")
	attendreMesureMQTT(t)
	r := appeler(t, "GET", "/api/v1/pieces", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	p := r.json(t)["pieces"].([]any)
	if len(p) != 2 {
		t.Fatalf("2 pièces attendues : %v", p)
	}
	if m := mesuresParPiece(p)[chambre]; m == nil || m["equipementId"] != climatChambre || m["temperature"] == nil || m["humidite"] == nil {
		t.Fatalf("mesure de la chambre : %v", m)
	}
}

func attendreMesureMQTT(t *testing.T) {
	t.Helper()
	for fin := time.Now().Add(5 * time.Second); time.Now().Before(fin); time.Sleep(50 * time.Millisecond) {
		r := appeler(t, "GET", "/api/v1/equipements/"+climatChambre, nil, jetonOK)
		etat, _ := r.json(t)["etat"].(map[string]any)
		if etat["temperature"] != nil && etat["humidite"] != nil {
			return
		}
	}
	t.Fatal("mesure MQTT de la chambre absente")
}

// mesuresParPiece : champ mesure de chaque pièce de GET /pieces, par id.
func mesuresParPiece(pieces []any) map[string]map[string]any {
	mesures := map[string]map[string]any{}
	for _, x := range pieces {
		piece := x.(map[string]any)
		m, _ := piece["mesure"].(map[string]any)
		mesures[piece["id"].(string)] = m
	}
	return mesures
}

// E01-REQ-01, E01-REQ-03, E01-REQ-04 : tous les équipements déclarés avec
// pièce, type, capacités communes et disponibilité, quel que soit le protocole.
func TestListerEquipements(t *testing.T) {
	attendreDispo(t, lumiereSalon, "disponible")
	r := appeler(t, "GET", "/api/v1/equipements", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	eqs := r.json(t)["equipements"].([]any)
	if len(eqs) != len(capacitesAttendues) {
		t.Fatalf("%d équipements attendus, obtenu %d", len(capacitesAttendues), len(eqs))
	}
	vus := map[string]bool{}
	for _, x := range eqs {
		e := x.(map[string]any)
		id := e["id"].(string)
		attendu, connu := capacitesAttendues[id]
		if !connu || vus[id] {
			t.Errorf("UUID inattendu ou en double : %s", id)
		}
		vus[id] = true
		var caps []string
		for _, c := range e["capacites"].([]any) {
			caps = append(caps, c.(string))
		}
		if strings.Join(caps, ",") != attendu {
			t.Errorf("%s : capacités %v", id, caps)
		}
	}
	for id := range capacitesAttendues {
		if !vus[id] {
			t.Errorf("UUID absent : %s", id)
		}
	}
	// Filtre par pièce.
	r = appeler(t, "GET", "/api/v1/equipements?pieceId="+chambre, nil, jetonOK)
	if n := len(r.json(t)["equipements"].([]any)); r.statut != 200 || n != 7 {
		t.Fatalf("chambre : statut %d, %d équipements", r.statut, n)
	}
	if r := appeler(t, "GET", "/api/v1/equipements?pieceId=chambre", nil, jetonOK); r.statut != 400 {
		t.Fatalf("pieceId non UUID : statut %d", r.statut)
	}
}

func TestLireEquipement(t *testing.T) {
	attendreDispo(t, climatChambre, "disponible")
	attendreMesureMQTT(t)
	r := appeler(t, "GET", "/api/v1/equipements/"+climatChambre, nil, jetonOK)
	e := r.json(t)
	etat := e["etat"].(map[string]any)
	if e["pieceId"] != chambre || e["alias"] != "climat-chambre" || e["misAJour"] == nil || etat["temperature"] == nil || etat["humidite"] == nil {
		t.Fatalf("équipement %v", e)
	}
	if _, ok := etat["pressure"]; ok {
		t.Fatal("la pression ne doit pas apparaître")
	}
	if r := appeler(t, "GET", "/api/v1/equipements/"+inconnu, nil, jetonOK); r.statut != 404 {
		t.Fatalf("équipement inconnu : statut %d", r.statut)
	}
}

func commander(t *testing.T, id, capacite string, valeur any) reponse {
	t.Helper()
	return appeler(t, "POST", "/api/v1/equipements/"+id+"/commandes", map[string]any{"capacite": capacite, "valeur": valeur}, jetonOK)
}

func etatDe(t *testing.T, r reponse) map[string]any {
	t.Helper()
	if r.statut != 200 {
		t.Fatalf("statut %d %s", r.statut, r.corps)
	}
	return r.json(t)["equipement"].(map[string]any)["etat"].(map[string]any)
}

// E01-REQ-05, E01-REQ-09 : allumer la lumière simulée renvoie l'état confirmé et le délai.
func TestAllumerLumiere(t *testing.T) {
	attendreDispo(t, lumiereSalon, "disponible")
	for _, c := range []struct {
		capacite string
		valeur   any
	}{{"marche", true}, {"niveau", 40}, {"marche", false}} {
		r := commander(t, lumiereSalon, c.capacite, c.valeur)
		got := etatDe(t, r)[c.capacite]
		if f, ok := got.(float64); ok {
			got = int(f)
		}
		if got != c.valeur {
			t.Fatalf("%s confirmé à %v, attendu %v", c.capacite, got, c.valeur)
		}
		if d := r.json(t)["delaiMs"].(float64); d <= 0 || d > 2000 {
			t.Fatalf("délai %v ms", d)
		}
	}
	for _, id := range []string{priseSalon, plafonnier} {
		if etatDe(t, commander(t, id, "marche", true))["marche"] != true {
			t.Fatalf("%s non allumé", id)
		}
		if etatDe(t, commander(t, id, "marche", false))["marche"] != false {
			t.Fatalf("%s non éteint", id)
		}
	}
}

// Règle de l'état binaire et du niveau mémorisé (docs/hub/modele-donnees.md,
// getLevelFromState de global_data.lua) : éteindre garde le niveau, allumer y
// revient, un niveau 0 éteint.
func TestNiveauMemorise(t *testing.T) {
	attendreDispo(t, lumiereSalon, "disponible")
	etatDe(t, commander(t, lumiereSalon, "niveau", 35))
	e := etatDe(t, commander(t, lumiereSalon, "marche", false))
	if e["marche"] != false || e["niveau"] != 35.0 {
		t.Fatalf("éteinte : %v, niveau 35 attendu en mémoire", e)
	}
	e = etatDe(t, commander(t, lumiereSalon, "marche", true))
	if e["marche"] != true || e["niveau"] != 35.0 {
		t.Fatalf("rallumée : %v, retour à 35 attendu", e)
	}
	e = etatDe(t, commander(t, lumiereSalon, "niveau", 0))
	if e["marche"] != false || e["niveau"] != 35.0 {
		t.Fatalf("niveau 0 : %v, éteinte avec 35 en mémoire attendu", e)
	}
}

// Décision 9 : une nouvelle commande remplace celle qui attend encore son accusé.
func TestCommandeRemplacee(t *testing.T) {
	attendreDispo(t, lumiereSalon, "disponible")
	piloterSimulateur(t, "sim_lumiere_salon", map[string]any{"delaiMs": 400})
	t.Cleanup(func() { piloterSimulateur(t, "sim_lumiere_salon", map[string]any{"delaiMs": 0}) })
	time.Sleep(100 * time.Millisecond)
	premiere := make(chan reponse, 1)
	go func() { premiere <- commander(t, lumiereSalon, "niveau", 20) }()
	time.Sleep(100 * time.Millisecond)
	seconde := commander(t, lumiereSalon, "niveau", 80)
	r := <-premiere
	if r.statut != 409 || r.json(t)["motif"] != "remplacee" {
		t.Fatalf("première commande : %d %s", r.statut, r.corps)
	}
	if etatDe(t, seconde)["niveau"] != 80.0 {
		t.Fatalf("seconde commande : %s", seconde.corps)
	}
}

// E01-REQ-06 : capacité absente, sans message vers l'équipement.
func TestCapaciteAbsente(t *testing.T) {
	recus := ecouterSet(t)
	for _, c := range []struct {
		id, capacite string
		valeur       any
	}{{lumiereSalon, "consigne", 20}, {climatChambre, "temperature", 20}, {priseSalon, "niveau", 50}, {plafonnier, "niveau", 50}, {fenetre, "ouvert", true}} {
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
	if r := commander(t, lumiereSalon, "niveau", 150); r.statut != 422 || r.json(t)["motif"] != "valeur_invalide" {
		t.Fatalf("niveau 150 : %d %s", r.statut, r.corps)
	}
	if r := commander(t, lumiereSalon, "couleur", "rouge"); r.statut != 400 {
		t.Fatalf("capacité inconnue : %d", r.statut)
	}
	if r := appeler(t, "POST", "/api/v1/equipements/"+lumiereSalon+"/commandes", map[string]any{"capacite": "marche"}, jetonOK); r.statut != 400 {
		t.Fatalf("valeur absente : %d", r.statut)
	}
	if r := commander(t, inconnu, "marche", true); r.statut != 404 {
		t.Fatalf("équipement inconnu : %d", r.statut)
	}
}

// E01-REQ-06 : équipement simulé coupé, refus « injoignable ».
func TestEquipementInjoignable(t *testing.T) {
	piloterSimulateur(t, "sim_prise_salon", map[string]any{"disponible": false})
	t.Cleanup(func() {
		piloterSimulateur(t, "sim_prise_salon", map[string]any{"disponible": true})
		attendreDispo(t, priseSalon, "disponible")
	})
	attendreDispo(t, priseSalon, "injoignable")
	r := commander(t, priseSalon, "marche", true)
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
		e := appeler(t, "GET", "/api/v1/equipements/"+fenetre, nil, jetonOK).json(t)
		if e["etat"].(map[string]any)["ouvert"] == true {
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
		{"GET", "/api/v1/pieces"}, {"GET", "/api/v1/equipements"}, {"GET", "/api/v1/equipements/" + lumiereSalon},
		{"GET", "/api/v1/equipements/hors-inventaire"},
		{"POST", "/api/v1/equipements/" + lumiereSalon + "/commandes"}, {"GET", "/api/v1/configuration"},
		{"GET", "/api/v1/journal"}, {"GET", "/api/v1/openapi.yaml"},
		{"GET", "/api/v1/statuts"}, {"PUT", "/api/v1/statuts/mode"}, {"PUT", "/api/v1/statuts/ete"},
		{"GET", "/api/v1/configuration/jours-feries"},
	}
	recus := ecouterSet(t)
	for nom, j := range jetons {
		for _, rt := range routes {
			var corps any
			if rt.methode != "GET" {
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
	attendreDispo(t, lumiereSalon, "disponible")
	if r := commander(t, lumiereSalon, "marche", true); r.statut != 200 {
		t.Fatalf("commande : %d", r.statut)
	}
	if r := commander(t, lumiereSalon, "consigne", 19); r.statut != 422 {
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
	if succes["resultat"] != "succes" || succes["delaiMs"] == nil || succes["capacite"] != "marche" || succes["equipementId"] != lumiereSalon {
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

// Écran technique : la configuration en service est servie telle quelle, en lecture seule.
func TestLireConfiguration(t *testing.T) {
	r := appeler(t, "GET", "/api/v1/configuration", nil, jetonOK)
	if r.statut != 200 {
		t.Fatalf("statut %d", r.statut)
	}
	m := r.json(t)
	fichiers := m["fichiers"].([]any)
	if len(fichiers) != 7 || len(m["empreinte"].(string)) != 64 {
		t.Fatalf("configuration %v", m)
	}
	eqs := fichiers[1].(map[string]any)
	if eqs["nom"] != "equipements.yaml" || !strings.Contains(eqs["contenu"].(string), lumiereSalon) {
		t.Fatalf("equipements.yaml : %v", eqs)
	}
}
