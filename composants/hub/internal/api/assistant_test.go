package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/notifications"
)

// telephones : les annonces reçues par un téléphone de chaque personne.
type telephones struct {
	api.Notifications
	mu     sync.Mutex
	muets  bool
	recues map[string][]notifications.Annonce
}

func (p *telephones) Annoncer(_ context.Context, a notifications.Annonce) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, sujet := range []string{"sujet-cognito", "sujet-utilisateur"} {
		if !p.muets && a.Pour(sujet) {
			p.recues[sujet] = append(p.recues[sujet], a)
			n++
		}
	}
	return n
}

func (p *telephones) de(sujet string) []notifications.Annonce {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.recues[sujet])
}

func (p *telephones) code(sujet string) string {
	for _, a := range slices.Backward(p.de(sujet)) {
		if c, ok := strings.CutPrefix(a.Titre, "Code "); ok && a.Sonore {
			return c
		}
	}
	return ""
}

func monterAssistant(t *testing.T) (*api.Serveur, *pilote, *telephones) {
	t.Helper()
	s, p := monter(t)
	tel := &telephones{recues: map[string][]notifications.Annonce{}}
	s.Notifications = tel
	s.Equipements = append(s.Equipements, modele.Equipement{ID: prise, Type: modele.Prise, Capacites: []modele.Capacite{modele.Marche}})
	s.Groupes[0].Famille = "lumieres"
	return s, p, tel
}

const (
	prise         = "01a28e1d-9f6a-7b74-b2cd-02d7616c56ff"
	allumer       = `{"capacite":"marche","valeur":true}`
	volets        = "/api/v1/assistant/volets"
	confirmation  = volets + "/confirmation"
	fermerLeVolet = `{"cibleId":"` + volet + `","position":0}`
)

func parAssistant(s *api.Serveur, sujet, methode, chemin, corps string, droits ...string) (int, string) {
	d := distante(methode, chemin, corps)
	d.Sujet, d.Role, d.Assistant, d.Droits = sujet, jeton.RoleUtilisateur, true, droits
	statut, rep := s.ServirDistante(context.Background(), d)
	return statut, string(rep)
}

func demander(t *testing.T, s *api.Serveur, sujet, methode, chemin, corps string, statut int, contient string) {
	t.Helper()
	if st, rep := parAssistant(s, sujet, methode, chemin, corps, api.DroitLumieres, api.DroitVolets); st != statut || !strings.Contains(rep, contient) {
		t.Errorf("%s %s %s : %d %s", methode, chemin, corps, st, rep)
	}
}

// E09 AD-25, AD-26 : rien hors de la famille accordée, et aucune autre route.
func TestAssistantNAQueSesDroits(t *testing.T) {
	s, p, _ := monterAssistant(t)
	lampeURL, groupeURL := "/api/v1/equipements/"+lampe+"/commandes", "/api/v1/groupes/"+groupe+"/commandes"
	for _, r := range s.Routes() {
		if r.Chemin == "/api/v1/maison" || strings.HasSuffix(r.Chemin, "/commandes") || r.Distante == api.Assistant {
			continue
		}
		demander(t, s, "sujet-cognito", r.Methode, strings.ReplaceAll(r.Chemin, "{id}", lampe), "{}", 403, "hors_perimetre_distant")
	}
	for _, c := range []struct {
		chemin, corps string
		droits        []string
	}{
		{lampeURL, allumer, nil},
		{lampeURL, allumer, []string{api.DroitVolets}},
		{groupeURL, allumer, []string{api.DroitVolets}},
		{"/api/v1/equipements/" + volet + "/commandes", `{"capacite":"position","valeur":0}`, []string{api.DroitLumieres, api.DroitVolets}},
		{"/api/v1/equipements/" + prise + "/commandes", allumer, []string{api.DroitLumieres, api.DroitVolets}},
		{volets, fermerLeVolet, []string{api.DroitLumieres}},
		{volets, `{"cibleId":"` + lampe + `","position":0}`, []string{api.DroitLumieres, api.DroitVolets}},
		{confirmation, `{"code":"0000"}`, []string{api.DroitLumieres}},
	} {
		if st, rep := parAssistant(s, "sujet-cognito", "POST", c.chemin, c.corps, c.droits...); st != 403 || !strings.Contains(rep, "hors_perimetre_distant") {
			t.Errorf("%s avec %v : %d %s", c.chemin, c.droits, st, rep)
		}
		if l := s.Journal.Dernieres(1)[0]; l.Origine.Canal != "ia" || l.Nature != "ia" || l.Resultat != "refus" {
			t.Errorf("journal : %+v", l)
		}
	}
	// Sans assistant, ses routes sont fermées.
	if st, rep := s.ServirDistante(context.Background(), distante("POST", volets, fermerLeVolet)); st != 403 || !strings.Contains(string(rep), "assistant_seulement") {
		t.Errorf("application : %d %s", st, rep)
	}
	if n := p.nombre(); n != 0 {
		t.Errorf("%d commandes envoyées", n)
	}
}

