package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/docker/go-connections/nat"
)

func readBodyToMap(rc io.ReadCloser) (map[string]any, error) {
	body, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rc.Close()
	}()

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func varToEnv(args ...string) (map[string]string, error) {
	if len(args)%2 != 0 {
		return nil, errors.New("bad num of args")
	}

	m := make(map[string]string)

	var k string
	for i, v := range args {
		if i%2 == 0 {
			k = v
		} else {
			m[k] = v
		}
	}

	return m, nil
}

type RequestData struct {
	hostPort nat.Port
	endpoint string
	args     map[string]string
}

// This function works with RequestData like garbage, but it's enough for tests.
func sendRequest(
	t *testing.T,
	data RequestData,
) (*http.Response, error) {
	client := http.Client{Timeout: 30 * time.Second}

	endpoint := "/parse"
	if data.endpoint != "" {
		endpoint = data.endpoint
	}

	u := url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%s", data.hostPort.Port()),
		Path:   endpoint,
	}

	q := u.Query()

	for k, v := range data.args {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	t.Log("Sending query", u.String())

	r, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("sending response: %w", err)
	}

	r.Header.Add("x-api-key", APIKey)
	return client.Do(r)
}
