package state

import (
	"context"

	"github.com/google/uuid"
)

type InMemoryState struct{}

func NewMemoryState() *InMemoryState {
	return nil
}

func (m *InMemoryState) SaveRequestBody(
	_ context.Context,
	requestId uuid.UUID,
	body []byte,
	_ string,
) error {
	return nil
}

func (m *InMemoryState) AddActiveRequest(_ context.Context, url string) error {
	return nil
}

func (m *InMemoryState) DeleteActiveRequest(
	_ context.Context,
	url string,
) error {
	return nil
}

func (m *InMemoryState) AddPendingRequests(
	_ context.Context,
	uuids []uuid.UUID,
	domain string,
) error {
	return nil
}

func (m *InMemoryState) GetNextRequest(
	_ context.Context,
	domain string,
) (string, error) {
	return "", nil
}

func (m *InMemoryState) ClearRequestData(
	_ context.Context,
	_ string,
	requestId uuid.UUID,
) error {
	return nil
}

func (m *InMemoryState) TryLockDomain(
	_ context.Context,
	domain string,
	requestId uuid.UUID,
) (bool, error) {
	return false, nil
}

func (m *InMemoryState) ReleaseLock(
	_ context.Context,
	domain string,
	_ uuid.UUID,
) error {
	return nil
}

func (m *InMemoryState) Heartbeat(_ context.Context, _ string) error {
	return nil
}

func (m *InMemoryState) GetRequestBody(
	_ context.Context,
	requestId uuid.UUID,
) ([]byte, error) {
	return nil, nil
}
