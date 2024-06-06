package fetcher

// Represents data that has been gathered as a result
// of the fetching process.
type FetchData struct {
	Content    string `json:"content"`
	StatusCode int    `json:"status_code"`
}
