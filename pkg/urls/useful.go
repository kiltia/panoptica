package urls

import (
	"net/url"

	"crawler/pkg/dto"

	"github.com/temoto/robotstxt"
)

func ExtractUsefulUrls(originUrl *url.URL, urls []dto.ScrapedUrl) []string {
	filtered := make(map[string]struct{}, len(urls))
	for _, url := range urls {
		if url.IsUseful(*originUrl) {
			filtered[url.FinalUrl] = struct{}{}
		}
	}

	result := make([]string, 0, len(filtered))
	for key := range filtered {
		result = append(result, key)
	}
	return result
}

func RemoveUnallowedUrls(urls []string, g *robotstxt.Group) []string {
	filtered := make(map[string]struct{}, len(urls))
	for _, url := range urls {
		if g.Test(url) {
			filtered[url] = struct{}{}
		}
	}

	result := make([]string, 0, len(filtered))
	for key := range filtered {
		result = append(result, key)
	}
	return result
}
