package integration

// Story 8.1 : consommation d'électricité. Le hub de la pile de tests n'a pas de
// jeton Linky : le cycle complet tourne ici, avec un faux Conso API et le vrai
// MongoDB de la pile, à horloge simulée.

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	"github.com/vzwingma/NestorIA/composants/hub/internal/linky"
	"github.com/vzwingma/NestorIA/composants/hub/internal/linky/faux"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// joursMemoire remplace la collection « energie » en mode interne.
type joursMemoire struct {
	mu    sync.Mutex
	jours map[string]linky.Jour
}

var joursInternes = &joursMemoire{jours: map[string]linky.Jour{}}

func (b *joursMemoire) Repondre(context.Context) error { return nil }

func (b *joursMemoire) RangerDetail(_ context.Context, jours []linky.Jour) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, j := range jours {
		b.jours[j.Date] = j
	}
	return nil
}

func (b *joursMemoire) RangerTotaux(ctx context.Context, jours []linky.Jour) error {
	return b.RangerDetail(ctx, jours)
}

func (b *joursMemoire) Lire(_ context.Context, de, a string, _ bool) ([]linky.Jour, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []linky.Jour
	for d, j := range b.jours {
		if d >= de && d < a {
			out = append(out, j)
		}
	}
	slices.SortFunc(out, func(x, y linky.Jour) int { return strings.Compare(x.Date, y.Date) })
	return out, nil
}

func (b *joursMemoire) Bornes(ctx context.Context) (linky.Bornes, error) {
	jours, _ := b.Lire(ctx, "", "9999", false)
	if len(jours) == 0 {
		return linky.Bornes{}, nil
	}
	return linky.Bornes{Premiere: jours[0].Date, Derniere: jours[len(jours)-1].Date}, nil
}

func energieInterne(cfg *config.Config, registre *alertes.Registre, log *slog.Logger) *linky.Service {
	return linky.Nouveau(linky.Options{Base: joursInternes, Tarifs: cfg.Tarifs, Fuseau: cfg.Calendrier.Fuseau, Alertes: registre, Log: log})
}

// baseEnergie : celle que lit le hub testé.
func baseEnergie(t *testing.T) linky.Base {
	t.Helper()
	if interne != nil {
		return joursInternes
	}
	return linky.NouvelleMongo(ouvrirMongo(t, os.Getenv("NESTOR_IA_MONGODB_URL")))
}

func ouvrirMongo(t *testing.T, adresse string) *historique.Mongo {
	t.Helper()
	m, err := historique.NouvelleMongo(adresse)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Fermer(context.Background()) })
	return m
}

func jourPlat(date string, watts, quarts int) linky.Jour {
	j := linky.Jour{Date: date, W: make([]*int, quarts)}
	for i := range j.W {
		j.W[i] = &watts
	}
	wh := watts * quarts / 4
	j.Wh = &wh
	return j
}

const routeEnergie = "/api/v1/energie?periode="

// E08-REQ-05, 06, 07 : un utilisateur lit kWh et euros ; le prix change le 16
// novembre dans la maison simulée.
func TestEnergie(t *testing.T) {
	ctx, fin := context.WithTimeout(context.Background(), 30*time.Second)
	defer fin()
	if err := baseEnergie(t).RangerDetail(ctx, []linky.Jour{jourPlat("2026-11-15", 100, 96), jourPlat("2026-11-16", 200, 96)}); err != nil {
		t.Fatal(err)
	}
	utilisateur := jetonDe(t, "utilisateur-test")
	lire := func(suite string) map[string]any {
		t.Helper()
		r := appeler(t, "GET", routeEnergie+suite, nil, utilisateur)
		if r.statut != http.StatusOK {
			t.Fatalf("%s : %d %s", suite, r.statut, r.corps)
		}
		return r.json(t)
	}
	if r := appeler(t, "GET", routeEnergie+"mois&date=2026-11-30", nil, jetonOK); r.statut != http.StatusOK {
		t.Errorf("administrateur : %d", r.statut)
	}
	n := lire("mois&date=2026-11-30")
	total := n["total"].(map[string]any)
	if n["pas"] != "P1D" || n["de"] != "2026-10-31T23:00:00Z" || len(n["wh"].([]any)) != 30 ||
		total["wh"] != 7200.0 || total["eur"] != 1.68 || total["joursConnus"] != 2.0 || total["jours"] != 30.0 || total["abonnementEur"] != nil {
		t.Errorf("%v", n)
	}
	if j := lire("jour&date=2026-11-16"); j["pas"] != "PT1H" || j["wh"].([]any)[23] != 200.0 || j["eur"].([]any)[0] != 0.05 {
		t.Errorf("%v", j)
	}
	if a := lire("annee&date=2026-11-16"); a["pas"] != "P1M" || a["wh"].([]any)[10] != 7200.0 {
		t.Errorf("%v", a)
	}
	if s := lire("semaine&date=2026-11-22"); s["de"] != "2026-11-15T23:00:00Z" || s["wh"].([]any)[0] != 4800.0 {
		t.Errorf("%v", s)
	}
}

