package distant_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
)

type servies struct{ recues chan distant.Requete }

// servir répond comme l'API locale : taille demandée, panique ou statut 207.
func (s *servies) servir(_ context.Context, q distant.Requete, _ time.Time) (int, []byte) {
	s.recues <- q
	switch q.Chemin {
	case "/api/v1/panique":
		panic("défaut simulé")
	case "/api/v1/enorme":
		return http.StatusOK, []byte(`{"x":"` + strings.Repeat("a", 101_000) + `"}`)
	case "/api/v1/maison":
		return http.StatusOK, []byte(`{"x":"` + strings.Repeat("a", 17_000) + `"}`)
	case "/api/v1/lent": // box Tydom au bout de son délai (AD-21)
		time.Sleep(4500 * time.Millisecond)
	case "/api/v1/vide":
		return http.StatusAccepted, nil
	}
	return http.StatusMultiStatus, []byte("{\"resultats\":[]}\n")
}

func (b *banc) demander(t *testing.T, modifier func(map[string]any)) distant.ReponseRequete {
	t.Helper()
	return b.demanderSur(t, distant.SujetCommandes(hubID), modifier)
}

func (b *banc) demanderSur(t *testing.T, sujet string, modifier func(map[string]any)) distant.ReponseRequete {
	t.Helper()
	id := uuid.Must(uuid.NewV7()).String()
	m := map[string]any{
		"version": 2, "commandeId": id, "emiseLe": time.Now().UTC(), "expireLe": time.Now().UTC().Add(4 * time.Second),
		"auteur": map[string]any{"sujet": "sujet-cognito", "role": "admin"}, "nature": "humain",
		"methode": "GET", "chemin": "/api/v1/maison",
	}
	modifier(m)
	corps, _ := json.Marshal(m)
	brut, err := b.aws.CommanderSur(sujet, hubID, id, corps, 10*time.Second)
	verifier(t, err)
	var r distant.ReponseRequete
	verifier(t, json.Unmarshal(brut, &r))
	if r.Version != 2 || r.CommandeID != id {
		t.Errorf("enveloppe : %+v", r)
	}
	return r
}

func monterRequetes(t *testing.T) (*banc, *servies) {
	s := &servies{recues: make(chan distant.Requete, 20)}
	b := monter(t, func(o *distant.Options) { o.Servir = s.servir })
	b.connecte(t)
	return b, s
}

func TestRequeteRelayee(t *testing.T) { // E05-REQ-23, 25, AD-19
	b, s := monterRequetes(t)
	if r := b.demander(t, func(map[string]any) {}); r.Statut != http.StatusOK || len(r.Corps) < 17_000 {
		t.Errorf("lecture : %d, %d octets", r.Statut, len(r.Corps))
	}
	<-s.recues
	r := b.demander(t, func(m map[string]any) {
		m["methode"], m["chemin"], m["corps"] = "POST", "/api/v1/groupes/g/commandes", map[string]any{"capacite": "marche", "valeur": false}
	})
	if r.Statut != http.StatusMultiStatus || string(r.Corps) != `{"resultats":[]}` {
		t.Errorf("groupe : %d %s", r.Statut, r.Corps)
	}
	if q := <-s.recues; q.Auteur.Sujet != "sujet-cognito" || string(q.Corps) != `{"capacite":"marche","valeur":false}` {
		t.Errorf("requête : %+v", q)
	}
	if r := b.demander(t, func(m map[string]any) { m["chemin"] = "/api/v1/vide" }); r.Statut != http.StatusAccepted || r.Corps != nil {
		t.Errorf("réponse vide : %+v", r)
	}
	if n := b.pilote.nombre(); n != 0 {
		t.Errorf("%d commandes hors de l'API locale", n)
	}
}

