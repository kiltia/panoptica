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
	requestID uuid.UUID,
) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	v, ok := b.data[requestID]

	if !ok {
		return nil, errors.New("request id not found")
	}

	delete(b.data, requestID)

	return v, nil
}

func (b *InMemoryStorage) SaveResponse(
	ctx context.Context,
	requestID uuid.UUID,
	body []byte,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.data[requestID] = body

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