func TestEnergieRefus(t *testing.T) {
	utilisateur, invite := jetonDe(t, "utilisateur-test"), jetonDe(t, "personne")
	for _, c := range []struct {
		suite, jeton, motif string
		statut              int
	}{
		{"mois&date=2026-11-30", invite, "role_insuffisant", 403},
		{"heure&date=2026-11-30", utilisateur, "requete_invalide", 400},
		{"mois", utilisateur, "requete_invalide", 400},
		{"mois&date=2099-01-01", utilisateur, "requete_invalide", 400},
		{"mois&date=2026-11-30&pas=PT10M", utilisateur, "requete_invalide", 400},
	} {
		r := appeler(t, "GET", routeEnergie+c.suite, nil, c.jeton)
		if r.statut != c.statut || r.json(t)["motif"] != c.motif {
			t.Errorf("%s : %d %s", c.suite, r.statut, r.corps)
		}
	}
}

// E08-REQ-01 à 04, 09 : une semaine complète, du faux Conso API à un vrai MongoDB.
func TestLinkyDansMongoDB(t *testing.T) {
	adresse := os.Getenv("NESTOR_IA_MONGODB_URL")
	if adresse == "" {
		t.Skip("NESTOR_IA_MONGODB_URL absente : vérifié dans la pile de tests")
	}
	ctx, fin := context.WithTimeout(context.Background(), 60*time.Second)
	defer fin()
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	// Au changement d'heure du 29 mars.
	maintenant := time.Date(2026, 3, 28, 20, 0, 0, 0, paris)
	conso := &faux.Faux{Fuseau: paris, Premier: "2025-11-01"}
	serveur := httptest.NewServer(conso)
	defer serveur.Close()
	acces, err := linky.LireAcces(faux.Jeton, faux.PRM)
	if err != nil {
		t.Fatal(err)
	}
	base := linky.NouvelleMongo(ouvrirMongo(t, adresse))
	var logs bytes.Buffer
	carnet := filepath.Join(t.TempDir(), linky.Fichier)
	s := linky.Nouveau(linky.Options{
		Acces: acces, Adresse: serveur.URL, Base: base, Fuseau: paris, Alertes: alertes.Nouveau(nil), Chemin: carnet,
		EcrireFichier: secrets.EcrireAtomique, Horloge: func() time.Time { return maintenant },
		Synchronisee: func() (bool, error) { return true, nil }, Log: slog.New(slog.NewTextHandler(&logs, nil)),
	})
	for ; maintenant.Before(time.Date(2026, 4, 8, 20, 0, 0, 0, paris)); maintenant = maintenant.Add(30 * time.Minute) {
		if maintenant.Hour() >= 8 {
			conso.Dernier = maintenant.AddDate(0, 0, -1).Format(time.DateOnly)
		}
		s.Tour(ctx)
	}
	jours, err := base.Lire(ctx, "2025-11-01", "2026-04-08", true)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(jours); n < 150 || jours[n-1].Date != "2026-04-07" {
		t.Fatalf("%d jours\n%s", n, logs.String())
	}
	for _, j := range jours {
		detail, quarts := j.Date >= "2026-03-22", 96
		if j.Date == "2026-03-29" {
			quarts = 92
		}
		if !detail {
			quarts = 0
		}
		if len(j.W) != quarts || j.Wh == nil || detail && *j.Wh != faux.Watts(j.Date)*quarts/4 {
			t.Errorf("%s : %d valeurs, %v", j.Date, len(j.W), j.Wh)
		}
	}
	verifierRangement(ctx, t, base)
	verifierDocuments(ctx, t, adresse)
	data, _ := os.ReadFile(carnet)
	if dit := logs.String() + string(data); strings.Contains(dit, faux.Jeton) || strings.Contains(dit, faux.PRM) {
		t.Error("secret visible")
	}
}

