package historique

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// Base et collection (AD-71) : un document par série et par jour, UTC.
const (
	nomBase       = "nestor-ia"
	nomCollection = "mesures"
	// Conservation : cinq ans, années bissextiles comprises (AD-76).
	Conservation = (5*365 + 1) * 24 * time.Hour

	champJour   = "jour"
	champPoints = "p"

	// Le hub garde une connexion ouverte : ces rythmes ménagent la liaison.
	battement     = time.Minute
	connexions    = 2
	selectionMax  = 5 * time.Second
	codeOptions   = 85 // index déjà là, avec une autre durée
	codeCle       = 86
	codeRefus     = 13
	codeIdentite  = 18
	codeAtlas     = 8000
	finDeSerie    = "}" // après « | » et les dates : clôt l'intervalle des _id
	separateurDoc = "|"
)

// Mongo est la base réelle, chez MongoDB Atlas.
type Mongo struct {
	adresse string

	mu      sync.Mutex
	client  *mongo.Client
	encours chan struct{} // connexion en cours ; fermé à la fin
	echec   error
	indexe  map[string]bool
	fermee  bool
}

var _ Base = (*Mongo)(nil)

// NouvelleMongo contrôle l'adresse sans la résoudre ni se connecter : le hub
// démarre sans internet (INV-1). L'erreur ne cite pas l'adresse (AD-77).
func NouvelleMongo(adresse string) (*Mongo, error) {
	u, err := url.Parse(adresse)
	if err != nil {
		return nil, errors.New("adresse illisible ; un caractère spécial du mot de passe s'écrit en %xx")
	}
	motDePasse, avec := u.User.Password()
	switch {
	case (u.Scheme != "mongodb+srv" && u.Scheme != "mongodb") || u.Host == "" || strings.ContainsAny(adresse, "<>"):
		return nil, errors.New("adresse mongodb+srv:// attendue, celle donnée par Atlas, avec l'utilisateur et le mot de passe")
	case !avec || u.User.Username() == "" || motDePasse == "":
		return nil, errors.New("utilisateur ou mot de passe absent")
	case u.Scheme == "mongodb" && !chiffree(u) && !voisine(u.Hostname()):
		return nil, errors.New("liaison non chiffrée ; utilisez l'adresse mongodb+srv:// donnée par Atlas")
	}
	// Le pilote résout une adresse mongodb+srv en la lisant : il relit donc la
	// même sous l'autre forme, qui n'appelle personne.
	if u.Scheme == "mongodb+srv" && (u.Port() != "" || strings.Contains(u.Host, ",")) {
		return nil, errors.New("une adresse mongodb+srv:// a un seul hôte, sans port")
	}
	forme := *u
	forme.Scheme = "mongodb"
	if options.Client().ApplyURI(forme.String()).Validate() != nil {
		return nil, errors.New("adresse refusée par le pilote MongoDB ; recopiez celle donnée par Atlas")
	}
	return &Mongo{adresse: adresse, indexe: map[string]bool{}}, nil
}

func chiffree(u *url.URL) bool {
	q := u.Query()
	return q.Get("tls") == "true" || q.Get("ssl") == "true"
}

// voisine : conteneur de la même pile ou machine locale, pour les tests.
func voisine(hote string) bool {
	if a, err := netip.ParseAddr(hote); err == nil {
		return a.IsLoopback()
	}
	return !strings.Contains(hote, ".")
}

func (m *Mongo) ouvrir(ctx context.Context) (*mongo.Collection, error) {
	return m.Collection(ctx, nomCollection)
}

// Collection rend une collection de la base ; celle de la consommation
// d'électricité partage cette connexion (E08 AD-4). La résolution d'une adresse mongodb+srv n'a pas de
// délai réglable : elle se fait à part, et l'appelant n'attend que son contexte.
func (m *Mongo) Collection(ctx context.Context, nom string) (*mongo.Collection, error) {
	m.mu.Lock()
	if m.fermee {
		m.mu.Unlock()
		return nil, errors.New("base fermée")
	}
	if m.client == nil && m.encours == nil {
		m.encours = make(chan struct{})
		go m.connecter(m.encours)
	}
	encours := m.encours
	m.mu.Unlock()
	if encours != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-encours:
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.client == nil {
		return nil, m.echec
	}
	return m.client.Database(nomBase).Collection(nom), nil
}

