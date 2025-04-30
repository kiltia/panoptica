package storage

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
)

type InMemoryStorage struct {
	data map[uuid.UUID][]byte
	mu   sync.Mutex
}

func (b *InMemoryStorage) GetResponse(
	ctx context.Context,
	requestId uuid.UUID,
) ([]byte, error) {
	mu := &b.mu

	mu.Lock()
	defer mu.Unlock()

	v, ok := b.data[requestId]

	if !ok {
		return nil, errors.New("request id not found")
	}

	return v, nil
}

func (b *InMemoryStorage) SaveResponse(
	ctx context.Context,
	requestId uuid.UUID,
	body []byte,
) error {
	mu := &b.mu
	mu.Lock()
	defer mu.Unlock()

	b.data[requestId] = body

	return nil
}

func (b *InMemoryStorage) Close(ctx context.Context) error {
	return nil
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		data: make(map[uuid.UUID][]byte),
	}
}
