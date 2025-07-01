package urls

import (
	"net/url"

	"crawler/pkg/dto"
)

// Extracts unique useful URLs from a list of URLs.
func ExtractUsefulUrls(
	originUrl *url.URL,
	urls []dto.ScrapedUrl,
) []dto.ScrapedUrl {
	filtered := make(map[string]dto.ScrapedUrl, len(urls))
	for _, url := range urls {
		if url.IsUseful(*originUrl) {
			filtered[url.FinalUrl] = url
		}
	}

	result := make([]dto.ScrapedUrl, 0, len(filtered))
	for _, value := range filtered {
		result = append(result, value)
	}
	return result
}
