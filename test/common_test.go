// Package tests contains integration tests for the Crawler.
package tests

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/network"
)

func TestSimple(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url": "www.apple.com",
			},
		})
		require.NoError(t, err)
		body, _ := readBodyToMap(resp.Body)
		assert.Equal(
			t,
			http.StatusOK,
			resp.StatusCode,
			fmt.Errorf(
				"Unexpected status code: %d, body: %s",
				resp.StatusCode,
				body,
			),
		)
	}
}

func TestHeadless(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url":              "apple.com",
				"headless_browser": "true",
			},
		})
		require.NoError(t, err)

		r, err := readBodyToMap(resp.Body)
		require.NoError(t, err)

		keys := slices.Collect(maps.Keys(r))

		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Contains(
			t,
			r,
			"headless_used",
			fmt.Sprintf("Only %v are present", keys),
		)
		assert.Equal(t, true, r["headless_used"])
	}
}

func TestScraperResponseStruct(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for i, p := range []nat.Port{sp, ep} {
		t.Logf("Test %d", i)
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url": "apple.com",
			},
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)

		m, err := readBodyToMap(resp.Body)
		require.NoError(t, err)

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
		assert.Contains(t, m, "parsed", "No parsed in response")

		require.Contains(t, m, "parsed", "No parsed in response")

		pd := m["parsed"].(map[string]any)

		assert.Contains(t, pd, "header")
		assert.Contains(t, pd, "footer")
		assert.Contains(t, pd, "page_html")
		assert.Contains(t, pd, "page_markdown")
		assert.Contains(t, pd, "full_text")
		assert.Contains(t, pd, "social_links")
		assert.Contains(t, pd, "facebook_properties")
		assert.Contains(t, pd, "twitter_properties")
		assert.Contains(t, pd, "urls")
		assert.Contains(t, pd, "emails")
		assert.Contains(t, pd, "warnings")
	}
}

func TestValidationError(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args:     map[string]string{},
		})
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}

func TestPageCache(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	initMongo(t, net)
	sp, _ := initScraper(
		t,
		net,
		host,
		"ENABLE_CACHE",
		"true",
		"MONGODB_SERVICE_HOST",
		"orb-mongo",
		"MONGODB_USERNAME",
		"root",
		"MONGODB_PASSWORD",
		"example",
		"MONGODB_DATABASE",
		"crawler_cache",
	)
	ep, _ := initExecutor(t, net, host)

	_, err := sendRequest(t, RequestData{
		hostPort: sp,
		endpoint: "/parse",
		args: map[string]string{
			"url": "apple.com",
		},
	})
	require.NoError(t, err)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url": "apple.com",
			},
		})
		assert.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)

		m, err := readBodyToMap(resp.Body)
		require.NoError(t, err)

		assert.Equal(
			t,
			true,
			m["cache"].(map[string]any)["is_from_cache"],
			"Expected response from cache",
		)
	}
}

func TestRedirects(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)
	expectedChain := []any{
		"http://apple.com/",
		"http://aboba.com/",
		"http://www.apple.com/",
	}

	for _, p := range []nat.Port{sp, ep} {
		for _, mode := range []string{"false", "true", "smart"} {
			resp, err := sendRequest(t, RequestData{
				hostPort: p,
				endpoint: "/parse",
				args: map[string]string{
					"url":              "apple.com",
					"headless_browser": mode,
				},
			})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			m, err := readBodyToMap(resp.Body)
			require.NoError(t, err)

			require.Contains(t, m, "redirect_chain")

			assert.Equal(
				t,
				expectedChain,
				m["redirect_chain"],
				"Wrong redirect chain for %s API",
				mode,
			)
		}
	}
}

func TestMirror(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	responses := []any{}

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url": "apple.com",
			},
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		m, err := readBodyToMap(resp.Body)
		require.NoError(t, err)

		delete(m, "response_size")
		delete(m, "response_time")

		responses = append(responses, m)
	}

	assert.Equal(t, responses[0], responses[1])
}

func TestParseFlags(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url":            "ibm.com",
				"parse_markdown": "true",
				"parse_emails":   "true",
			},
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		m, err := readBodyToMap(resp.Body)
		require.NoError(t, err)
		require.Contains(t, m, "parsed")
		assert.Contains(t, m["parsed"].(map[string]any), "page_markdown")
		assert.NotEmpty(t, m["parsed"].(map[string]any)["page_markdown"])
		assert.Contains(t, m["parsed"].(map[string]any), "emails")
		assert.NotEmpty(t, m["parsed"].(map[string]any)["emails"])
	}
}

func TestUnexpectedArgument(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/parse",
			args: map[string]string{
				"url":   "ibm.com",
				"aboba": "wtf",
			},
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}

func TestUnexpectedEndpoint(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, RequestData{
			hostPort: p,
			endpoint: "/aboba",
			args: map[string]string{
				"url":            "ibm.com",
				"parse_markdown": "true",
				"parse_emails":   "true",
			},
		})
		require.NoError(t, err)
		respBody, _ := readBodyToMap(resp.Body)
		assert.Equal(
			t,
			http.StatusNotFound,
			resp.StatusCode,
			fmt.Sprintf("Unexpected status code, response body: %v", respBody),
		)
	}
}
