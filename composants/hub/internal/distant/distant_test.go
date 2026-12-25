package distant_test

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
	"github.com/vzwingma/NestorIA/composants/hub/internal/distant/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const hubID = "hub-test"

var (
	lampe = modele.Equipement{ID: "01a28e1d-9f6a-7b74-b2cd-02d7616c5602", Nom: "Lampe secrète", PieceID: "salon",
		Type: modele.Lumiere, Capacites: []modele.Capacite{modele.Marche, modele.Niveau}}
	prise = modele.Equipement{ID: "01a28e1d-9f6a-7b74-b2cd-02d7616c5603", Nom: "Prise",
		Type: modele.Prise, Capacites: []modele.Capacite{modele.Marche}}
)

type pilote struct {
	mu    sync.Mutex
	recus []string
	err   error
}

func (p *pilote) Commander(_ context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recus = append(p.recus, id)
	if p.err != nil {
		return nil, p.err
	}
	return modele.Etat{c: v}, nil
}

func (p *pilote) Etat(string) modele.Instantane {
	return modele.Instantane{Disponibilite: modele.Disponible, MisAJour: time.Now()}
}

func (p *pilote) nombre() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.recus)
}

type banc struct {
	aws     *faux.AWS
	liaison *distant.Liaison
	pilote  *pilote
	journal *journal.Journal
	alertes *alertes.Registre
	reglage distant.Reglages

	commandes *commandes.Service
	autorite  *faux.Autorite
	serveur   tls.Certificate
}

func monter(t *testing.T, options ...func(*distant.Options)) *banc {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	dir := t.TempDir()
	ac, err := faux.NouvelleAutorite()
	verifier(t, err)
	serveur, err := ac.Serveur("localhost")
	verifier(t, err)
	aws, err := faux.Demarrer("127.0.0.1:0", ac, serveur)
	verifier(t, err)
	t.Cleanup(aws.Fermer)
	chiffrement, err := secrets.Lire(base64.StdEncoding.EncodeToString(make([]byte, secrets.TailleCle)))
	verifier(t, err)
	chemin := filepath.Join(dir, distant.FichierCle)
	demande, err := distant.Preparer(chiffrement, chemin, hubID)
	verifier(t, err)
	cert, err := ac.Signer(demande)
	verifier(t, err)
	_, port, err := net.SplitHostPort(aws.Adresse())
	verifier(t, err)
	r, err := distant.LireReglages("ssl://localhost:"+port,
		base64.StdEncoding.EncodeToString(cert), base64.StdEncoding.EncodeToString(ac.PEM))
	verifier(t, err)
	jl, err := journal.Ouvrir(filepath.Join(dir, "journal.jsonl"), 100)
	verifier(t, err)
	t.Cleanup(func() { _ = jl.Fermer() })
	b := &banc{aws: aws, pilote: &pilote{}, journal: jl, alertes: alertes.Nouveau(nil), reglage: *r,
		autorite: ac, serveur: serveur}
	b.commandes = &commandes.Service{Pilote: b.pilote, Journal: jl, Log: log}
	o := distant.Options{
		Reglages: *r, Cle: chiffrement, CheminCle: chemin, HubID: hubID,
		Equipements: []modele.Equipement{lampe, prise}, Alertes: b.alertes, Log: log,
		Commandes:  b.commandes,
		Role:       func(string, string) string { return "utilisateur" },
		RepriseMin: 10 * time.Millisecond, RepriseMax: 50 * time.Millisecond, DelaiAlerte: 100 * time.Millisecond,
	}
	for _, f := range options {
		f(&o)
	}
	b.liaison = distant.Nouvelle(o)
	b.liaison.Demarrer()
	t.Cleanup(b.liaison.Arreter)
	return b
}

