package historique

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// compte de test, à part de l'adresse : un outil de détection de secrets y
// verrait un vrai mot de passe.
const compte = "hub" + ":" + "secret" + "@"

// AD-77 : une adresse illisible est refusée au démarrage, sans être citée.
func TestAdresse(t *testing.T) {
	for _, a := range []string{
		"mongodb+srv://" + compte + "nestoria.abc.mongodb.net/?retryWrites=true",
		"mongodb://" + compte + "base:27017/", "mongodb://" + compte + "127.0.0.1:27017/",
		"mongodb://" + compte + "a.exemple.net:27017,b.exemple.net:27017/?ssl=true",
	} {
		if _, err := NouvelleMongo(a); err != nil {
			t.Errorf("%s : %v", a, err)
		}
	}
	for _, a := range []string{
		"nestoria.abc.mongodb.net", "https://" + compte + "nestoria.mongodb.net", "mongodb+srv://hub@nestoria.mongodb.net",
		"mongodb+srv://" + strings.Replace(compte, "secret", "<secret>", 1) + "nestoria.mongodb.net", "mongodb+srv://nestoria.mongodb.net", "mongodb+srv://" + strings.Replace(compte, "secret", "se%zzcret", 1) + "nestoria.mongodb.net",
		"mongodb://" + compte + "nestoria.mongodb.net:27017/", "mongodb://" + compte + "192.0.2.1:27017/",
		"mongodb+srv://" + compte + "nestoria.mongodb.net:27017/", "mongodb+srv://" + compte + "nestoria.mongodb.net/?w=-3",
	} {
		_, err := NouvelleMongo(a)
		if err == nil {
			t.Errorf("%s acceptée", a)
		} else if strings.Contains(err.Error(), "cret") || strings.Contains(err.Error(), "nestoria") {
			t.Errorf("l'erreur cite l'adresse : %v", err)
		}
	}
}

// Une base qui ne répond pas rend une erreur sans l'adresse, dans le délai de
// l'appelant.
func TestBaseInjoignable(t *testing.T) {
	m, err := NouvelleMongo("mongodb://" + compte + "127.0.0.1:1/")
	if err != nil {
		t.Fatal(err)
	}
	ctx, fin := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer fin()
	for _, err := range []error{
		m.Ecrire(ctx, []Point{{"a.marche", time.Now(), 1}}),
		m.Lire(ctx, []string{"a.marche"}, time.Now(), time.Now(), func(Point) { t.Error("point reçu") }),
	} {
		if err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "127.0.0.1") {
			t.Fatalf("%v", err)
		}
	}
	m.Fermer(context.Background())
	if _, err := m.Premiere(context.Background(), "a.marche"); err == nil {
		t.Fatal("lecture après la fermeture")
	}
}

// E05-REQ-74, AD-71 : un document par série et par jour (UTC), un champ par
// point ; ce qui est écrit se relit.
func TestDocuments(t *testing.T) {
	soir := time.Date(2026, 12, 25, 23, 59, 59, 5e6, time.UTC)
	modeles := ecritures([]Point{{"a.temperature", soir, 19.4}, {"a.temperature", soir.Add(-time.Hour), Inconnue},
		{"a.temperature", soir, 19.4}, {"a.temperature", soir.Add(time.Second), 20}, {"b.marche", soir, 1}})
	if len(modeles) != 3 {
		t.Fatalf("%d documents", len(modeles))
	}
	u := modeles[0].(*mongo.UpdateOneModel)
	if id := u.Filter.(bson.D)[0].Value; id != "a.temperature|2026-12-25" || !*u.Upsert {
		t.Fatalf("%v", id)
	}
	maj := u.Update.(bson.D)
	champs, jour := maj[0].Value.(bson.D), maj[1].Value.(bson.D)[0].Value.(time.Time)
	if len(champs) != 2 || !jour.Equal(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("%v %v", champs, jour)
	}
	points := bson.D{}
	for _, c := range champs {
		points = append(points, bson.E{Key: strings.TrimPrefix(c.Key, "p."), Value: c.Value})
	}
	brut, err := bson.Marshal(bson.D{{Key: "_id", Value: "a.temperature|2026-12-25"}, {Key: "jour", Value: jour}, {Key: "p", Value: points}})
	if err != nil {
		t.Fatal(err)
	}
	lus, err := decoder(brut)
	if err != nil || len(lus) != 2 || !math.IsNaN(lus[0].Valeur) || lus[1].Valeur != 19.4 || !lus[1].Heure.Equal(soir) || lus[1].Serie != "a.temperature" {
		t.Fatalf("%+v %v", lus, err)
	}
	for _, d := range []bson.D{{}, {{Key: "_id", Value: "a"}}, {{Key: "_id", Value: "a"}, {Key: "jour", Value: jour}},
		{{Key: "_id", Value: "a"}, {Key: "jour", Value: jour}, {Key: "p", Value: bson.D{{Key: "x", Value: 1}}}}} {
		brut, _ := bson.Marshal(d)
		if _, err := decoder(brut); err == nil {
			t.Errorf("%v accepté", d)
		}
	}
}

func TestExpliquer(t *testing.T) {
	adresse := "nestoria.abc.mongodb.net"
	for _, c := range []struct {
		err     error
		attendu string
	}{
		{errors.New("dial tcp: lookup " + adresse), "injoignable"},
		{errors.New("connection() error: auth error: " + adresse), "refuse l'accès"},
		{mongo.CommandError{Code: codeRefus, Message: adresse}, "refuse l'accès"},
		{mongo.CommandError{Code: codeAtlas, Message: adresse}, "Atlas refuse la demande"},
		{mongo.CommandError{Code: 9, Message: adresse}, "code 9"},
	} {
		if e := expliquer(c.err).Error(); !strings.Contains(e, c.attendu) || strings.Contains(e, adresse) {
			t.Errorf("%v : %s", c.err, e)
		}
	}
	if expliquer(nil) != nil {
		t.Error("erreur inventée")
	}
}
