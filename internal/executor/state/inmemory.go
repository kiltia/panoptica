// Package state contains implementations of different state providers.
package state

import (
	"context"
	"errors"
	"sync"

	"crawler/pkg/collections"

	"github.com/google/uuid"
)

// InMemoryState represents state provider which stores data in-memory.
// This implementations guarantees per-domain locking only within the instance.
// NOTE(nrydanov) This implementations has sync overhead and can be improved.
type InMemoryState struct {
	bodies         *collections.SafeMap[uuid.UUID, []byte]
	pending        *collections.SafeMap[string, []uuid.UUID]
	inProgress     *collections.SafeMap[string, struct{}]
	activeRequests *collections.SafeMap[string, struct{}]

	pendingBlock sync.Mutex
	requestBlock sync.Mutex
}

func NewInMemoryState() *InMemoryState {
	return &InMemoryState{
		bodies:         collections.New[uuid.UUID, []byte](),
		pending:        collections.New[string, []uuid.UUID](),
		activeRequests: collections.New[string, struct{}](),
		inProgress:     collections.New[string, struct{}](),
	}
}

func (m *InMemoryState) SaveRequestBody(
	_ context.Context,
	requestID uuid.UUID,
	body []byte,
	_ string,
) error {
	m.bodies.Set(requestID, body)
	return nil
}

func (m *InMemoryState) AddActiveRequest(_ context.Context, url string) error {
	m.activeRequests.Set(url, struct{}{})

	return nil
}

func (m *InMemoryState) DeleteActiveRequest(
	_ context.Context,
	url string,
) error {
	m.activeRequests.Delete(url)

	return nil
}

func (m *InMemoryState) AddPendingRequests(
	_ context.Context,
	uuids []uuid.UUID,
	domain string,
) error {
	m.pendingBlock.Lock()
	defer m.pendingBlock.Unlock()
	present, ok := m.pending.Get(domain)
	if !ok {
		m.pending.Set(domain, uuids)
		return nil
	}
	present = append(present, uuids...)
	m.pending.Set(domain, present)

	return nil
}

func (m *InMemoryState) GetNextRequest(
	_ context.Context,
	domain string,
) (uuid.UUID, error) {
	m.pendingBlock.Lock()
	defer m.pendingBlock.Unlock()

	present, ok := m.pending.Get(domain)
	if !ok {
		return uuid.UUID{}, nil
	}

	if len(present) == 0 {
		return uuid.UUID{}, nil
	}

	url := present[0]

	present[0] = present[len(present)-1]

	present = present[:len(present)-1]

	m.pending.Set(domain, present)

	return url, nil
}

func (m *InMemoryState) ClearRequestData(
	_ context.Context,
	_ string,
	requestID uuid.UUID,
) error {
	m.bodies.Delete(requestID)
	return nil
}

func (m *InMemoryState) TryLockDomain(
	_ context.Context,
	domain string,
	requestID uuid.UUID,
) (bool, error) {
	m.requestBlock.Lock()
	defer m.requestBlock.Unlock()
	_, ok := m.inProgress.Get(domain)
	if ok {
		return false, nil
	}

	m.inProgress.Set(domain, struct{}{})

	return true, nil
}

func (m *InMemoryState) ReleaseLock(
	_ context.Context,
	domain string,
	_ uuid.UUID,
) error {
	m.inProgress.Delete(domain)
	return nil
}

func (m *InMemoryState) Heartbeat(_ context.Context, _ string) error {
	// NOTE(nrydanov): I don't think we need to implement this as in-memory
	// should be used only for development purposes.
	return nil
}

func (m *InMemoryState) GetRequestBody(
	_ context.Context,
	requestID uuid.UUID,
) ([]byte, error) {
	body, ok := m.bodies.Get(requestID)
	if !ok {
		return nil, errors.New("request id not found")
	}
	return body, nil
}