func verifier(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func attendre(t *testing.T, quoi string, f func() bool) {
	t.Helper()
	for fin := time.Now().Add(5 * time.Second); time.Now().Before(fin); time.Sleep(10 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatalf("attente dépassée : %s", quoi)
}

func (b *banc) connecte(t *testing.T) {
	t.Helper()
	attendre(t, "liaison ouverte", func() bool {
		return b.aws.Connecte(hubID) && b.liaison.Mesures()[0].Etat == "normale"
	})
}

func commande(e modele.Equipement, modifier func(map[string]any)) (string, []byte) {
	id := uuid.Must(uuid.NewV7()).String()
	m := map[string]any{
		"version": 1, "commandeId": id, "emiseLe": time.Now().UTC(), "expireLe": time.Now().UTC().Add(4 * time.Second),
		"auteur": map[string]any{"sujet": "sujet-cognito", "role": "admin"}, "nature": "humain",
		"equipementId": e.ID, "capacite": "marche", "valeur": true,
	}
	if modifier != nil {
		modifier(m)
	}
	corps, _ := json.Marshal(m)
	return id, corps
}

func (b *banc) envoyer(t *testing.T, id string, corps []byte) distant.Reponse {
	t.Helper()
	brut, err := b.aws.Commander(hubID, id, corps, 5*time.Second)
	verifier(t, err)
	var r distant.Reponse
	verifier(t, json.Unmarshal(brut, &r))
	return r
}

func TestCommandeDistanteConfirmeeEtJournalisee(t *testing.T) { // E05-REQ-01, 02, 10, 12
	b := monter(t)
	b.connecte(t)
	id, corps := commande(lampe, nil)
	r := b.envoyer(t, id, corps)
	if r.Resultat != "succes" || r.CommandeID != id || r.Equipement == nil || r.Equipement.Etat[modele.Marche] != true {
		t.Fatalf("réponse : %+v", r)
	}
	l := b.journal.Dernieres(1)[0]
	if l.Origine.Canal != "distante" || l.CommandeID != id || l.Auteur.Sujet != "sujet-cognito" || l.Auteur.Role != "utilisateur" || l.Resultat != "succes" {
		t.Errorf("journal : %+v", l)
	}
	for _, m := range b.aws.Messages() {
		for _, interdit := range []string{"Lampe secrète", "salon", "nom", "pieceId"} {
			if strings.Contains(string(m), interdit) {
				t.Errorf("« %s » parti vers AWS : %s", interdit, m)
			}
		}
	}
}

func TestCommandeDistanteRefusee(t *testing.T) { // E05-REQ-08, 09
	b := monter(t)
	b.connecte(t)
	cas := []struct {
		nom, motif string
		e          modele.Equipement
		modifier   func(map[string]any)
	}{
		{"échéance passée", "expiree", lampe, func(m map[string]any) { m["expireLe"] = time.Now().Add(-time.Second) }},
		{"échéance lointaine", "expiree", lampe, func(m map[string]any) { m["expireLe"] = time.Now().Add(time.Minute) }},
		{"rôle invite", "role_insuffisant", lampe, func(m map[string]any) {
			m["auteur"] = map[string]any{"sujet": "s", "role": "invite"}
		}},
		{"prise", "hors_perimetre_distant", prise, nil},
		{"équipement inconnu", "introuvable", lampe, func(m map[string]any) { m["equipementId"] = "inconnu" }},
		{"version inconnue", "requete_invalide", lampe, func(m map[string]any) { m["version"] = 3 }},
		{"champ en trop", "requete_invalide", lampe, func(m map[string]any) { m["origine"] = "locale" }},
		{"valeur fausse", "valeur_invalide", lampe, func(m map[string]any) { m["valeur"] = 3 }},
	}
	for _, c := range cas {
		id, corps := commande(c.e, c.modifier)
		r := b.envoyer(t, id, corps)
		if r.Motif != c.motif || r.Resultat != "refus" || r.Equipement != nil {
			t.Errorf("%s : %+v, motif attendu %s", c.nom, r, c.motif)
		}
		if l := b.journal.Dernieres(1)[0]; l.Origine.Canal != "distante" || l.Motif != c.motif {
			t.Errorf("%s : journal %+v", c.nom, l)
		}
	}
	if n := b.pilote.nombre(); n != 0 {
		t.Errorf("%d commandes envoyées malgré les refus", n)
	}
}

func TestEchecDEquipement(t *testing.T) { // E05-REQ-02
	b := monter(t)
	b.pilote.err = modele.ErrSansAccuse
	b.connecte(t)
	id, corps := commande(lampe, nil)
	if r := b.envoyer(t, id, corps); r.Resultat != "echec" || r.Motif != "sans_accuse" {
		t.Fatalf("réponse : %+v", r)
	}
}

func TestHubArreteNAttendRien(t *testing.T) { // E05-REQ-07
	b := monter(t)
	b.connecte(t)
	b.liaison.Arreter()
	attendre(t, "liaison fermée", func() bool { return !b.aws.Connecte(hubID) })
	id, corps := commande(lampe, nil)
	if _, err := b.aws.Commander(hubID, id, corps, time.Second); err != faux.ErrAbsent {
		t.Fatalf("erreur : %v", err)
	}
}

func TestCertificatOuAutoriteInconnus(t *testing.T) { // E05-REQ-03
	autre, err := faux.NouvelleAutorite()
	verifier(t, err)
	b := monter(t, func(o *distant.Options) {
		r, err := distant.LireReglages(o.Reglages.URL, base64.StdEncoding.EncodeToString(autre.PEM),
			base64.StdEncoding.EncodeToString(autre.PEM))
		verifier(t, err)
		o.Reglages.Autorites = r.Autorites // serveur d'une autre autorité
	})
	time.Sleep(200 * time.Millisecond)
	if b.aws.Connecte(hubID) || b.liaison.Mesures()[0].Etat != "injoignable" {
		t.Fatal("liaison ouverte avec une autorité inconnue")
	}
	attendre(t, "alerte", func() bool { return b.alertes.EstOuverte(alertes.AccesDistantCoupe, cible) })
}

func TestRepriseEtAlerte(t *testing.T) { // E05-REQ-04, 11, 18, 19
	b := monter(t)
	b.connecte(t)
	internet := &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesureFreebox}
	b.alertes.Ouvrir(alertes.InternetCoupe, internet, "internet")
	adresse := b.aws.Adresse()
	b.aws.Fermer()
	attendre(t, "coupure vue", func() bool { return b.liaison.Mesures()[0].Etat == "injoignable" })
	time.Sleep(300 * time.Millisecond)
	if b.alertes.EstOuverte(alertes.AccesDistantCoupe, cible) {
		t.Fatal("alerte ouverte alors qu'internet est coupé")
	}
	b.alertes.Resoudre(alertes.InternetCoupe, internet)
	if b.alertes.EstOuverte(alertes.AccesDistantCoupe, cible) {
		t.Fatal("le délai doit repartir au retour d'internet")
	}
	attendre(t, "alerte", func() bool { return b.alertes.EstOuverte(alertes.AccesDistantCoupe, cible) })

	// Liaison coupée : la commande locale passe (INV-1).
	entree := journal.Entree{}
	if _, _, _, r := b.commandes.Executer(context.Background(), &entree, lampe, modele.Marche, true, time.Now()); r != nil {
		t.Fatalf("commande locale refusée : %v", r)
	}

	aws, err := faux.Demarrer(adresse, b.autorite, b.serveur)
	verifier(t, err)
	t.Cleanup(aws.Fermer)
	b.aws = aws
	b.connecte(t)
	attendre(t, "alerte résolue", func() bool { return !b.alertes.EstOuverte(alertes.AccesDistantCoupe, cible) })
	id, corps := commande(lampe, nil)
	if r := b.envoyer(t, id, corps); r.Resultat != "succes" {
		t.Fatalf("après la reprise : %+v", r)
	}
}

var cible = &alertes.Cible{Genre: alertes.GenreMesure, ID: distant.CleMesure}

func TestReglages(t *testing.T) {
	if r, err := distant.LireReglages("", "x", ""); r != nil || err != nil {
		t.Fatal("sans adresse, accès distant inactif")
	}
	for _, c := range [][2]string{{"tcp://h:1883", ""}, {"ssl://h", ""}, {"ssl://h:8883", ""},
		{"ssl://h:8883", "%%%"}, {"ssl://h:8883", base64.StdEncoding.EncodeToString([]byte("x"))}} {
		if _, err := distant.LireReglages(c[0], c[1], ""); err == nil {
			t.Errorf("acceptés : %v", c)
		}
	}
	ac, err := faux.NouvelleAutorite()
	verifier(t, err)
	if _, err := distant.LireReglages("ssl://h:8883", base64.StdEncoding.EncodeToString(ac.PEM), ""); err != nil {
		t.Errorf("racines d'Amazon : %v", err)
	}
}

func TestPreparerGardeLaCle(t *testing.T) { // AD-7
	chiffrement := secrets.Cle(make([]byte, secrets.TailleCle))
	chemin := filepath.Join(t.TempDir(), distant.FichierCle)
	_, err := distant.Preparer(chiffrement, chemin, hubID)
	verifier(t, err)
	avant, err := os.ReadFile(chemin)
	verifier(t, err)
	_, err = distant.Preparer(chiffrement, chemin, hubID)
	verifier(t, err)
	apres, err := os.ReadFile(chemin)
	verifier(t, err)
	if string(avant) != string(apres) || strings.Contains(string(avant), "PRIVATE") {
		t.Fatal("clé remplacée ou écrite en clair")
	}
}
