package linky

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/vzwingma/NestorIA/composants/hub/internal/historique"
)

// Collection des consommations : un document par jour (AD-4).
const (
	nomCollection = "energie"
	champID       = "_id"
	champJour     = "jour"
	champWh       = "wh"
	champW        = "w"
	affecter      = "$set"
)

// Mongo range les jours dans la base de l'historique, par la même connexion.
type Mongo struct{ base *historique.Mongo }

var _ Base = (*Mongo)(nil)

// NouvelleMongo partage la connexion de l'historique, qui la ferme.
func NouvelleMongo(base *historique.Mongo) *Mongo { return &Mongo{base} }

// Repondre dit si la base accepte des écritures : l'index y est créé au besoin.
func (m *Mongo) Repondre(ctx context.Context) error {
	c, err := m.base.Collection(ctx, nomCollection)
	if err == nil {
		err = m.base.Indexer(ctx, c)
	}
	if err == nil {
		err = c.Database().Client().Ping(ctx, nil)
	}
	return historique.Expliquer(err)
}

// RangerDetail remplace chaque jour ; un jour relu sans doublon (AD-4). Un jour
// incomplet ne remplace ni un jour complet ni un total connu.
func (m *Mongo) RangerDetail(ctx context.Context, jours []Jour) error {
	return m.ranger(ctx, jours, func(j Jour) bson.D {
		if j.Wh != nil {
			return bson.D{{Key: champWh, Value: *j.Wh}, {Key: champW, Value: j.W}}
		}
		complet := bson.D{{Key: "$and", Value: bson.A{
			bson.D{{Key: "$isArray", Value: "$" + champW}},
			bson.D{{Key: "$gt", Value: bson.A{"$" + champWh, nil}}},
			bson.D{{Key: "$not", Value: bson.D{{Key: "$in", Value: bson.A{nil,
				bson.D{{Key: "$ifNull", Value: bson.A{"$" + champW, bson.A{}}}}}}}}},
		}}}
		return bson.D{{Key: champW, Value: bson.D{{Key: "$cond", Value: bson.A{complet, "$" + champW, j.W}}}}}
	})
}

// RangerTotaux ajoute des totaux par jour, sans toucher à un jour déjà connu (AD-3).
func (m *Mongo) RangerTotaux(ctx context.Context, jours []Jour) error {
	return m.ranger(ctx, jours, func(j Jour) bson.D {
		return bson.D{{Key: champWh, Value: bson.D{{Key: "$ifNull", Value: bson.A{"$" + champWh, *j.Wh}}}}}
	})
}

func (m *Mongo) ranger(ctx context.Context, jours []Jour, champs func(Jour) bson.D) error {
	if len(jours) == 0 {
		return nil
	}
	ecritures := make([]mongo.WriteModel, 0, len(jours))
	for _, j := range jours {
		jour, err := time.Parse(time.DateOnly, j.Date)
		if err != nil {
			return errors.New("jour illisible")
		}
		valeurs := append(bson.D{{Key: champJour, Value: jour}}, champs(j)...)
		ecritures = append(ecritures, mongo.NewUpdateOneModel().SetUpsert(true).
			SetFilter(bson.D{{Key: champID, Value: j.Date}}).
			SetUpdate(mongo.Pipeline{{{Key: affecter, Value: valeurs}}}))
	}
	c, err := m.base.Collection(ctx, nomCollection)
	if err == nil {
		err = m.base.Indexer(ctx, c)
	}
	if err == nil {
		_, err = c.BulkWrite(ctx, ecritures, options.BulkWrite().SetOrdered(false))
	}
	return historique.Expliquer(err)
}

type document struct {
	ID string `bson:"_id"`
	Wh *int   `bson:"wh"`
	W  []*int `bson:"w"`
}

// Lire rend les jours connus de « de » (compris) à « a » (exclu), dans l'ordre ;
// les quarts d'heure seulement s'ils sont demandés (AD-5).
func (m *Mongo) Lire(ctx context.Context, de, a string, detail bool) ([]Jour, error) {
	c, err := m.base.Collection(ctx, nomCollection)
	if err != nil {
		return nil, historique.Expliquer(err)
	}
	opts := options.Find().SetSort(bson.D{{Key: champID, Value: 1}})
	if !detail {
		opts.SetProjection(bson.D{{Key: champW, Value: 0}})
	}
	curseur, err := c.Find(ctx, bson.D{{Key: champID, Value: bson.D{{Key: "$gte", Value: de}, {Key: "$lt", Value: a}}}}, opts)
	if err != nil {
		return nil, historique.Expliquer(err)
	}
	var docs []document
	if err := curseur.All(ctx, &docs); err != nil {
		return nil, historique.Expliquer(err)
	}
	jours := make([]Jour, len(docs))
	for i, d := range docs {
		jours[i] = Jour{Date: d.ID, Wh: d.Wh, W: d.W}
	}
	return jours, nil
}

// Bornes rend le premier et le dernier jour au total connu, et le premier jour
// connu quart d'heure par quart d'heure ; vides s'il n'y en a pas.
func (m *Mongo) Bornes(ctx context.Context) (Bornes, error) {
	var b Bornes
	c, err := m.base.Collection(ctx, nomCollection)
	if err != nil {
		return b, historique.Expliquer(err)
	}
	for _, r := range []struct {
		champ string
		sens  int
		vers  *string
	}{{champWh, 1, &b.Premiere}, {champWh, -1, &b.Derniere}, {champW, 1, &b.DetailDepuis}} {
		var d document
		err := c.FindOne(ctx, bson.D{{Key: r.champ, Value: bson.D{{Key: "$exists", Value: true}}}},
			options.FindOne().SetSort(bson.D{{Key: champID, Value: r.sens}}).SetProjection(bson.D{{Key: champID, Value: 1}})).Decode(&d)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return Bornes{}, historique.Expliquer(err)
		}
		*r.vers = d.ID
	}
	return b, nil
}