func TestRequeteRefusee(t *testing.T) {
	b, s := monterRequetes(t)
	for _, c := range []struct {
		nom, motif string
		statut     int
		journal    bool
		modifier   func(map[string]any)
	}{
		{"commande en retard", "expiree", 504, true, func(m map[string]any) {
			m["methode"], m["expireLe"] = "POST", time.Now().Add(-time.Second)
			m["corps"] = map[string]any{"capacite": "marche", "valeur": true}
		}},
		{"lecture en retard", "expiree", 504, false, func(m map[string]any) { m["expireLe"] = time.Now().Add(-time.Second) }},
		{"autre rôle", "role_insuffisant", 403, true, func(m map[string]any) {
			m["auteur"] = map[string]any{"sujet": "s", "role": "utilisateur"}
		}},
		{"invité avec un sujet", "requete_invalide", 400, true, func(m map[string]any) {
			m["auteur"] = map[string]any{"sujet": "s", "role": "invite"}
		}},
		{"sans sujet", "requete_invalide", 400, true, func(m map[string]any) {
			m["auteur"] = map[string]any{"sujet": "", "role": "admin"}
		}},
		{"méthode", "requete_invalide", 400, true, func(m map[string]any) { m["methode"] = "DELETE" }},
		{"champ en trop", "requete_invalide", 400, true, func(m map[string]any) { m["origine"] = "locale" }},
	} {
		avant := len(b.journal.Dernieres(50))
		r := b.demander(t, c.modifier)
		if r.Statut != c.statut || !strings.Contains(string(r.Corps), `"`+c.motif+`"`) {
			t.Errorf("%s : %d %s", c.nom, r.Statut, r.Corps)
		}
		if ecrit := len(b.journal.Dernieres(50)) > avant; ecrit != c.journal {
			t.Errorf("%s : au journal %t", c.nom, ecrit)
		}
	}
	retard := b.journal.Dernieres(50)
	if e := retard[len(retard)-1]; e.Type != "commande" || e.Capacite != "marche" || e.Valeur != true || e.CommandeID == "" {
		t.Errorf("commande en retard au journal : %+v", e)
	}
	if len(s.recues) != 0 {
		t.Error("requête refusée transmise à l'API locale")
	}
}

// AD-21 : reçue à temps, une commande peut répondre après son échéance de 4 s.
func TestReponseLente(t *testing.T) {
	t.Parallel()
	b, _ := monterRequetes(t)
	r := b.demander(t, func(m map[string]any) { m["methode"], m["chemin"] = "POST", "/api/v1/lent" })
	if r.Statut != http.StatusMultiStatus || r.DelaiHubMs < 4400 {
		t.Errorf("réponse lente : %+v", r)
	}
}

func TestErreurDistanteSansArretDuHub(t *testing.T) { // AD-24
	b, _ := monterRequetes(t)
	if r := b.demander(t, func(m map[string]any) { m["chemin"] = "/api/v1/panique" }); r.Statut != 500 || !strings.Contains(string(r.Corps), "erreur_interne") {
		t.Errorf("panique : %d %s", r.Statut, r.Corps)
	}
	if r := b.demander(t, func(m map[string]any) { m["chemin"] = "/api/v1/enorme" }); r.Statut != 502 || !strings.Contains(string(r.Corps), "reponse_trop_grande") {
		t.Errorf("trop grande : %d", r.Statut)
	}
	if r := b.demander(t, func(map[string]any) {}); r.Statut != http.StatusOK {
		t.Errorf("après l'erreur : %d", r.Statut)
	}
}

