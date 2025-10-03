package scraper

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

func TestIntoRestyRequest(t *testing.T) {
	r := ScrapeRequest{
		URL:             "https://google.com",
		Fields:          []string{"title", "description"},
		Tag:             "test",
		Mode:            ModeHeadless,
		SkipRobotsCheck: true,
		ForceRefresh:    true,
		ParseMarkdown:   true,
		ParseEmails:     true,
		DebugSleep:      1,
	}

	client := resty.New()

	request, err := r.AsRestyRequest(client)

	require.NoError(t, err)
	assert.Equal(t, "https://google.com", request.QueryParams.Get("url"))
	assert.Equal(t, string("2"), request.QueryParams.Get("headless_mode"))
	assert.Equal(t, "true", request.QueryParams.Get("skip_robots_check"))
	assert.Equal(t, "true", request.QueryParams.Get("force_refresh"))
	assert.Equal(t, "true", request.QueryParams.Get("parse_markdown"))
	assert.Equal(t, "true", request.QueryParams.Get("parse_emails"))
	assert.Equal(t, "1", request.QueryParams.Get("debug_sleep"))
}
