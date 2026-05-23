// Package mongo provides a MongoDB client module for Nexgou applications.
//
// Configuration is read from environment variables:
//
//	MONGO_URI  — MongoDB connection string (default: "mongodb://localhost:27017")
//	MONGO_DB   — default database name (default: "nexgou")
//
// Usage:
//
//	func NewUserRepo(mongo *mongo.MongoService) *UserRepo {
//	    col := mongo.Collection("users")
//	    result, _ := mongo.FindOne(ctx, col, bson.M{"_id": id})
//	}
package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"github.com/nexgou/server/src/config"
	"github.com/nexgou/server/src/logger"
)

// MongoService wraps a MongoDB client and provides a thin repository API.
type MongoService struct {
	client *mongo.Client
	db     *mongo.Database
	log    *logger.ScopedLogger
}

// NewMongoService creates a new MongoService and verifies the connection.
// Depends on *config.ConfigService and *logger.LoggerService.
func NewMongoService(cfg *config.ConfigService, log *logger.LoggerService) *MongoService {
	uri := cfg.GetOrDefault("MONGO_URI", "mongodb://localhost:27017")
	dbName := cfg.GetOrDefault("MONGO_DB", "nexgou")

	svcLog := log.WithContext("MongoService")

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		svcLog.Error("failed to create client", "err", err)
		panic("nexgou/mongo: " + err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		svcLog.Warn("MongoDB ping failed — service may be unavailable", "uri", uri, "err", err)
	} else {
		svcLog.Info("connected", "uri", uri, "db", dbName)
	}

	return &MongoService{
		client: client,
		db:     client.Database(dbName),
		log:    svcLog,
	}
}

// Client returns the underlying *mongo.Client for advanced usage.
func (s *MongoService) Client() *mongo.Client {
	return s.client
}

// Database returns the default database. Use DB() to switch databases.
func (s *MongoService) Database() *mongo.Database {
	return s.db
}

// DB returns a named database (different from the default one).
func (s *MongoService) DB(name string) *mongo.Database {
	return s.client.Database(name)
}

// Collection returns a named collection from the default database.
func (s *MongoService) Collection(name string) *mongo.Collection {
	return s.db.Collection(name)
}

// ── CRUD Helpers ──────────────────────────────────────────────────────────────

// InsertOne inserts a single document into the collection.
// Returns the inserted ID.
func (s *MongoService) InsertOne(ctx context.Context, col *mongo.Collection, doc any) (any, error) {
	res, err := col.InsertOne(ctx, doc)
	if err != nil {
		return nil, err
	}
	return res.InsertedID, nil
}

// InsertMany inserts multiple documents into the collection.
func (s *MongoService) InsertMany(ctx context.Context, col *mongo.Collection, docs []any) ([]any, error) {
	res, err := col.InsertMany(ctx, docs)
	if err != nil {
		return nil, err
	}
	return res.InsertedIDs, nil
}

// FindOne retrieves the first document matching filter and decodes it into result.
//
//	var user User
//	err := mongo.FindOne(ctx, col, bson.M{"email": "test@example.com"}, &user)
func (s *MongoService) FindOne(ctx context.Context, col *mongo.Collection, filter bson.M, result any) error {
	return col.FindOne(ctx, filter).Decode(result)
}

// Find retrieves all documents matching filter and decodes them into results.
// results must be a pointer to a slice (e.g. *[]User).
func (s *MongoService) Find(ctx context.Context, col *mongo.Collection, filter bson.M, results any, opts ...*options.FindOptionsBuilder) error {
	findOpts := make([]options.Lister[options.FindOptions], len(opts))
	for i, o := range opts {
		findOpts[i] = o
	}
	cursor, err := col.Find(ctx, filter, findOpts...)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, results)
}

// FindByID retrieves a document by its _id field.
func (s *MongoService) FindByID(ctx context.Context, col *mongo.Collection, id any, result any) error {
	return s.FindOne(ctx, col, bson.M{"_id": id}, result)
}

// UpdateOne updates the first document matching filter with the given update.
// Returns the number of matched and modified documents.
func (s *MongoService) UpdateOne(ctx context.Context, col *mongo.Collection, filter, update bson.M) (int64, int64, error) {
	res, err := col.UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, 0, err
	}
	return res.MatchedCount, res.ModifiedCount, nil
}

// UpdateMany updates all documents matching filter.
func (s *MongoService) UpdateMany(ctx context.Context, col *mongo.Collection, filter, update bson.M) (int64, int64, error) {
	res, err := col.UpdateMany(ctx, filter, update)
	if err != nil {
		return 0, 0, err
	}
	return res.MatchedCount, res.ModifiedCount, nil
}

// DeleteOne deletes the first document matching filter.
// Returns the number of documents deleted.
func (s *MongoService) DeleteOne(ctx context.Context, col *mongo.Collection, filter bson.M) (int64, error) {
	res, err := col.DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}

// DeleteMany deletes all documents matching filter.
func (s *MongoService) DeleteMany(ctx context.Context, col *mongo.Collection, filter bson.M) (int64, error) {
	res, err := col.DeleteMany(ctx, filter)
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}

// CountDocuments returns the number of documents matching filter.
func (s *MongoService) CountDocuments(ctx context.Context, col *mongo.Collection, filter bson.M) (int64, error) {
	return col.CountDocuments(ctx, filter)
}

// Aggregate runs an aggregation pipeline and decodes the results into results.
func (s *MongoService) Aggregate(ctx context.Context, col *mongo.Collection, pipeline bson.A, results any) error {
	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, results)
}

// ── Index Helpers ─────────────────────────────────────────────────────────────

// CreateIndex creates a single-field ascending index on the collection.
func (s *MongoService) CreateIndex(ctx context.Context, col *mongo.Collection, field string, unique bool) (string, error) {
	model := mongo.IndexModel{
		Keys: bson.D{{Key: field, Value: 1}},
		Options: options.Index().SetUnique(unique),
	}
	return col.Indexes().CreateOne(ctx, model)
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

// Close disconnects the MongoDB client gracefully.
func (s *MongoService) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}
