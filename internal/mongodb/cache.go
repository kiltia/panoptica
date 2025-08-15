package mongodb

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"crawler/internal/scraper/config"
	"crawler/pkg/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type MongoCache struct {
	client         *mongo.Client
	noop           bool
	requestTimeout time.Duration
	ctx            context.Context
	cancel         context.CancelFunc
	cfg            *config.MongoConfig
	collection     Collection
}

func NewRepository(
	ctx context.Context,
	client *mongo.Client,
	collection Collection,
	cfg *config.MongoConfig,
) (*MongoCache, error) {
	mongoCtx, mongoCancel := context.WithCancel(ctx)

	return &MongoCache{
		client:         client,
		requestTimeout: 10 * time.Second,
		ctx:            mongoCtx,
		cancel:         mongoCancel,
		cfg:            cfg,
	}, nil
}

var ErrMongoClientIsNil = errors.New("mongo client is nil")

// Update or insert webpage data in the database.
func (mc *MongoCache) UpsertWebpage(
	keyURL *url.URL,
	data models.CachedWebpage,
) error {
	if mc == nil {
		return ErrMongoClientIsNil
	}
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

	err := upsert(mc, mc.collection, keyURL, data)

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
func (mc *MongoCache) GetWebpage(
	url *url.URL,
	pageType string,
) (*models.CacheEntry[models.CachedWebpage], error) {
	if mc == nil {
		return nil, ErrMongoClientIsNil
	}
	document, err := get[models.CachedWebpage](mc, Collection(pageType), url)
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
func (mc *MongoCache) UpsertRobots(data models.CachedRobots) error {
	if mc == nil {
		return ErrMongoClientIsNil
	}
	return upsert(mc, CollectionRobots, data.Url, data)
}

// Fetch `robots.txt` data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoCache) GetRobots(
	url *url.URL,
) (*models.CacheEntry[models.CachedRobots], error) {
	if mc == nil {
		return nil, ErrMongoClientIsNil
	}
	return get[models.CachedRobots](mc, CollectionRobots, url)
}

func upsert[T any](
	mc *MongoCache,
	collName Collection,
	url *url.URL,
	data T,
) error {
	key, err := mc.getCacheKey(url)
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
	mc *MongoCache,
	collName Collection,
	rawKey *url.URL,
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

func (mc *MongoCache) Close() error {
	if err := mc.client.Disconnect(mc.ctx); err != nil {
		return err
	}
	mc.cancel()
	return nil
}

func (mc *MongoCache) getCacheKey(url *url.URL) (string, error) {
	key, err := buildCacheKey(url)
	if err != nil {
		return "", err
	}
	hashedKey := sha256.Sum256([]byte(key))
	hashedKeyString := hex.EncodeToString(hashedKey[:])
	return hashedKeyString, nil
}