// E05 AD-55 : le portier sait seulement si un ticket est en cours.
func TestQuestionDuPortier(t *testing.T) {
	attendu := false
	s := &servies{recues: make(chan distant.Requete, 1)}
	b := monter(t, func(o *distant.Options) { o.Servir, o.TicketAttendu = s.servir, func() bool { return attendu } })
	b.connecte(t)
	portier := func(chemin string) func(map[string]any) {
		return func(m map[string]any) {
			m["auteur"], m["chemin"] = map[string]any{"sujet": "", "role": "portier"}, chemin
		}
	}
	const ticket = "/api/v1/comptes/association"
	if r := b.demander(t, portier(ticket)); r.Statut != http.StatusNotFound {
		t.Errorf("sans ticket : %d", r.Statut)
	}
	attendu = true
	if r := b.demander(t, portier(ticket)); r.Statut != http.StatusOK || r.Corps != nil {
		t.Errorf("avec ticket : %d %s", r.Statut, r.Corps)
	}
	if r := b.demander(t, portier("/api/v1/maison")); r.Statut != http.StatusNotFound || len(s.recues) != 0 {
		t.Errorf("le portier n'atteint pas l'API : %d", r.Statut)
	}
	perimee := func(m map[string]any) {
		portier(ticket)(m)
		m["expireLe"] = time.Now().UTC().Add(-time.Second)
	}
	if r := b.demander(t, perimee); r.Statut != http.StatusNotFound {
		t.Errorf("question périmée : %d", r.Statut)
	}
}

// E05 AD-55 : une commande de version 1 voit aussi la personne du compte.
func TestCommandeSelonLeCompte(t *testing.T) {
	b := monter(t, func(o *distant.Options) {
		o.Personne = func(compte string) (string, bool) { return "adulte", compte == "associe" }
	})
	b.connecte(t)
	for compte, motif := range map[string]string{"associe": "", "inconnu": "compte_sans_profil"} {
		id, corps := commande(lampe, func(m map[string]any) { m["auteur"] = map[string]any{"sujet": compte, "role": "admin"} })
		if r := b.envoyer(t, id, corps); r.Motif != motif {
			t.Errorf("%s : %+v", compte, r)
		}
		if l := b.journal.Dernieres(1)[0]; l.Auteur.Sujet != "adulte" {
			t.Errorf("%s : auteur %+v", compte, l.Auteur)
		}
	}
	if n := b.pilote.nombre(); n != 1 {
		t.Errorf("%d commandes envoyées", n)
	}
}

// E09 AD-21, AD-22, AD-25 : par le sujet de l'assistant, même un compte
// administrateur n'est qu'« utilisateur » ; l'API locale reçoit ses droits.
func TestAssistantPlafonne(t *testing.T) {
	b, s := monterRequetes(t)
	sujet := distant.SujetAssistant(hubID)
	if r := b.demanderSur(t, sujet, func(m map[string]any) { m["droits"] = []string{"lumieres"} }); r.Statut != http.StatusOK {
		t.Fatalf("lecture : %d", r.Statut)
	}
	if q := <-s.recues; q.Auteur.Role != "utilisateur" || !q.Assistant || len(q.Droits) != 1 {
		t.Errorf("requête : %+v", q)
	}
	for nom, modifier := range map[string]func(map[string]any){
		"écriture illisible": func(m map[string]any) { m["methode"] = "DELETE" },
		"autre rôle":         func(m map[string]any) { m["auteur"] = map[string]any{"sujet": "s", "role": "utilisateur"} },
		"invité":             func(m map[string]any) { m["auteur"] = map[string]any{"sujet": "", "role": "invite"} },
		"rôle portier":       func(m map[string]any) { m["auteur"] = map[string]any{"sujet": "", "role": "portier"} },
	} {
		if r := b.demanderSur(t, sujet, modifier); r.Statut < 400 {
			t.Errorf("%s : %d", nom, r.Statut)
		}
	}
	// Ni « assistant » ni ses droits ne se déclarent par l'autre sujet.
	for champ, valeur := range map[string]any{"assistant": true, "droits": []string{"volets"}} {
		if r := b.demander(t, func(m map[string]any) { m[champ] = valeur }); r.Statut != http.StatusBadRequest {
			t.Errorf("champ %s : %d", champ, r.Statut)
		}
	}
	if len(s.recues) != 0 {
		t.Error("demande refusée partie à l'API locale")
	}
	for _, l := range b.journal.Dernieres(10) {
		if l.Origine.Canal == "ia" && (l.Nature != "ia" || l.Auteur.Role == "admin") {
			t.Errorf("journal : %+v", l)
		}
	}
}
