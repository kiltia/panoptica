// Package mongodb contains logic related to MongoDB. Currently, it is used
// for caching
package mongodb

import (
	"context"
	"sync"
	"time"

	"crawler/internal/scraper/config"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRepo struct {
	client         *mongo.Client
	requestTimeout time.Duration
	ctx            context.Context
	cancel         context.CancelFunc
	cfg            *config.MongoConfig
	collection     Collection

	bufPool *sync.Pool
}

func NewRepository(
	ctx context.Context,
	client *mongo.Client,
	collection Collection,
	cfg *config.MongoConfig,
) (*MongoRepo, error) {
	mongoCtx, mongoCancel := context.WithCancel(ctx)

	return &MongoRepo{
		client:         client,
		requestTimeout: 10 * time.Second,
		ctx:            mongoCtx,
		cancel:         mongoCancel,
		cfg:            cfg,
		collection:     collection,
		bufPool: &sync.Pool{
			New: func() any {
				b := make([]byte, 2*1024*1024)
				return &b
			},
		},
	}, nil
}

func (mc *MongoRepo) Close() error {
	if err := mc.client.Disconnect(mc.ctx); err != nil {
		return err
	}
	mc.cancel()
	return nil
}
