package integration

// Story 5.6 : historique des mesures. En mode interne, la base est en mémoire ;
// dans la pile de tests, le hub écrit et relit un vrai MongoDB.

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/historique"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
)

// baseMemoire remplace MongoDB en mode interne.
type baseMemoire struct {
	mu     sync.Mutex
	points []historique.Point
	muette bool // ne répond plus avant la fin du délai
}

var baseInterne = &baseMemoire{}

func (b *baseMemoire) taire(oui bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.muette = oui
}

func (b *baseMemoire) attendre(ctx context.Context) error {
	b.mu.Lock()
	muette := b.muette
	b.mu.Unlock()
	if !muette {
		return nil
	}
	<-ctx.Done()
	return ctx.Err()
}

func (b *baseMemoire) Ecrire(ctx context.Context, p []historique.Point) error {
	if err := b.attendre(ctx); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.points = append(b.points, p...)
	return nil
}

func (b *baseMemoire) Lire(ctx context.Context, series []string, _, _ time.Time, recevoir func(historique.Point)) error {
	if err := b.attendre(ctx); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range b.points {
		if slices.Contains(series, p.Serie) {
			recevoir(p)
		}
	}
	return nil
}

func (b *baseMemoire) Premiere(_ context.Context, serie string) (time.Time, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range b.points {
		if p.Serie == serie && !math.IsNaN(p.Valeur) {
			return p.Heure, nil
		}
	}
	return time.Time{}, nil
}

