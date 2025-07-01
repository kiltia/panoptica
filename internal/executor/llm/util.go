package llm

import (
	"context"

	"crawler/pkg/dto"
)

func CreateChunkStream(
	ctx context.Context,
	responses []dto.ScrapeResponse,
	chunkSize int,
) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, r := range responses {
			asRune := []rune(r.Parsed.FullText)
			for i := 0; i < len(asRune); i += chunkSize {
				chunk := asRune[i:min(i+chunkSize, len(asRune))]
				out <- string(chunk)
			}
		}
	}()
	return out
}
