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
}

func New() (*MongoClient, error) {
	client, err := mongo.Connect(
		context.Background(),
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		return nil, err
	}

	return &MongoClient{
		client: client,
		requestTimeout: time.Duration(
			config.AppConfig.Mongo.RequestTimeout,
		) * time.Second,
		databaseName: config.AppConfig.Mongo.DatabaseName,
	}, nil
}

func (mongoClient *MongoClient) Disconnect() error {
	if err := mongoClient.client.Disconnect(context.Background()); err != nil {
		return err
	}
	return nil
}

func (mongoClient *MongoClient) pickCollection(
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
	return mongoClient.client.Database(mongoClient.databaseName).
		Collection(collectionName)
}

func (mongoClient *MongoClient) Put(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mongoClient.getCacheKey(rawUrl)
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

	collection := mongoClient.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		mongoClient.requestTimeout,
	)
	defer cancel()
	_, err = collection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: key}},
		bson.D{{Key: "$set", Value: document}},
	)
	if err != nil {
		return nil, err
	}
	return &CacheResponse{IsFromCache: false, CacheKey: key}, nil
}

func (mongoClient *MongoClient) Add(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mongoClient.getCacheKey(rawUrl)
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

	collection := mongoClient.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		mongoClient.requestTimeout,
	)
	defer cancel()
	_, err = collection.InsertOne(
		ctx,
		document,
	)
	if err != nil {
		return nil, err
	}
	return &CacheResponse{IsFromCache: false, CacheKey: key}, nil
}

func (mongoClient *MongoClient) AddOrPut(
	rawUrl string,
	data map[string]string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	cacheResponse, err := mongoClient.Get(rawUrl, tag, service, mode)
	if err != nil {
		return nil, err
	}
	if cacheResponse.IsFromCache {
		cacheResponse, err := mongoClient.Put(rawUrl, data, tag, service, mode)
		if err != nil {
			return nil, err
		}
		return cacheResponse, nil
	} else {
		cacheResponse, err := mongoClient.Add(rawUrl, data, tag, service, mode)
		if err != nil {
			return nil, err
		}
		return cacheResponse, nil
	}
}

func (mongoClient *MongoClient) Get(
	rawUrl string,
	tag string,
	service string,
	mode string,
) (*CacheResponse, error) {
	key, err := mongoClient.getCacheKey(rawUrl)
	if err != nil {
		return nil, err
	}
	collection := mongoClient.pickCollection(tag, service, mode)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		mongoClient.requestTimeout,
	)
	defer cancel()
	var result struct {
		Data         map[string]string
		LastModified time.Time
	}
	err = collection.FindOne(ctx, bson.D{{Key: "_id", Value: key}}).
		Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &CacheResponse{
				IsFromCache: false,
			}, nil
		}
		return nil, err
	}
	return &CacheResponse{
		IsFromCache:  true,
		Data:         result.Data,
		LastModified: result.LastModified,
		CacheKey:     key,
	}, nil
}

func (mongoClient *MongoClient) getCacheKey(rawUrl string) (string, error) {
	key, err := getCacheKey(rawUrl)
	if err != nil {
		return "", err
	}
	hashedKey := sha256.Sum256([]byte(key))
	hashedKeyString := hex.EncodeToString(hashedKey[:])
	return hashedKeyString, nil
}
