package state

import (
	"context"
	"errors"
	"sync"

	"crawler/pkg/collections/safemap"

	"github.com/google/uuid"
)

// NOTE(nrydanov) This implementations has sync overhead and can be improved.
type InMemoryState struct {
	bodies         *safemap.SafeMap[uuid.UUID, []byte]
	pending        *safemap.SafeMap[string, []uuid.UUID]
	inProgress     *safemap.SafeMap[string, struct{}]
	activeRequests *safemap.SafeMap[string, struct{}]

	pendingBlock sync.Mutex
	requestBlock sync.Mutex
}

func NewInMemoryState() *InMemoryState {
	return &InMemoryState{
		bodies:         safemap.New[uuid.UUID, []byte](),
		pending:        safemap.New[string, []uuid.UUID](),
		activeRequests: safemap.New[string, struct{}](),
		inProgress:     safemap.New[string, struct{}](),
	}
}

func (m *InMemoryState) SaveRequestBody(
	_ context.Context,
	requestId uuid.UUID,
	body []byte,
	_ string,
) error {
	m.bodies.Set(requestId, body)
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
	requestId uuid.UUID,
) error {
	m.bodies.Delete(requestId)
	return nil
}

func (m *InMemoryState) TryLockDomain(
	_ context.Context,
	domain string,
	requestId uuid.UUID,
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
	requestId uuid.UUID,
) ([]byte, error) {
	body, ok := m.bodies.Get(requestId)
	if !ok {
		return nil, errors.New("request id not found")
	}
	return body, nil
}
