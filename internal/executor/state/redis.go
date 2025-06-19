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
	Client *redis.Client
}

func (r RedisState) SaveRequestBody(
	ctx context.Context,
	requestId uuid.UUID,
	body []byte,
	domain string,
) error {
	bodyKey := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestId,
		RedisRequestBodyPostfix,
	)

	err := r.Client.Set(ctx, bodyKey, body, config.C.Redis.Expiration).
		Err()
	return err
}

func (r RedisState) AddActiveRequest(
	ctx context.Context,
	url string,
) error {
	key := fmt.Sprintf("%s:%s", CrawlingPrefix, RedisActivePrefix)
	return r.Client.SAdd(ctx, key, url).Err()
}

func (r RedisState) DeleteActiveRequest(
	ctx context.Context,
	url string,
) error {
	key := fmt.Sprintf("%s:%s", CrawlingPrefix, RedisActivePrefix)
	return r.Client.SRem(ctx, key, url).Err()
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
	err := r.Client.ZAdd(ctx, key, values...).Err()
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
	val, err := r.Client.ZPopMax(ctx, key).Result()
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
	requestId uuid.UUID,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestId,
		RedisRequestBodyPostfix,
	)

	err := r.Client.Del(ctx, key).Err()

	return err
}

func (r RedisState) TryLockDomain(
	ctx context.Context,
	domain string,
	requestId uuid.UUID,
) (bool, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		domain,
		RedisInProgressPostfix,
	)
	return r.Client.SetNX(ctx, key, requestId.String(), config.C.Redis.HeartbeatTimeout).
		Result()
}

func (r RedisState) ReleaseLock(
	ctx context.Context,
	domain string,
	requestId uuid.UUID,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		domain,
		RedisInProgressPostfix,
	)
	return r.Client.Del(ctx, key).Err()
}

func (r RedisState) Heartbeat(
	ctx context.Context,
	key string,
) error {
	return r.Client.Expire(ctx, key, config.C.Redis.HeartbeatTimeout).Err()
}

func (r RedisState) GetRequestBody(
	ctx context.Context,
	requestId uuid.UUID,
) ([]byte, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		CrawlingPrefix,
		requestId,
		RedisRequestBodyPostfix,
	)
	return r.Client.Get(ctx, key).Bytes()
}
