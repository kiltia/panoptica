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

	"crawler/pkg/cache"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

var ErrMongoClientIsNil = errors.New("mongo client is nil")

// Update or insert webpage data in the database.
func (mc *MongoRepo) UpsertWebpage(
	keyURL *url.URL,
	data cache.CachedWebpage,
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
func (mc *MongoRepo) GetWebpage(
	url *url.URL,
	pageType string,
) (*cache.CacheEntry[cache.CachedWebpage], error) {
	if mc == nil {
		return nil, ErrMongoClientIsNil
	}
	document, err := get[cache.CachedWebpage](mc, Collection(pageType), url)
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
	defer func() {
		if err := zr.Close(); err != nil {
			otelzap.S().Errorf("closing gzip reader: %v", err)
		}
	}()

	var uncompressed bytes.Buffer
	bufPtr, _ := mc.bufPool.Get().(*[]byte)
	defer mc.bufPool.Put(bufPtr)
	if _, err = io.CopyBuffer(&uncompressed, zr, *bufPtr); err != nil {
		return nil, err
	}

	document.Data.Content = make([]byte, uncompressed.Len())
	copy(document.Data.Content, uncompressed.Bytes())
	zap.S().Debug(
		"Finished decompressing website content",
	)

	return document, nil
}

// Update or insert `robots.txt` data in the database.
func (mc *MongoRepo) UpsertRobots(data cache.CachedRobots) error {
	if mc == nil {
		return ErrMongoClientIsNil
	}
	return upsert(mc, CollectionRobots, data.URL, data)
}

// Fetch `robots.txt` data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoRepo) GetRobots(
	url *url.URL,
) (*cache.CacheEntry[cache.CachedRobots], error) {
	if mc == nil {
		return nil, ErrMongoClientIsNil
	}
	return get[cache.CachedRobots](mc, CollectionRobots, url)
}

func upsert[T any](
	mc *MongoRepo,
	collName Collection,
	url *url.URL,
	data T,
) error {
	key, err := mc.getCacheKey(url)
	if err != nil {
		return err
	}

	document := cache.CacheEntry[T]{
		ID:           key,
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
	mc *MongoRepo,
	collName Collection,
	rawKey *url.URL,
) (*cache.CacheEntry[T], error) {
	key, err := mc.getCacheKey(rawKey)
	if err != nil {
		return nil, err
	}

	collection := mc.client.Database(mc.cfg.Database).
		Collection(string(collName))

	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()

	var document cache.CacheEntry[T]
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

func (mc *MongoRepo) getCacheKey(url *url.URL) (string, error) {
	key, err := buildCacheKey(url)
	if err != nil {
		return "", err
	}
	hashedKey := sha256.Sum256([]byte(key))
	hashedKeyString := hex.EncodeToString(hashedKey[:])
	return hashedKeyString, nil
}