// verifierRangement : un total ou un jour incomplet ne prend pas la place d'un
// jour connu ; un jour complet remplace tout (E08 AD-3, AD-4).
func verifierRangement(ctx context.Context, t *testing.T, base linky.Base) {
	t.Helper()
	const date = "2026-05-10"
	un, cent := 1, 100
	incomplet := func(w int) linky.Jour { return linky.Jour{Date: date, W: []*int{&w, nil}} }
	for i, e := range []struct {
		ranger  func(context.Context, []linky.Jour) error
		jour    linky.Jour
		wh, w0  int
		quarts  int
		inconnu bool
	}{
		{base.RangerDetail, incomplet(7), 0, 7, 2, true},
		{base.RangerTotaux, linky.Jour{Date: date, Wh: &cent}, 100, 7, 2, false},
		{base.RangerDetail, incomplet(8), 100, 8, 2, false},
		{base.RangerDetail, jourPlat(date, 50, 96), 1200, 50, 96, false},
		{base.RangerDetail, incomplet(9), 1200, 50, 96, false},
		{base.RangerTotaux, linky.Jour{Date: date, Wh: &un}, 1200, 50, 96, false},
	} {
		if err := e.ranger(ctx, []linky.Jour{e.jour}); err != nil {
			t.Fatal(err)
		}
		lus, err := base.Lire(ctx, date, "2026-05-11", true)
		if err != nil || len(lus) != 1 {
			t.Fatal(lus, err)
		}
		j := lus[0]
		if (j.Wh == nil) != e.inconnu || j.Wh != nil && *j.Wh != e.wh || len(j.W) != e.quarts || *j.W[0] != e.w0 {
			t.Errorf("étape %d : %+v", i, j)
		}
	}
	if sans, err := base.Lire(ctx, date, "2026-05-11", false); err != nil || sans[0].W != nil {
		t.Errorf("détail non demandé : %+v %v", sans, err)
	}
	if b, err := base.Bornes(ctx); err != nil || b.Premiere > "2025-12-01" || b.DetailDepuis != "2026-03-22" || b.Derniere < date {
		t.Errorf("%+v %v", b, err)
	}
}

// verifierDocuments : champs attendus seulement, et effacement à 5 ans.
func verifierDocuments(ctx context.Context, t *testing.T, adresse string) {
	t.Helper()
	client, err := mongo.Connect(options.Client().ApplyURI(adresse))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Disconnect(ctx) }()
	c := client.Database("nestor-ia").Collection("energie")
	autres := bson.A{}
	for _, champ := range []string{"_id", "jour", "wh", "w"} {
		autres = append(autres, champ)
	}
	curseur, err := c.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$project", Value: bson.D{{Key: "champs", Value: bson.D{{Key: "$map", Value: bson.D{
			{Key: "input", Value: bson.D{{Key: "$objectToArray", Value: "$$ROOT"}}}, {Key: "in", Value: "$$this.k"}}}}}}}},
		{{Key: "$match", Value: bson.D{{Key: "champs", Value: bson.D{{Key: "$elemMatch", Value: bson.D{{Key: "$nin", Value: autres}}}}}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var trop []bson.M
	if err := curseur.All(ctx, &trop); err != nil || len(trop) != 0 {
		t.Errorf("champs imprévus : %v %v", trop, err)
	}
	verifierIndexDe(ctx, t, c)
}
