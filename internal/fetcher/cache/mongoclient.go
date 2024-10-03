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

	"crawler/internal/config"
	"crawler/internal/log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type MongoClient struct {
	client         *mongo.Client
	databaseName   string
	requestTimeout time.Duration
	ctx            context.Context
	cancel         context.CancelFunc
}

func New(pctx context.Context) (*MongoClient, error) {
	mc := MongoClient{}
	mc.ctx, mc.cancel = context.WithCancel(pctx)

	client, err := mongo.Connect(
		mc.ctx,
		options.Client().SetAuth(options.Credential{
			Username: config.AppConfig.Mongo.Username,
			Password: config.AppConfig.Mongo.Password,
		}).SetHosts(
			[]string{
				fmt.Sprintf(
					"%s:%d",
					config.AppConfig.Mongo.Host,
					config.AppConfig.Mongo.Port,
				),
			},
		),
	)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(mc.ctx, 2*time.Second)
	defer cancel()

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		return nil, err
	}

	mc.client = client
	mc.requestTimeout = time.Duration(
		config.AppConfig.Mongo.RequestTimeout,
	) * time.Second
	mc.databaseName = config.AppConfig.Mongo.DatabaseName
	return &mc, nil
}

// Update or insert webpage data in the database.
func (mc *MongoClient) UpsertWebpage(data WebpageData) error {
	logObject := log.L{Event: log.LogEventCacheUpsert}
	log.S.Debugw("Compressing webpage content", logObject)
	start := time.Now()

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
	logObject.Extra = append(
		logObject.Extra,
		"elapsed", fmt.Sprintf("%.3f ms", float64(time.Since(start))/1e6),
	)
	log.S.Debugw("Finished compressing website content", logObject)

	return upsert(mc, CollectionFastRotate, data.Url, data)
}

// Fetch webpage data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoClient) GetWebpage(
	url string,
) (*CacheEntry[WebpageData], error) {
	document, err := get[WebpageData](mc, CollectionFastRotate, url)
	if err != nil {
		return nil, err // error
	}
	if document == nil {
		return nil, nil // no record found
	}

	logObject := log.L{Event: log.LogEventCacheUpsert}
	log.S.Debugw("Decompressing webpage content", logObject)
	start := time.Now()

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
	logObject.Extra = append(
		logObject.Extra,
		"elapsed", fmt.Sprintf("%.3f ms", float64(time.Since(start))/1e6),
	)
	log.S.Debugw("Finished decompressing website content", logObject)

	return document, nil
}

// Update or insert `robots.txt` data in the database.
func (mc *MongoClient) UpsertRobots(data RobotsData) error {
	return upsert(mc, CollectionRobots, data.Url, data)
}

// Fetch `robots.txt` data from the database. [nil] as the
// first return value, if there is no record.
func (mc *MongoClient) GetRobots(url string) (*CacheEntry[RobotsData], error) {
	return get[RobotsData](mc, CollectionRobots, url)
}

func upsert[T any](
	mc *MongoClient,
	collName Collection,
	url string,
	data T,
) error {
	key, err := mc.getCacheKey(url)
	if err != nil {
		return err
	}

	document := CacheEntry[T]{
		Id:           key,
		LastModified: time.Now(),
		Data:         data,
	}

	collection := mc.client.Database(mc.databaseName).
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
	url string,
) (*CacheEntry[T], error) {
	key, err := mc.getCacheKey(url)
	if err != nil {
		return nil, err
	}

	collection := mc.client.Database(mc.databaseName).
		Collection(string(collName))

	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()

	var document CacheEntry[T]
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
