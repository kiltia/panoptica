// Package storage implements different storage providers
package storage

import (
	"context"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoStorage struct {
	Client *mongo.Client
}

func (m MongoStorage) SaveResponse(
	ctx context.Context,
	requestID uuid.UUID,
	response []byte,
) error {
	_, err := m.Client.Database("crawler").
		Collection("responses").
		InsertOne(ctx, bson.M{
			"request_id": requestID,
			"response":   response,
		})

	return err
}

func (m MongoStorage) GetResponse(
	ctx context.Context,
	requestID uuid.UUID,
) ([]byte, error) {
	var r struct {
		Response []byte `bson:"response"`
	}
	err := m.Client.Database("crawler").
		Collection("responses").
		FindOne(
			ctx,
			bson.M{
				"request_id": requestID,
			},
			options.FindOne().SetProjection(bson.M{
				"response": 1,
			}),
		).
		Decode(&r)

	return r.Response, err
}

func (m *MongoStorage) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
