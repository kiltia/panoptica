package tests

import (
	"testing"
	"time"

	"net/http"

	"github.com/stretchr/testify/assert"
)

const TestTimeout = time.Second * 20

func TestValidationError(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	t.Cleanup(func() {
		r.Close(t)
	})

	client := http.Client{Timeout: TestTimeout}
	resp, err := client.Get("http://127.0.0.1:8012/parse")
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
		[]resourceName{Mongo, Scraper, Executor},
		false,
	)
	t.Cleanup(func() {
		r.Close(t)
	})
	if err != nil {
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
		[]resourceName{Redis, Scraper, Executor},
		false,
	)
	t.Cleanup(func() {
		r.Close(t)
	})
	if err != nil {
		t.Fatal(err)
	}

	ok := pingService(r.Executor, "/ping", "8012/tcp")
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
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	t.Cleanup(func() {
		r.Close(t)
	})
	client := http.Client{Timeout: time.Second * 30}

	resp, err := client.Get(
		"http://127.0.0.1:8080/parse?url=https://www.google.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHeadless(t *testing.T) {
	r, err := setupEnv(
		t,
		[]resourceName{Redis, Mongo, Scraper, Executor},
		true,
	)
	t.Cleanup(func() {
		r.Close(t)
	})
	client := http.Client{Timeout: time.Second * 30}

	resp, err := client.Get(
		"http://127.0.0.1:8080/parse?url=https://www.google.com&headless_browser=true",
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, http.StatusOK, resp.StatusCode)

}