func (b *baseMemoire) Taille(ctx context.Context) (int64, error) {
	if err := b.attendre(ctx); err != nil {
		return 0, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return int64(len(b.points)) * 20, nil
}

func (b *baseMemoire) Fermer(context.Context) { /* rien à fermer */ }

func demarrerHistorique(cfg *config.Config, pilote *pilotage.Multi, pi func() []modele.Mesure, registre *alertes.Registre, log *slog.Logger) *historique.Service {
	s := historique.Nouveau(historique.Options{
		Base: baseInterne, Equipements: cfg.Equipements, Etat: pilote.Etat, Pi: pi, Fuseau: cfg.Calendrier.Fuseau,
		Alertes: registre, Synchronisee: func() (bool, error) { return true, nil }, Periode: 200 * time.Millisecond, Log: log,
	})
	s.Demarrer()
	return s
}

const routeHistorique = "/api/v1/historique?periode=jour&date="

func aujourdhui(t *testing.T) string {
	t.Helper()
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	return time.Now().In(paris).Format(time.DateOnly)
}

func lireSerie(t *testing.T, serie, j string) map[string]any {
	t.Helper()
	r := appeler(t, "GET", routeHistorique+aujourdhui(t)+"&series="+serie, nil, j)
	if r.statut != http.StatusOK {
		t.Fatalf("%d %s", r.statut, r.corps)
	}
	return r.json(t)["series"].([]any)[0].(map[string]any)
}

func allumages(s map[string]any) (n float64) {
	for _, v := range s["nombre"].([]any) {
		if v != nil {
			n += v.(float64)
		}
	}
	return n
}

// E05-REQ-36, 37 : une lampe s'allume, et l'historique le dit à un utilisateur.
func TestHistoriqueDUneLampe(t *testing.T) {
	utilisateur := jetonDe(t, "utilisateur-test")
	serie := lumiereSalon + ".marche"
	attendreDispo(t, lumiereSalon, "disponible")
	attendreSerie := func(quoi string, vraie func(map[string]any) bool) {
		t.Helper()
		for fin := time.Now().Add(30 * time.Second); !vraie(lireSerie(t, serie, utilisateur)); time.Sleep(200 * time.Millisecond) {
			if time.Now().After(fin) {
				t.Fatalf("%s : %v", quoi, lireSerie(t, serie, utilisateur))
			}
		}
	}
	commander(t, lumiereSalon, "marche", false)
	attendreSerie("première mesure absente", func(s map[string]any) bool { return s["premiere"] != nil })
	time.Sleep(1500 * time.Millisecond) // un relevé par seconde
	avant := allumages(lireSerie(t, serie, utilisateur))
	commander(t, lumiereSalon, "marche", true)
	attendreSerie("allumage absent", func(s map[string]any) bool { return allumages(s) == avant+1 })
	commander(t, lumiereSalon, "marche", false)
	attendre(t, "/api/v1/mesures-techniques", mesureVaut("historique", "normale"))
	attendre(t, "/api/v1/mesures-techniques", placeAnnoncee) // E06-REQ-127
}

// placeAnnoncee : la mesure « historique » donne la place prise et les points en attente.
func placeAnnoncee(m map[string]any) bool {
	for _, v := range m["mesures"].([]any) {
		if v := v.(map[string]any); v["cle"] == "historique" {
			base, lue := v["base"].(map[string]any)
			_, attente := v["enAttente"].(float64)
			return lue && attente && base["offertsOctets"] == float64(512<<20)
		}
	}
	return false
}

// INV-1, E05-REQ-76 : base muette, la lecture renonce en 6 s et les commandes
// répondent comme avant.
func TestHistoriqueBaseMuette(t *testing.T) {
	if interne == nil {
		t.Skip("mode interne seulement : la base de la pile de tests répond toujours")
	}
	attendreDispo(t, lumiereSalon, "disponible")
	baseInterne.taire(true)
	defer baseInterne.taire(false)
	chemin := routeHistorique + aujourdhui(t) + "&series=" + lumiereSalon + ".marche"
	lue := make(chan reponse, 1)
	debut := time.Now()
	go func() {
		ctx, fin := context.WithTimeout(context.Background(), 10*time.Second)
		defer fin()
		_, res, corps, err := appelerBrut(ctx, "GET", chemin, nil, jetonOK)
		if err != nil {
			lue <- reponse{corps: []byte(err.Error())}
			return
		}
		lue <- reponse{statut: res.StatusCode, corps: corps}
	}()
	for _, v := range []bool{true, false} {
		avant := time.Now()
		commander(t, lumiereSalon, "marche", v)
		if d := time.Since(avant); d > 2*time.Second {
			t.Errorf("commande en %s", d)
		}
	}
	r := <-lue
	if d := time.Since(debut); r.statut != http.StatusServiceUnavailable || r.json(t)["motif"] != "historique_injoignable" || d < 5*time.Second || d > 8*time.Second {
		t.Fatalf("%d %s en %s", r.statut, r.corps, d)
	}
}

func jetonDe(t *testing.T, sujet string) string {
	t.Helper()
	j, err := emetteur.Emettre(jeton.Demande{Sujet: sujet, Role: jeton.RoleAdmin, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// E05-REQ-72 et motifs de refus.
func TestHistoriqueRefus(t *testing.T) {
	lampe, pi := lumiereSalon+".marche", "raspberry_pi.memoirePct"
	jour := routeHistorique + aujourdhui(t)
	utilisateur, invite := jetonDe(t, "utilisateur-test"), jetonDe(t, "personne")
	lireSerie(t, pi, jetonOK)
	for _, c := range []struct {
		chemin, jeton, motif string
		statut               int
	}{
		{jour + "&series=" + lampe, invite, "role_insuffisant", 403},
		{jour + "&series=" + pi, utilisateur, "role_insuffisant", 403},
		{jour + "&series=" + lumiereSalon + ".position", utilisateur, "serie_inconnue", 422},
		{jour, utilisateur, "requete_invalide", 400},
		{jour + "&series=" + lampe + "&pas=PT10M", utilisateur, "requete_invalide", 400},
		{jour + "&series=" + lampe + "&autre=1", utilisateur, "requete_invalide", 400},
		{jour + "&series=" + lampe + "&date=2026-01-01", utilisateur, "requete_invalide", 400},
	} {
		r := appeler(t, "GET", c.chemin, nil, c.jeton)
		if r.statut != c.statut || r.json(t)["motif"] != c.motif {
			t.Errorf("%s : %d %s", c.chemin, r.statut, r.corps)
		}
	}
}

// E05-REQ-74, 75 : dans un vrai MongoDB, aucun doublon, lecture par jours et
// effacement à 5 ans ; un mauvais mot de passe est dit sans citer l'adresse.
func TestHistoriqueDansMongoDB(t *testing.T) {
	adresse := os.Getenv("NESTOR_IA_MONGODB_URL")
	if adresse == "" {
		t.Skip("NESTOR_IA_MONGODB_URL absente : vérifié dans la pile de tests")
	}
	ctx, fin := context.WithTimeout(context.Background(), 30*time.Second)
	defer fin()
	base, err := historique.NouvelleMongo(adresse)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Fermer(ctx)
	serie := "essai-" + time.Now().Format("150405.000") + ".temperature"
	h := time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC)
	points := []historique.Point{{Serie: serie, Heure: h, Valeur: historique.Inconnue}, {Serie: serie, Heure: h.Add(time.Hour), Valeur: 19.4},
		{Serie: serie, Heure: h.Add(3 * time.Hour), Valeur: 20}, {Serie: serie, Heure: h.Add(72 * time.Hour), Valeur: 21}}
	for range 2 {
		if err := base.Ecrire(ctx, points); err != nil {
			t.Fatal(err)
		}
	}
	var lus []historique.Point
	if err := base.Lire(ctx, []string{serie}, h, h.Add(24*time.Hour), func(p historique.Point) { lus = append(lus, p) }); err != nil {
		t.Fatal(err)
	}
	if len(lus) != 3 || !math.IsNaN(lus[0].Valeur) || lus[1].Valeur != 19.4 || lus[2].Valeur != 20 || !lus[2].Heure.Equal(points[2].Heure) {
		t.Fatalf("%+v", lus)
	}
	if p, err := base.Premiere(ctx, serie); err != nil || !p.Equal(points[1].Heure) {
		t.Fatalf("%v %v", p, err)
	}
	if p, err := base.Premiere(ctx, "absente.temperature"); err != nil || !p.IsZero() {
		t.Fatalf("%v %v", p, err)
	}
	verifierTaille(ctx, t, adresse, base)
	verifierIndex(ctx, t, adresse)
	refusee, err := historique.NouvelleMongo(strings.Replace(adresse, "essai@", "autre-secret@", 1))
	if err != nil {
		t.Fatal(err)
	}
	defer refusee.Fermer(ctx)
	if err := refusee.Ecrire(ctx, points); err == nil || !strings.Contains(err.Error(), "refuse l'accès") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("%v", err)
	}
}

// verifierTaille : la place prise compte les données en plus des index
// (E06-REQ-127). Les index sont lus avant : la base ne fait que grossir.
func verifierTaille(ctx context.Context, t *testing.T, adresse string, base *historique.Mongo) {
	t.Helper()
	client, err := mongo.Connect(options.Client().ApplyURI(adresse))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Disconnect(ctx) }()
	var s struct {
		Donnees float64 `bson:"dataSize"`
		Index   float64 `bson:"indexSize"`
	}
	if err := client.Database("nestor-ia").RunCommand(ctx, bson.D{{Key: "dbStats", Value: 1}}).Decode(&s); err != nil {
		t.Fatal(err)
	}
	octets, err := base.Taille(ctx)
	if err != nil || s.Donnees <= 0 || octets < int64(s.Donnees+s.Index) {
		t.Fatalf("%d %v, données %.0f, index %.0f", octets, err, s.Donnees, s.Index)
	}
}

func verifierIndex(ctx context.Context, t *testing.T, adresse string) {
	t.Helper()
	client, err := mongo.Connect(options.Client().ApplyURI(adresse))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Disconnect(ctx) }()
	verifierIndexDe(ctx, t, client.Database("nestor-ia").Collection("mesures"))
}

func verifierIndexDe(ctx context.Context, t *testing.T, c *mongo.Collection) {
	t.Helper()
	curseur, err := c.Indexes().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var index []struct {
		Cle   bson.M `bson:"key"`
		Duree int64  `bson:"expireAfterSeconds"`
	}
	if err := curseur.All(ctx, &index); err != nil {
		t.Fatal(err)
	}
	for _, i := range index {
		if _, ok := i.Cle["jour"]; ok && i.Duree == int64(historique.Conservation/time.Second) {
			return
		}
	}
	t.Fatalf("index d'effacement absent : %+v", index)
}
