package cache

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"crawler/internal/scraper/config"
	"crawler/pkg/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.uber.org/zap"
)

type MongoClient struct {
	client         *mongo.Client
	requestTimeout time.Duration
	ctx            context.Context
	cancel         context.CancelFunc
	cfg            *config.MongoConfig
}

func NewMongoClient(
	ctx context.Context,
	cfg *config.MongoConfig,
) (*MongoClient, error) {
	mongoCtx, mongoCancel := context.WithCancel(ctx)

	client, err := mongo.Connect(
		mongoCtx,
		options.Client().SetAuth(options.Credential{
			Username: cfg.Username,
			Password: cfg.Password,
		}).SetHosts(
			[]string{
				fmt.Sprintf(
					"%s:%s",
					cfg.Host,
					cfg.Port,
				),
			},
		),
	)
	if err != nil {
		mongoCancel()
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(mongoCtx, 2*time.Second)
	defer cancel()

	err = client.Ping(pingCtx, readpref.Primary())
	if err != nil {
		mongoCancel()
		return nil, err
	}

	return &MongoClient{
		client:         client,
		requestTimeout: 10 * time.Second,
		ctx:            mongoCtx,
		cancel:         mongoCancel,
		cfg:            cfg,
	}, nil
}

// Update or insert webpage data in the database.
func (mc *MongoClient) UpsertWebpage(
	keyUrl string,
	data models.CachedWebpage,
	collection Collection,
) error {
	zap.S().Debug("Compressing webpage content")

	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)

	if _, err := zw.Write(data.Content); err != nil { // initiate write
		return err
	}
	if err := zw.Flush(); err != nil { // flush any remaining bytes
		return err
	}
	if err := zw.Close(); err != nil { // flush again & write gzip footer
		return err
	}

	data.Content = compressed.Bytes()
	zap.S().Debug(
		"Finished compressing website content",
	)

	err := upsert(mc, collection, keyUrl, data)

	if err != nil {
		return fmt.Errorf("upserting data: %w", err)
	} else {
		zap.S().Debug(
			"Upserted data",
		)
	}
	return nil
}

// Fetch webpage data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoClient) GetWebpage(
	url string,
	collection Collection,
) (*models.CacheEntry[models.CachedWebpage], error) {
	document, err := get[models.CachedWebpage](mc, collection, url)
	if err != nil {
		zap.S().Debug(
			"Failed to get webpage data",
		)
		return nil, err // error
	}
	if document == nil {
		zap.S().Debug(
			"No webpage data found",
		)
		return nil, nil // no record found
	}

	zap.S().Debug("Decompressing webpage content")

	compressed := bytes.NewBuffer(document.Data.Content)
	zr, err := gzip.NewReader(compressed)
	if err != nil {
		return nil, err
	}

	var uncompressed bytes.Buffer
	if _, err = io.Copy(&uncompressed, zr); err != nil {
		return nil, err
	}

	document.Data.Content = uncompressed.Bytes()
	zap.S().Debug(
		"Finished decompressing website content",
	)

	return document, nil
}

// Update or insert `robots.txt` data in the database.
func (mc *MongoClient) UpsertRobots(data models.CachedRobots) error {
	return upsert(mc, CollectionRobots, data.Url, data)
}

// Fetch `robots.txt` data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoClient) GetRobots(
	url string,
) (*models.CacheEntry[models.CachedRobots], error) {
	return get[models.CachedRobots](mc, CollectionRobots, url)
}

func upsert[T any](
	mc *MongoClient,
	collName Collection,
	rawKey string,
	data T,
) error {
	key, err := mc.getCacheKey(rawKey)
	if err != nil {
		return err
	}

	document := models.CacheEntry[T]{
		Id:           key,
		LastModified: time.Now(),
		Data:         data,
	}

	collection := mc.client.Database(mc.cfg.Database).
		Collection(string(collName))
	opts := options.Update().SetUpsert(true)

	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()
	_, err = collection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: key}},
		bson.D{{Key: "$set", Value: document}},
		opts,
	)
	if err != nil {
		return err
	}
	return nil
}

func get[T any](
	mc *MongoClient,
	collName Collection,
	rawKey string,
) (*models.CacheEntry[T], error) {
	key, err := mc.getCacheKey(rawKey)
	if err != nil {
		return nil, err
	}

	collection := mc.client.Database(mc.cfg.Database).
		Collection(string(collName))

	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()

	var document models.CacheEntry[T]
	err = collection.FindOne(ctx, bson.D{{Key: "_id", Value: key}}).
		Decode(&document)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &document, nil
}

func (mc *MongoClient) Close() error {
	if err := mc.client.Disconnect(mc.ctx); err != nil {
		return err
	}
	mc.cancel()
	return nil
}

func (mc *MongoClient) getCacheKey(rawUrl string) (string, error) {
	key, err := buildCacheKey(rawUrl)
	if err != nil {
		return "", err
	}
	hashedKey := sha256.Sum256([]byte(key))
	hashedKeyString := hex.EncodeToString(hashedKey[:])
	return hashedKeyString, nil
}