// E09-REQ-24, 26 : la lumière part tout de suite, les deux adultes le savent.
func TestLumiereParAssistant(t *testing.T) {
	s, p, tel := monterAssistant(t)
	demander(t, s, "sujet-cognito", "POST", "/api/v1/equipements/"+lampe+"/commandes", allumer, 200, "equipement")
	demander(t, s, "sujet-cognito", "POST", "/api/v1/groupes/"+groupe+"/commandes", allumer, 200, "resultats")
	if p.nombre() != 2 {
		t.Errorf("%d commandes", p.nombre())
	}
	for fin := time.Now().Add(2 * time.Second); len(tel.de("sujet-cognito"))+len(tel.de("sujet-utilisateur")) < 4; time.Sleep(time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatalf("annonces : %+v", tel.recues)
		}
	}
	if a := tel.de("sujet-utilisateur")[0]; a.Sonore || !strings.Contains(a.Titre, "l'autre adulte") || !strings.Contains(a.Corps, "allumée") {
		t.Errorf("annonce : %+v", a)
	}
	if l := s.Journal.Dernieres(1)[0]; l.Origine.Canal != "ia" || l.Nature != "ia" || l.Auteur.Role != jeton.RoleUtilisateur {
		t.Errorf("journal : %+v", l)
	}
	// Une demande mal formée n'annonce rien.
	demander(t, s, "sujet-cognito", "POST", "/api/v1/equipements/"+lampe+"/commandes", `{}`, 400, "requete_invalide")
	demander(t, s, "sujet-cognito", "POST", "/api/v1/equipements/01a28e1d-9f6a-7b74-b2cd-02d7616c5000/commandes", allumer, 404, "introuvable")
}

func TestRythmeDeLAssistant(t *testing.T) { // E09 AD-26
	s, p, _ := monterAssistant(t)
	for range 20 {
		demander(t, s, "sujet-cognito", "POST", "/api/v1/equipements/"+lampe+"/commandes", allumer, 200, "")
	}
	demander(t, s, "sujet-cognito", "POST", "/api/v1/equipements/"+lampe+"/commandes", allumer, 429, "trop_de_commandes")
	if p.nombre() != 20 {
		t.Errorf("%d commandes", p.nombre())
	}
}

// E09-REQ-25 : rien ne bouge sans le code de la personne qui a demandé.
func TestCodeDesVolets(t *testing.T) {
	s, p, tel := monterAssistant(t)
	moi, autre := "sujet-cognito", "sujet-utilisateur"
	demander(t, s, moi, "POST", confirmation, `{"code":"0000"}`, 404, "demande_absente")
	demander(t, s, moi, "POST", volets, `{"cibleId":"`+volet+`","position":101}`, 422, "valeur_invalide")
	demander(t, s, moi, "POST", volets, `{"position":1}`, 404, "introuvable")
	demander(t, s, moi, "POST", volets, `{}`, 400, "requete_invalide")

	st, rep := parAssistant(s, moi, "POST", volets, fermerLeVolet, api.DroitVolets)
	code := tel.code(moi)
	if st != http.StatusAccepted || len(code) != 4 || tel.code(autre) != "" || p.nombre() != 0 {
		t.Fatalf("%d %s, code %q, %d commandes", st, rep, code, p.nombre())
	}
	journal, _ := json.Marshal(s.Journal.Dernieres(1))
	if strings.Contains(rep, `"`+code+`"`) || strings.Contains(string(journal), `"`+code+`"`) {
		t.Errorf("le code est visible : %s %s", rep, journal)
	}
	corps := `{"code":"` + code + `"}`
	demander(t, s, autre, "POST", confirmation, corps, 404, "demande_absente")
	demander(t, s, moi, "POST", confirmation, `{"code":"faux"}`, 422, "code_faux")
	demander(t, s, moi, "POST", confirmation, corps, 202, "resultats")
	demander(t, s, moi, "POST", confirmation, corps, 404, "demande_absente")
	if p.nombre() != 1 {
		t.Errorf("%d commandes, 1 attendue", p.nombre())
	}

	// Trois codes faux annulent.
	demander(t, s, moi, "POST", volets, fermerLeVolet, 202, "expireLe")
	for range 3 {
		demander(t, s, moi, "POST", confirmation, `{"code":"faux"}`, 422, "code_faux")
	}
	demander(t, s, moi, "POST", confirmation, `{"code":"`+tel.code(moi)+`"}`, 404, "demande_absente")

	// Aucun téléphone joint : pas de demande.
	tel.muets = true
	demander(t, s, moi, "POST", volets, fermerLeVolet, 503, "notification_impossible")
	demander(t, s, moi, "POST", confirmation, `{"code":"0000"}`, 404, "demande_absente")
	if p.nombre() != 1 {
		t.Errorf("%d commandes, 1 attendue", p.nombre())
	}
}

func TestDemandeRemplaceePuisExpiree(t *testing.T) { // E09 AD-29
	s, p, tel := monterAssistant(t)
	s.DureeDemandes = 200 * time.Millisecond
	demander(t, s, "sujet-cognito", "POST", volets, fermerLeVolet, 202, "expireLe")
	demander(t, s, "sujet-cognito", "POST", volets, `{"cibleId":"`+volet+`","position":40}`, 202, "expireLe")
	if l := s.Journal.Dernieres(1)[0]; l.Motif != "remplacee" {
		t.Errorf("journal : %+v", l)
	}
	for fin := time.Now().Add(3 * time.Second); s.Journal.Dernieres(1)[0].Motif != "expiree"; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatal("expiration non journalisée")
		}
	}
	demander(t, s, "sujet-cognito", "POST", confirmation, `{"code":"`+tel.code("sujet-cognito")+`"}`, 404, "demande_absente")
	if p.nombre() != 0 {
		t.Errorf("%d commandes", p.nombre())
	}
}