func (m *Mongo) connecter(fini chan struct{}) {
	client, err := mongo.Connect(options.Client().ApplyURI(m.adresse).
		SetAppName("nestor-ia-hub").SetMaxPoolSize(connexions).
		SetHeartbeatInterval(battement).SetServerMonitoringMode(options.ServerMonitoringModePoll).
		SetServerSelectionTimeout(selectionMax).SetConnectTimeout(selectionMax).
		SetWriteConcern(writeconcern.Majority()))
	m.mu.Lock()
	defer m.mu.Unlock()
	defer close(fini)
	m.encours = nil
	if err != nil {
		m.echec = err
		return
	}
	if m.fermee {
		m.echec = errors.New("base fermée")
		go func() { _ = client.Disconnect(context.Background()) }()
		return
	}
	m.client, m.echec = client, nil
}

// Fermer coupe la connexion.
func (m *Mongo) Fermer(ctx context.Context) {
	m.mu.Lock()
	client := m.client
	m.client, m.fermee = nil, true
	m.mu.Unlock()
	if client != nil {
		_ = client.Disconnect(ctx)
	}
}

// Ecrire ajoute les points à leur document du jour ; chaque point a son champ,
// donc le renvoyer ne crée rien de plus (E05-REQ-74).
func (m *Mongo) Ecrire(ctx context.Context, points []Point) error {
	c, err := m.ouvrir(ctx)
	if err == nil {
		err = m.Indexer(ctx, c)
	}
	if err == nil {
		_, err = c.BulkWrite(ctx, ecritures(points), options.BulkWrite().SetOrdered(false))
	}
	return Expliquer(err)
}

func ecritures(points []Point) []mongo.WriteModel {
	type document struct {
		jour   time.Time
		champs map[int64]any
	}
	documents := map[string]*document{}
	var ids []string
	for _, p := range points {
		id := documentDe(p)
		d := documents[id]
		if d == nil {
			d = &document{jour: p.Heure.UTC().Truncate(24 * time.Hour), champs: map[int64]any{}}
			documents[id] = d
			ids = append(ids, id)
		}
		d.champs[p.Heure.UnixMilli()-d.jour.UnixMilli()] = enBase(p.Valeur)
	}
	out := make([]mongo.WriteModel, 0, len(ids))
	for _, id := range ids {
		d := documents[id]
		champs := bson.D{}
		for ms, v := range d.champs {
			champs = append(champs, bson.E{Key: champPoints + "." + strconv.FormatInt(ms, 10), Value: v})
		}
		out = append(out, mongo.NewUpdateOneModel().SetFilter(bson.D{{Key: "_id", Value: id}}).SetUpsert(true).
			SetUpdate(bson.D{{Key: "$set", Value: champs}, {Key: "$setOnInsert", Value: bson.D{{Key: champJour, Value: d.jour}}}}))
	}
	return out
}

// enBase : un entier prend deux fois moins de place qu'un décimal.
func enBase(v float64) any {
	switch {
	case math.IsNaN(v):
		return nil
	case v == math.Trunc(v) && math.Abs(v) < math.MaxInt32:
		return int32(v)
	}
	return v
}

// Indexer crée une fois l'index d'effacement d'une collection (AD-76). S'il existe avec une
// autre durée, elle a été changée dans Atlas : elle est respectée.
func (m *Mongo) Indexer(ctx context.Context, c *mongo.Collection) error {
	m.mu.Lock()
	fait := m.indexe[c.Name()]
	m.mu.Unlock()
	if fait {
		return nil
	}
	_, err := c.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: champJour, Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(int32(Conservation / time.Second)),
	})
	var ce mongo.CommandError
	if errors.As(err, &ce) && (ce.Code == codeOptions || ce.Code == codeCle) {
		err = nil
	}
	if err == nil {
		m.mu.Lock()
		m.indexe[c.Name()] = true
		m.mu.Unlock()
	}
	return err
}

// Taille demande à la base ses données non compressées et ses index, toutes
// collections comprises.
func (m *Mongo) Taille(ctx context.Context) (int64, error) {
	c, err := m.ouvrir(ctx)
	if err != nil {
		return 0, Expliquer(err)
	}
	var s struct {
		Donnees float64 `bson:"dataSize"`
		Index   float64 `bson:"indexSize"`
	}
	if err := c.Database().RunCommand(ctx, bson.D{{Key: "dbStats", Value: 1}}).Decode(&s); err != nil {
		return 0, Expliquer(err)
	}
	return int64(s.Donnees + s.Index), nil
}

