package state

import (
	"context"
	"errors"
	"fmt"

	"crawler/internal/executor/config"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	CrawlingPrefix          = "crawling"
	RedisPendingPostfix     = "pending"
	RedisInProgressPostfix  = "in_progress"
	RedisRequestBodyPostfix = "body"
	RedisResponsePostfix    = "response"
	RedisActivePrefix       = "active"
)

type RedisState struct {
	client *redis.Client
	cfg    *config.Config
}

func NewRedisState(client *redis.Client, cfg *config.Config) *RedisState {
	return &RedisState{
		client: client,
		cfg:    cfg,
	}
}

func (r RedisState) SaveRequestBody(
	ctx context.Context,
	requestID uuid.UUID,
	body []byte,
	domain string,
) error {
	bodyKey := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestID,
		RedisRequestBodyPostfix,
	)

	err := r.client.Set(ctx, bodyKey, body, r.cfg.Redis.Expiration).
		Err()
	return err
}

func (r RedisState) AddActiveRequest(
	ctx context.Context,
	url string,
) error {
	key := fmt.Sprintf("%s:%s", CrawlingPrefix, RedisActivePrefix)
	return r.client.SAdd(ctx, key, url).Err()
}

func (r RedisState) DeleteActiveRequest(
	ctx context.Context,
	url string,
) error {
	key := fmt.Sprintf("%s:%s", CrawlingPrefix, RedisActivePrefix)
	return r.client.SRem(ctx, key, url).Err()
}

func (r RedisState) AddPendingRequests(
	ctx context.Context,
	uuids []uuid.UUID,
	domain string,
) error {
	key := fmt.Sprintf("%s:%s:%s", CrawlingPrefix, domain, RedisPendingPostfix)
	values := make([]redis.Z, len(uuids))
	for i, v := range uuids {
		values[i] = redis.Z{Member: v.String(), Score: 0}
	}
	err := r.client.ZAdd(ctx, key, values...).Err()
	if err != nil {
		return err
	}

	return nil
}

func (r RedisState) GetNextRequest(
	ctx context.Context,
	domain string,
) (uuid.UUID, error) {
	key := fmt.Sprintf("%s:%s:%s", CrawlingPrefix, domain, RedisPendingPostfix)
	val, err := r.client.ZPopMax(ctx, key).Result()
	if err != nil {
		return uuid.UUID{}, err
	}

	if len(val) == 0 {
		return uuid.UUID{}, nil
	}

	value, ok := val[0].Member.(string)
	if !ok {
		return uuid.UUID{}, errors.New("unexpected redis value type")
	}

	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.UUID{}, err
	}

	return parsed, nil
}

func (r RedisState) ClearRequestData(
	ctx context.Context,
	domain string,
	requestID uuid.UUID,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestID,
		RedisRequestBodyPostfix,
	)

	err := r.client.Del(ctx, key).Err()

	return err
}

func (r RedisState) TryLockDomain(
	ctx context.Context,
	domain string,
	requestID uuid.UUID,
) (bool, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		domain,
		RedisInProgressPostfix,
	)
	return r.client.SetNX(ctx, key, requestID.String(), r.cfg.Redis.HeartbeatTimeout).
		Result()
}

func (r RedisState) ReleaseLock(
	ctx context.Context,
	domain string,
	requestID uuid.UUID,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		domain,
		RedisInProgressPostfix,
	)
	return r.client.Del(ctx, key).Err()
}

func (r RedisState) Heartbeat(
	ctx context.Context,
	key string,
) error {
	return r.client.Expire(ctx, key, r.cfg.Redis.HeartbeatTimeout).Err()
}

func (r RedisState) GetRequestBody(
	ctx context.Context,
	requestID uuid.UUID,
) ([]byte, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestID,
		RedisRequestBodyPostfix,
	)
	return r.client.Get(ctx, key).Bytes()
}
