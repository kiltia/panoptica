package llm

import (
	"context"

	"crawler/pkg/models"
)

func CreateChunkStream(
	ctx context.Context,
	responses []models.ScrapeResponse,
	chunkSize int,
) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var content []byte
		for _, r := range responses {
			content = append(content, r.Parsed.FullText...)
		}
		for i := 0; i < len(content); i += chunkSize {
			out <- string(content[i:min(i+chunkSize, len(content))])
		}
	}()
	return out
}
