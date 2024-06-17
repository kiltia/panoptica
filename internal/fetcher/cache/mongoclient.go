package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"crawler/internal/config"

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

func (mc *MongoClient) Close() error {
	if err := mc.client.Disconnect(mc.ctx); err != nil {
		return err
	}
	mc.cancel()
	return nil
}

func (mc *MongoClient) pickCollection(
	tag string,
	service string,
	mode string,
) *mongo.Collection {
	collectionName := "fast_rotate"
	if tag == "robots" && service == "common" {
		collectionName = "robots"
	} else {
		if mode != "" {
			collectionName = mode
		}
	}
	return mc.client.Database(mc.databaseName).
		Collection(collectionName)
}

func (mc *MongoClient) Put(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mc.getCacheKey(rawUrl)
	if err != nil {
		return nil, err
	}
	document := bson.D{
		{Key: "_id", Value: key},
		{Key: "data", Value: data},
		{Key: "tag", Value: tag},
		{Key: "service", Value: service},
		{Key: "mode", Value: mode},
		{Key: "url", Value: rawUrl},
		{Key: "lastModified", Value: time.Now()},
	}

	collection := mc.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()
	_, err = collection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: key}},
		bson.D{{Key: "$set", Value: document}},
	)
	if err != nil {
		return nil, err
	}
	return &CacheResponse{CacheKey: key}, nil
}

func (mc *MongoClient) Add(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mc.getCacheKey(rawUrl)
	if err != nil {
		return nil, err
	}
	document := bson.D{
		{Key: "_id", Value: key},
		{Key: "data", Value: data},
		{Key: "tag", Value: tag},
		{Key: "service", Value: service},
		{Key: "mode", Value: mode},
		{Key: "url", Value: rawUrl},
		{Key: "lastModified", Value: time.Now()},
	}

	collection := mc.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()
	_, err = collection.InsertOne(ctx, document)
	if err != nil {
		return nil, err
	}
	return &CacheResponse{CacheKey: key}, nil
}

func (mc *MongoClient) AddOrPut(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	cacheResponse, err := mc.Get(rawUrl, tag, service, mode)
	if err != nil {
		return nil, err
	}
	if cacheResponse != nil {
		cacheResponse, err := mc.Put(rawUrl, data, tag, service, mode)
		if err != nil {
			return nil, err
		}
		return cacheResponse, nil
	} else {
		cacheResponse, err := mc.Add(rawUrl, data, tag, service, mode)
		if err != nil {
			return nil, err
		}
		return cacheResponse, nil
	}
}

func (mc *MongoClient) Get(
	rawUrl string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mc.getCacheKey(rawUrl)
	if err != nil {
		return nil, err
	}
	collection := mc.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(mc.ctx, mc.requestTimeout)
	defer cancel()
	var result struct {
		Data         map[string]string
		LastModified time.Time
	}
	err = collection.FindOne(ctx, bson.D{{Key: "_id", Value: key}}).
		Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &CacheResponse{
		Data:         result.Data,
		LastModified: result.LastModified,
		CacheKey:     key,
	}, nil
}

func (mc *MongoClient) getCacheKey(rawUrl string) (string, error) {
	key, err := getCacheKey(rawUrl)
	if err != nil {
		return "", err
	}
	hashedKey := sha256.Sum256([]byte(key))
	hashedKeyString := hex.EncodeToString(hashedKey[:])
	return hashedKeyString, nil
}
