package metadata

import (
	"fmt"

	"crawler/internal/config"
	"crawler/internal/errors"
)

// Per-URL metadata that gets printed to logs whenever request finishes.
type FullParseUrlMetadata struct {
	OriginalUrl         string           `json:"original_url"`
	FinalUrl            string           `json:"final_url"`
	Status              int16            `json:"status"`
	ResponseSize        int64            `json:"response_size"`
	ResponseTime        float64          `json:"response_time"`
	ErrorReason         string           `json:"error_reason"`
	ErrorType           errors.ErrorType `json:"error_type"`
	ErrorCode           errors.ErrorCode `json:"error_code"`
	HeadlessUsed        bool             `json:"headless_used"`
	HtmlTitle           string           `json:"html_title"`
	UrlCount            int              `json:"url_count"`
	RedirectChain       []string         `json:"redirect_chain"`
	TriedUrlOptions     []string         `json:"tried_url_options"`
	FacebookTitle       string           `json:"facebook_title"`
	FacebookDescription string           `json:"facebook_description"`
	TwitterTitle        string           `json:"twitter_title"`
	TwitterDescription  string           `json:"twitter_description"`
}

const urlInsertQuery = `
    INSERT INTO %s (
        original_url, final_url, status, response_size, response_time,
        error_reason, error_type, error_code, headless_used,
        html_title, url_count, redirect_chain, tried_url_options,
        facebook_title, facebook_description, twitter_title, twitter_description,
        timestamp, source_type, origin
    )
    VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), 'direct', '')
`

func (md FullParseUrlMetadata) InsertQuery() string {
	return fmt.Sprintf(
		urlInsertQuery,
		config.AppConfig.Metadata.UrlMetadataTable,
	)
}

func (md FullParseUrlMetadata) QueryParams() []any {
	return []any{
		md.OriginalUrl, md.FinalUrl, md.Status, md.ResponseSize,
		md.ResponseTime, md.ErrorReason, md.ErrorType, md.ErrorCode,
		md.HeadlessUsed, md.HtmlTitle, md.UrlCount, md.RedirectChain,
		md.TriedUrlOptions, md.FacebookTitle, md.FacebookDescription,
		md.TwitterTitle, md.TwitterDescription,
	}
}
