package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	Client *redis.Client
}

func (r RedisStorage) SaveResponse(
	ctx context.Context,
	requestId uuid.UUID,
	response []byte,
) error {
	_, err := r.Client.Set(ctx, fmt.Sprintf("crawling:%s:response_body", requestId), response, 0).
		Result()
	return err
}

func (r RedisStorage) GetResponse(
	ctx context.Context,
	requestId uuid.UUID,
) ([]byte, error) {
	var response []byte
	err := r.Client.Get(ctx, fmt.Sprintf("crawling:%s:response_body", requestId)).
		Scan(&response)
	return response, err
}

func (r RedisStorage) Close(ctx context.Context) error {
	return nil
}
