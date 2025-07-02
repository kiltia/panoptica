package urls

import (
	"net/url"

	"crawler/pkg/models"
)

// ExtractUsefulUrls extracts unique useful URLs from a list of URLs.
func ExtractUsefulUrls(
	originURL *url.URL,
	urls []models.ScrapedURL,
) []models.ScrapedURL {
	filtered := make(map[string]models.ScrapedURL, len(urls))
	for _, url := range urls {
		if IsUseful(url, *originURL) {
			filtered[url.FinalURL] = url
		}
	}

	result := make([]models.ScrapedURL, 0, len(filtered))
	for _, value := range filtered {
		result = append(result, value)
	}
	return result
}
