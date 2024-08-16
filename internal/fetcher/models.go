package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Represents data that has been gathered as a result
// of the fetching process.
type FetchData struct {
	Content        string
	StatusCode     int16
	Certificate    []byte
	Redirects      []string
	FinalUrl       string
	ResponseSize   int64
	ResponseTime   float64
	Headers        http.Header
	HeadlessUsed   bool
	RequestHeaders http.Header
	Encoding       string
	UserAgent      string
	RobotsTxt      *string
}

func FromCache(data map[string]string) FetchData {
	fetchData := FetchData{}
	fetchData.Content = data["content"]
	_, _ = fmt.Sscan(data["status_code"], &fetchData.StatusCode)
	fetchData.Redirects = strings.Split(data["redirects"], " ")
	_, _ = fmt.Sscan(data["response_size"], &fetchData.ResponseSize)
	_, _ = fmt.Sscan(data["response_time"], &fetchData.ResponseTime)
	fetchData.UserAgent = data["user_agent"]
	fetchData.FinalUrl = data["final_url"]
	fetchData.Encoding = data["encoding"]
	fetchData.Certificate = []byte(data["certificate"])
	fetchData.HeadlessUsed, _ = strconv.ParseBool(data["headless_used"])
	// TODO(nrydanov): Would nice to add error handling (see: #50)
	_ = json.Unmarshal([]byte(data["headers"]), &fetchData.Headers)
	return fetchData
}

func (fetchData FetchData) ToCache() map[string]string {
	headers, _ := json.Marshal(fetchData.Headers)
	reqHeaders, _ := json.Marshal(fetchData.RequestHeaders)
	cacheData := map[string]string{
		"content":         fetchData.Content,
		"status_code":     fmt.Sprint(fetchData.StatusCode),
		"certificate":     string(fetchData.Certificate),
		"redirects":       strings.Join(fetchData.Redirects, " "),
		"final_url":       fetchData.FinalUrl,
		"response_size":   fmt.Sprint(fetchData.ResponseSize),
		"response_time":   fmt.Sprint(fetchData.ResponseTime),
		"headers":         string(headers),
		"headless_used":   strconv.FormatBool(fetchData.HeadlessUsed),
		"request_headers": string(reqHeaders),
		"user_agent":      fetchData.UserAgent,
		"encoding":        fetchData.Encoding,
	}
	return cacheData
}