// Lire parcourt les documents des jours demandés, série par série.
func (m *Mongo) Lire(ctx context.Context, series []string, de, a time.Time, recevoir func(Point)) error {
	intervalles := bson.A{}
	for _, s := range series {
		intervalles = append(intervalles, entre(s+separateurDoc+jourDe(de), s+separateurDoc+jourDe(a)))
	}
	return m.parcourir(ctx, bson.D{{Key: "$or", Value: intervalles}}, func(p Point) bool { recevoir(p); return true })
}

// Premiere parcourt la série depuis son plus ancien document.
func (m *Mongo) Premiere(ctx context.Context, serie string) (time.Time, error) {
	var premiere time.Time
	err := m.parcourir(ctx, entre(serie+separateurDoc, serie+separateurDoc+finDeSerie), func(p Point) bool {
		if math.IsNaN(p.Valeur) {
			return true
		}
		premiere = p.Heure
		return false
	}, options.Find().SetBatchSize(2))
	return premiere, err
}

func entre(de, a string) bson.D {
	return bson.D{{Key: "_id", Value: bson.D{{Key: "$gte", Value: de}, {Key: "$lte", Value: a}}}}
}

// parcourir rend chaque point à « recevoir », qui dit s'il faut continuer.
func (m *Mongo) parcourir(ctx context.Context, filtre bson.D, recevoir func(Point) bool, opts ...options.Lister[options.FindOptions]) error {
	c, err := m.ouvrir(ctx)
	if err != nil {
		return Expliquer(err)
	}
	opts = append([]options.Lister[options.FindOptions]{options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})}, opts...)
	curseur, err := c.Find(ctx, filtre, opts...)
	if err != nil {
		return Expliquer(err)
	}
	defer func() { _ = curseur.Close(ctx) }()
	for curseur.Next(ctx) {
		points, err := decoder(curseur.Current)
		if err != nil {
			return err
		}
		for _, p := range points {
			if !recevoir(p) {
				return nil
			}
		}
	}
	return Expliquer(curseur.Err())
}

// decoder rend les points d'un document, dans l'ordre des heures.
func decoder(brut bson.Raw) ([]Point, error) {
	illisible := errors.New("document illisible dans la base")
	id, ok := brut.Lookup("_id").StringValueOK()
	if !ok {
		return nil, illisible
	}
	serie, _, _ := strings.Cut(id, separateurDoc)
	jour, ok := brut.Lookup(champJour).TimeOK()
	if !ok {
		return nil, illisible
	}
	champs, ok := brut.Lookup(champPoints).DocumentOK()
	if !ok {
		return nil, illisible
	}
	elements, err := champs.Elements()
	if err != nil {
		return nil, illisible
	}
	points := make([]Point, 0, len(elements))
	for _, e := range elements {
		ms, err := strconv.ParseInt(e.Key(), 10, 64)
		if err != nil {
			return nil, illisible
		}
		v := Inconnue
		if n, ok := e.Value().AsFloat64OK(); ok {
			v = n
		}
		points = append(points, Point{serie, jour.Add(time.Duration(ms) * time.Millisecond), v})
	}
	slices.SortFunc(points, func(a, b Point) int { return a.Heure.Compare(b.Heure) })
	return points, nil
}

// Expliquer remplace l'erreur du pilote, qui peut citer l'adresse d'Atlas
// (AD-77), par une phrase fixe.
func Expliquer(err error) error {
	if err == nil {
		return nil
	}
	var se mongo.ServerError
	refuse := strings.Contains(err.Error(), "auth error")
	if errors.As(err, &se) {
		refuse = refuse || se.HasErrorCode(codeRefus) || se.HasErrorCode(codeIdentite)
		if !refuse && se.HasErrorCode(codeAtlas) {
			return errors.New("MongoDB Atlas refuse la demande (limite de l'offre gratuite, ou droits)")
		}
	}
	switch {
	case refuse:
		return errors.New("MongoDB refuse l'accès du hub (utilisateur, mot de passe ou droits)")
	case se != nil && !mongo.IsNetworkError(err) && !mongo.IsTimeout(err):
		return fmt.Errorf("MongoDB refuse la demande (%s)", codes(se))
	}
	return errors.New("MongoDB injoignable (internet coupé, ou adresse de la maison non admise dans Atlas)")
}

func codes(se mongo.ServerError) string {
	var out []string
	for _, c := range se.ErrorCodes() {
		out = append(out, "code "+strconv.Itoa(c))
	}
	return strings.Join(out, ", ")
}
