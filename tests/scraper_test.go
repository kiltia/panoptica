package tests

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/network"
)

func sendScraperRequest(hostPort nat.Port) (*http.Response, error) {
	client := http.Client{Timeout: 30 * time.Second}
	return client.Get(
		fmt.Sprintf("http://127.0.0.1:%s/parse?url=apple.com", hostPort.Port()),
	)
}

func TestScraperResponseStruct(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	p, _ := initScraper(t, net, host)

	resp, err := sendScraperRequest(p)
	if err != nil {
		t.Fatal(err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	m, err := readBodyToMap(resp.Body)
	if err != nil {
		t.Fatalf("got an error on writing body to map")
	}

	// Check status
	assert.Contains(t, m, "status", "No status in response")
	assert.Equal(t, int(m["status"].(float64)), http.StatusOK)

	// Basic URL
	assert.Contains(t, m, "original_url", "No original_url in response")
	assert.Equal(t, "apple.com", m["original_url"])
	// Final URL
	assert.Contains(t, m, "final_url", "No final_url in response")
	assert.Equal(t, "http://www.apple.com/", m["final_url"])

	// Redirects
	assert.Contains(t, m, "redirect_chain", "No redirect in response")

	// Tried options
	assert.Contains(
		t,
		m,
		"tried_url_options",
		"No tried_url_options in response",
	)

	assert.Contains(t, m, "request", "No request data in response")
	assert.Contains(t, m, "response_time", "No response_time in response")
	assert.Contains(t, m, "headless_used", "No headless_used in response")
	assert.Contains(t, m, "encoding", "No encoding in response")
	assert.Contains(
		t,
		m,
		"request_user_agent",
		"No request_user_agent in response",
	)
	assert.Contains(t, m, "certificate", "No certificate in response")
	assert.Contains(t, m, "cache", "No cache data in response")
	//
	assert.Contains(t, m, "error", "No error in response")
	assert.Contains(t, m, "parser", "No parser in response")
	assert.Contains(t, m, "parsed", "No parsed in response")

	pd := m["parsed"].(map[string]any)

	assert.Contains(t, pd, "title")
	assert.Contains(t, pd, "header")
	assert.Contains(t, pd, "footer")
	assert.Contains(t, pd, "page_html")
	assert.Contains(t, pd, "page_markdown")
	assert.Contains(t, pd, "description")
	assert.Contains(t, pd, "keywords")
	assert.Contains(t, pd, "full_text")
	assert.Contains(t, pd, "social_links")
	assert.Contains(t, pd, "facebook_properties")
	assert.Contains(t, pd, "twitter_properties")
	assert.Contains(t, pd, "urls")
	assert.Contains(t, pd, "emails")
	assert.Contains(t, pd, "warnings")
}

func TestValidationError(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	np, _ := initScraper(t, net, host)

	resp, err := sendRequest(t, np, map[string]string{})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
