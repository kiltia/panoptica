package cache

import "net/http"

type WebpageData struct {
	Url            string      `bson:"url,omitempty"`
	Content        []byte      `bson:"content,omitempty"`
	StatusCode     int16       `bson:"status_code,omitempty"`
	Certificate    []byte      `bson:"certificate,omitempty"`
	Redirects      []string    `bson:"redirects,omitempty"`
	ResponseSize   int64       `bson:"response_size,omitempty"`
	ResponseTime   float64     `bson:"response_time,omitempty"`
	Headers        http.Header `bson:"headers,omitempty"`
	HeadlessUsed   bool        `bson:"headless_used,omitempty"`
	RequestHeaders http.Header `bson:"request_headers,omitempty"`
	UserAgent      string      `bson:"user_agent,omitempty"`
	Encoding       string      `bson:"encoding,omitempty"`
}

type RobotsData struct {
	Url     string `bson:"url,omitempty"`
	Content string `bson:"content,omitempty"`
}
