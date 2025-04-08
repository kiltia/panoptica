// This package implements different storage providers
// for more information see crawler/internal/executor/interfaces.go
package storage

import (
	"context"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoStorage struct {
	Client *mongo.Client
}

func (m MongoStorage) SaveResponse(
	ctx context.Context,
	requestId uuid.UUID,
	response []byte,
) error {
	_, err := m.Client.Database("crawler").
		Collection("responses").
		InsertOne(ctx, bson.M{
			"request_id": requestId,
			"response":   response,
		})

	return err
}

func (m MongoStorage) GetResponse(
	ctx context.Context,
	requestId uuid.UUID,
) ([]byte, error) {
	raw, err := m.Client.Database("crawler").
		Collection("responses").
		FindOne(ctx, bson.M{
			"request_id": requestId,
		}).
		Raw()

	if err != nil {
		return nil, err
	}

	return bson.MarshalExtJSON(raw, true, true)

}

func (m *MongoStorage) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
