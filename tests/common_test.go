// Package tests contains integration tests for the Crawler.
package tests

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/network"
)

func sendRequest(
	t *testing.T,
	hostPort nat.Port,
	args map[string]string,
) (*http.Response, error) {
	client := http.Client{Timeout: 30 * time.Second}

	u := url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%s", hostPort.Port()),
		Path:   "/parse",
	}

	q := u.Query()

	for k, v := range args {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	t.Log("Sending query", u.String())

	r, _ := http.NewRequest("GET", u.String(), nil)

	return client.Do(r)
}

func TestSimple(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, p, map[string]string{
			"url": "www.apple.com",
		})
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	}

}

func TestHeadless(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, p, map[string]string{
			"url":              "apple.com",
			"headless_browser": "true",
		})
		assert.NoError(t, err)

		r, _ := readBodyToMap(resp.Body)

		keys := slices.Collect(maps.Keys(r))

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(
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

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, p, map[string]string{
			"url": "apple.com",
		})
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

}

func TestValidationError(t *testing.T) {
	ctx := context.Background()
	net, _ := network.New(ctx)
	host, _ := initFakeServer(t, net)
	sp, _ := initScraper(t, net, host)
	ep, _ := initExecutor(t, net, host)

	for _, p := range []nat.Port{sp, ep} {
		resp, err := sendRequest(t, p, map[string]string{})
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}

// func TestPolite(t *testing.T) {
// 	ctx := context.Background()
// 	net, _ := network.New(ctx)
// 	initRedis(t, net)
// 	initMongo(t, net)
// 	initScraper(t, net)
// 	p, _ := initExecutor(t, net)

// 	urls := []string{
// 		"https://apple.com",
// 		"apple.com/privacy",
// 		"https://apple.com/legal",
// 		"https://apple.com/terms",
// 		"https://apple.com/privacy",
// 		"https://google.com",
// 		"https://ibm.com",
// 		"www.ibm.com/contact",
// 	}

// 	inputCh := make(chan string)
// 	outputCh := make(chan struct {
// 		err  error
// 		resp *http.Response
// 	})

// 	go func() {
// 		wg := sync.WaitGroup{}
// 		for range len(urls) {
// 			wg.Add(1)
// 			go func() {
// 				client := http.Client{Timeout: TestTimeout}
// 				defer wg.Done()
// 				for url := range inputCh {
// 					_, _ = client.Get(
// 						"http://127.0.0.1:8080/parse?debug_sleep=10&polite=true&url=" + url,
// 					)
// 				}
// 			}()
// 		}
// 		wg.Wait()
// 		close(outputCh)
// 	}()

// 	for _, url := range urls {
// 		inputCh <- url
// 	}
// 	close(inputCh)

// 	db := redis.NewClient(&redis.Options{
// 		Addr: fmt.Sprintf("127.0.0.1:%s", r.Redis.GetPort("6379/tcp")),
// 	})

// 	time.Sleep(5 * time.Second)

// 	active, err := db.SMembers(context.TODO(), "crawling:active").Result()
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	c1 := 0
// 	c2 := 0
// 	for _, url := range active {
// 		if strings.Contains(url, "apple") {
// 			c1 += 1
// 		}
// 		if strings.Contains(url, "ibm") {
// 			c2 += 1
// 		}
// 	}
// 	assert.Equal(t, 1, c1)
// 	assert.Equal(t, 1, c2)

// 	for msg := range outputCh {
// 		assert.Equal(t, http.StatusOK, msg.resp.StatusCode)
// 		assert.Nil(t, msg.err)
// 	}
// }

// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣀⣀⡀⢠⣀⠀⠀⠀⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣤⣶⣾⢟⣤⣈⠉⠙⠺⣍⠛⠷⣯⣑⡒⠀⠢⣄⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣠⠶⠋⢉⣁⡀⠀⠈⠁⠈⠉⢁⣀⠈⠓⠦⣈⠻⣿⠲⠤⣀⠙⢦⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣰⠟⠁⠀⠀⠀⠀⠀⡀⠀⠀⠀⠀⠀⠈⠀⠀⠀⠀⢀⡉⠲⣄⡈⠑⠦⣷⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣾⢧⠖⠀⠀⠀⠀⠀⠀⠈⠑⠀⠀⠀⠐⡄⠀⠀⠀⠀⠀⠙⠢⡀⠈⠲⠀⠀⠉⠓⢲⣤⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣸⣷⣾⠰⡀⠀⠀⠀⠀⠂⠀⠀⠈⠒⠦⡀⠀⠀⠀⠀⠀⠀⠀⠀⠉⠒⠄⠀⠒⠐⠒⢤⠙⠂⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⡿⣶⣦⢂⠘⠘⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠲⡀⠐⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⣿⢏⠁⢹⣯⣻⣧⠀⠙⣇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠆⠀⠀⠀⠀⠀⠀⠁⠒⠶⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣸⣯⣿⠂⠀⢻⣳⡝⠷⣄⡈⢱⡘⡂⢀⣀⠄⠀⠀⡀⠀⠀⠘⢂⣀⠲⠖⠀⣀⡀⠀⠀⢰⡆⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣾⡇⠀⠀⠈⠓⠙⢲⣬⡙⠲⣝⣮⡙⠻⣷⣂⠀⣈⠂⠤⢄⡀⠈⠙⠒⢖⡒⠹⣯⡀⢬⠇⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣸⣿⣿⣷⣯⡴⠀⠀⠀⡀⠀⠛⢿⣿⡷⣽⣒⡬⠯⢝⣛⠷⠢⢴⠦⠄⡀⠨⢈⣩⣽⡟⣿⣾⡆⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⢿⡶⢿⠟⠱⠁⠀⠀⣽⡦⠤⢤⣝⠿⣷⣦⣉⡓⣀⢍⡙⣷⣄⡴⠛⣡⡖⠋⡙⢿⣇⣿⠏⠇⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⡿⣛⣤⠀⠀⠀⠀⠈⣯⣶⣦⣌⣋⢈⣉⣩⣿⣿⣿⣿⣿⣾⣤⣴⣷⣶⣷⣿⢸⣿⣋⡔⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⣷⢹⡿⠀⠀⠀⠀⠀⠙⠻⣿⣿⣿⣿⣿⣿⣿⣿⡿⣿⣿⣿⣿⣿⣿⡿⣿⠏⢸⣿⣿⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⡾⢷⣤⠀⠀⠀⠀⠀⠀⠈⠉⠉⣹⣿⣿⣿⣯⠀⠸⣿⣿⣿⠿⢶⣞⣵⠀⡼⢹⡟⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢳⡬⢿⡆⠀⠀⠀⠀⠀⠀⠀⠛⠋⢻⢇⣿⣯⡄⠀⣉⠻⠽⠛⠛⠉⠀⢰⡷⣾⠇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢋⡾⣷⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⣿⣿⢹⡀⠀⣿⣦⠀⠀⠀⣀⣶⠟⣰⡟⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣠⣴⣾⡇⣷⠀⠀⠀⠀⠀⠀⠀⠀⠀⣾⣟⣷⠀⠁⠀⢸⣿⡆⠀⢀⡽⠋⢰⡿⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣀⣤⣶⣿⣿⣿⣿⡇⢹⣷⡀⠀⠀⠀⠀⠀⣀⡄⣻⠻⡿⢿⣖⣷⡟⠨⢿⣦⡬⠁⠀⢻⡧⣤⣀⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣀⣀⣤⣤⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⢻⣷⡄⠀⠀⢀⣰⠏⢸⠯⠤⠾⢀⣿⠏⠀⠀⠀⠻⣄⠀⡀⣼⠇⠀⠈⠉⠙⠳⠶⢤⣄⣀⡀⠀⠀⠀
// // ⠀⠀⠀⠀⠀⠀⢀⣀⣤⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⠀⠀⠻⣿⣤⠀⠈⠁⣤⡷⠶⠶⣤⣾⣷⠶⣶⣖⠿⣶⡌⡄⣸⣿⠀⠀⠀⠀⠀⠀⠀⠀⠀⠉⠉⠛⠳⠦
// // ⠀⠀⣀⣤⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠈⢿⣧⠀⠘⠁⠀⠀⠀⠰⣾⣿⡿⠿⠿⠟⠻⣷⣿⡏⢙⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⣶⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⠀⠀⠀⠀⠙⠷⣶⣤⡀⠀⠀⢸⣦⡡⠠⢄⣀⣠⠶⠋⢹⡇⢸⡏⠖⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡄⠀⠀⠀⠀⠀⠈⢻⣝⣠⣤⣾⣿⣿⣿⠾⠝⡏⠀⠀⠈⡇⠘⢱⡆⠀⠀⠀⠀⡀⠀⠀⠀⠀⠀⢀⣰
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠀⠀⠀⠀⠀⠉⢉⣿⣿⣭⡉⠀⠀⢰⠁⠀⠀⠀⣇⠀⢸⣷⠀⠀⠀⠘⠀⠀⠀⠀⠀⣶⣿⣿
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⠀⠀⠀⠀⠀⠀⣠⣾⣿⣿⣿⣿⣿⡷⣄⠁⠀⠀⠀⠀⣿⠀⢸⣯⡷⣶⡀⠀⠀⠀⠀⠀⣼⣿⣿⣿
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡀⠀⠀⢀⡴⠊⣇⠉⢻⣿⣿⣿⡟⠁⠈⠛⢦⡀⠀⠀⢻⠀⢸⣿⣿⣷⡏⠻⣆⠀⢠⣾⣿⣿⣿⣿
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠉⠀⠀⠿⠀⢠⣿⣿⣿⡐⠛⠉⠉⠉⠉⠃⠀⢸⡆⢸⣿⣿⣿⡷⣤⢹⣧⢀⣟⣿⣿⣿⣿
// // ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⠀⠀⠀⠀⠀⠀⢀⣿⣿⣿⣿⣷⠀⠀⠀⠀⠀⠀⠀⢸⡇⢸⣿⣿⣿⡏⣷⠞⠹⢿⣿⣿⣷⣯⣯
// func TestRude(t *testing.T) {
// 	r, err := SetupEnv(
// 		t,
// 		[]resourceName{Redis, Mongo, Scraper, Executor},
// 	)
// 	t.Cleanup(func() {
// 		r.Close(t)
// 	})
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	urls := []string{
// 		"https://apple.com",
// 		"apple.com/privacy",
// 		"https://apple.com/legal",
// 		"https://apple.com/terms",
// 		"https://apple.com/privacy",
// 		"https://google.com",
// 		"https://ibm.com",
// 		"www.ibm.com/contact",
// 	}

// 	inputCh := make(chan string)
// 	outputCh := make(chan struct {
// 		err  error
// 		resp *http.Response
// 	})

// 	client := http.Client{Timeout: TestTimeout}
// 	go func() {
// 		wg := sync.WaitGroup{}
// 		for range len(urls) {
// 			wg.Add(1)
// 			go func() {
// 				defer wg.Done()
// 				for url := range inputCh {
// 					_, _ = client.Get(
// 						"http://127.0.0.1:8080/parse?debug_sleep=5&url=" + url,
// 					)
// 				}
// 			}()
// 		}
// 		wg.Wait()
// 		close(outputCh)
// 	}()

// 	for _, url := range urls {
// 		inputCh <- url
// 	}
// 	close(inputCh)

// 	db := redis.NewClient(&redis.Options{
// 		Addr: fmt.Sprintf("127.0.0.1:%s", r.Redis.GetPort("6379/tcp")),
// 	})

// 	time.Sleep(5 * time.Second)

// 	active, err := db.SMembers(context.TODO(), "crawling:active").Result()
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	c1 := 0
// 	c2 := 0
// 	for _, url := range active {
// 		if strings.Contains(url, "apple") {
// 			c1 += 1
// 		}
// 		if strings.Contains(url, "ibm") {
// 			c2 += 1
// 		}
// 	}
// 	assert.Greater(t, c1, 1)
// 	assert.Greater(t, c2, 1)

// 	for msg := range outputCh {
// 		assert.Equal(t, http.StatusOK, msg.resp.StatusCode)
// 		assert.Nil(t, msg.err)
// 	}
// }
