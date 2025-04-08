package tests

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const TestTimeout = time.Second * 20

type ResourceMap struct {
	Redis    bool
	Mongo    bool
	Scraper  bool
	Executor bool
}

func TestValidationError(t *testing.T) {
	r, err := setupEnv(
		t,
		ResourceMap{Redis: true, Mongo: true, Scraper: true, Executor: true},
		true,
	)
	defer r.Close(t)
	client := http.Client{Timeout: TestTimeout}
	resp, err := client.Get("http://localhost:8080/parse")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatal("expected 422")
	}

}

func TestDeadRedis(t *testing.T) {
	r, err := setupEnv(
		t,
		ResourceMap{Redis: false, Mongo: true, Scraper: true, Executor: true},
		false,
	)
	defer r.Close(t)
	if err != nil {
		r.Close(t)
		t.Fatal(err)
	}

	ok := pingService(r.Executor, "/ping", "8080/tcp")
	assert.Equal(
		t,
		false,
		ok,
		"executor should be dead because of redis",
		r.Executor.Container.State.String(),
	)
}

func TestDeadMongo(t *testing.T) {
	r, err := setupEnv(
		t,
		ResourceMap{Redis: true, Mongo: false, Scraper: true, Executor: true},
		false,
	)
	defer r.Close(t)
	if err != nil {
		t.Fatal(err)
	}

	ok := pingService(r.Executor, "/ping", "8080/tcp")
	assert.Equal(
		t,
		false,
		ok,
		"executor should be dead because of mongo",
	)
}

func TestSimple(t *testing.T) {
	r, err := setupEnv(
		t,
		ResourceMap{Redis: true, Mongo: true, Scraper: true, Executor: true},
		true,
	)
	defer r.Close(t)
	client := http.Client{Timeout: time.Second * 30}

	resp, err := client.Get(
		"http://localhost:8080/parse?url=https://www.google.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
