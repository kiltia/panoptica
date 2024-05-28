package dto

import (
	"encoding/json"
	"time"

	"crawler/internal/config"
)

/*
The main Crawler response that a client should expect to get from it.
*/
type CrawlerResponse struct {
	OriginalUrl string         `json:"original_url"`
	Request     CrawlerRequest `json:"request"`
	Cache       CacheInfo      `json:"cache"`
	// Parser string // NOTE(evgenymng): redundant
	FinalUrl         string             `json:"final_url"`
	Status           *int16             `json:"status"`
	ResponseSize     *int               `json:"response_size"`
	Headers          *map[string]string `json:"headers"`
	Encoding         *string            `json:"encoding"`
	Certificate      *CertificateInfo   `json:"certificate"`
	HeadlessUsed     bool               `json:"headless_used"`
	RequestUserAgent string             `json:"request_user_agent"`
	Error            *ErrorInfo         `json:"error"`
	Parsed           *ParsedData        `json:"parsed"`
	TriedUrlOptions  []string           `json:"tried_url_options"`
}

/*
The actual data that was parsed from the page.
*/
type ParsedData struct {
	Title       *string        `json:"title"`
	Header      *string        `json:"header"`
	Footer      *string        `json:"footer"`
	PageHtml    string         `json:"page_html"`
	Description *string        `json:"description"`
	Keywords    *[]string      `json:"keywords"`
	FullText    string         `json:"full_text"`
	Urls        []CrawlerUrl   `json:"urls"`
	Emails      []string       `json:"emails"`   // NOTE(evgenymng): what's that for?
	Warnings    map[string]any `json:"warnings"` // NOTE(evgenymng): what's that for?
}

type CrawlerUrl struct {
	Original   string        `json:"original"`
	URL        string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText string        `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}

type FacebookProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type TwitterProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

/*
Additional information sent on error.
*/
type ErrorInfo struct {
	ErrorType string         `json:"error_type"`
	Code      string         `json:"timed_out"`
	Reason    string         `json:"reason"`
	ErrorRepr *string        `json:"error_repr"`
	Context   map[string]any `json:"context"` // NOTE(evgenymng): not sure about the type
}

/*
SSL certificate information.
*/
type CertificateInfo struct {
	SerialNumber string     `json:"serial_number"`
	NotBefore    string     `json:"not_before"`
	NotAfter     string     `json:"not_after"`
	Subject      Subject    `json:"subject"`
	AltNameDns   []string   `json:"alt_name_dns"`
	AltNameOther [][]string `json:"alt_name_other"`
}

/*
SSL certificate subject.
*/
type Subject struct {
	CommonName                      *string    `json:"common_name"`
	SerialNumber                    *string    `json:"serial_number"`
	LocalityName                    *string    `json:"locality_name"`
	StateOrProvinceName             *string    `json:"state_or_province_name"`
	OrganizationName                *string    `json:"organization_name"`
	OrganizationUnitName            *string    `json:"organization_unit_name"`
	Name                            *string    `json:"name"`
	Surname                         *string    `json:"surname"`
	GivenName                       *string    `json:"given_name"`
	Initials                        *string    `json:"initials"`
	GenerationQualifier             *string    `json:"generation_qualifier"`
	Title                           *string    `json:"title"`
	CountryName                     *string    `json:"country_name"`
	Pseudonym                       *string    `json:"pseudonym"`
	DomainComponent                 *string    `json:"domain_component"`
	EmailAddress                    *string    `json:"email_address"`
	BusinessCategory                *string    `json:"business_category"`
	JurisdictionCountryName         *string    `json:"jurisdiction_country_name"`
	JurisdictionStateOrProvinceName *string    `json:"jurisdiction_state_or_province_name"`
	OrganizationalUnitName          *string    `json:"organizational_unit_name"`
	Other                           [][]string `json:"other"`
	Duplicated                      []string   `json:"duplicated"`
}

func (r *CrawlerRequest) UnmarshalJSON(data []byte) error {
	type Alias CrawlerRequest
	aux := &struct {
		Mode                  *string  `json:"mode"`
		HeadlessBrowser       *string  `json:"headless_browser"`
		ModelThreshold        *float64 `json:"model_threshold" binding:"omitempty,min=0,max=1"`
		HeadlessRandomPercent *int     `json:"headless_random_percent" binding:"omitempty,min=0,max=100"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	// handle default values
	if aux.HeadlessBrowser == nil {
		r.HeadlessBrowser = "smart"
	}
	if aux.ModelThreshold == nil {
		r.ModelThreshold = config.AppConfig.Crawler.ModelThreshold
	}
	if aux.HeadlessRandomPercent == nil {
		r.HeadlessRandomPercent = 50
	}

	return nil
}

/*
The query parameters, which are sent to the Crawler.
*/
type CrawlerRequest struct {
	ApiKey string `json:"api_key" form:"api_key" binding:"required"`
	Url    string `json:"url"     form:"url"     binding:"required"`

	// Add debug information to json response.
	Debug bool `json:"debug" form:"debug"`

	// Set rotation mode (rotate or keep). Default is rotate.
	// Mode string `json:"mode" form:"tag"` // NOTE(evgenymng): prob not used

	// Try to get the page version with this tag; if none found, get fresh
	// page version from ms (and cache it with this tag). Should be used
	// with [service] and [mode] parameters.
	Tag *string `json:"tag" form:"tag"`

	// Case-insensitive alias for the service making a query.
	// Should be used with [tag], otherwise ignored.
	Service *string `json:"service" form:"service"`

	// Refresh cached version; works with tag (rewrites cached version with
	// the one got from the ms).
	ForceRefresh bool `json:"force_refresh" form:"force_refresh"`

	// Don't return full response, only listed fields.
	Fields *[]string `json:"field" form:"field"` // TODO(evgenymng): implement

	// Don't try to download page if it's not already in the cache.
	ReadOnly bool `json:"read_only" form:"read_only"`

	// Parser (selectolax or lxml).
	// Parser string `json:"parser" form:"parser"` // NOTE(evgenymng): prob don't need this

	// Headless browser mode (false, true, smart, random).
	HeadlessBrowser string `json:"headless_browser" form:"headless_browser"` // TODO(evgenymng): as enum

	// Useful urls threshold for smart headless mode.
	ModelThreshold float64 `json:"model_threshold" form:"model_threshold" binding:"omitempty,min=0,max=1"`

	// The probability of headless kicking in, in the random mode.
	HeadlessRandomPercent int `json:"headless_random_percent" form:"headless_random_percent" binding:"omitempty,min=0,max=100"`

	// Retry timeouts (with headless, then with fake user-agent).
	SmartRetries bool `json:"smart_retries" form:"smart_retries"`

	// Force skip robots.txt check.
	SkipRobotsCheck bool `json:"skip_robots_check" form:"skip_robots_check"`

	// Masquerade as a regular browser client, not as "orbbot".
	// Only for headless mode, debug purposes only.
	FakeUserAgent bool `json:"fake_user_agent" form:"fake_user_agent"` // NOTE(evgenymng): should make this for any mode

	// Sleep this number of seconds after completing query,
	// debug purposes only.
	DebugSleep *int `json:"debug_sleep" form:"debug_sleep" binding:"omitempty,min=0,max=100"`
}

/*
Information about the cache usage.
*/
type CacheInfo struct {
	IsFromCache  bool       `json:"is_from_cache"`
	LastModified *time.Time `json:"last_modified"`
	Expires      *time.Time `json:"expires"`
	// NOTE(evgenymng): what's that for?
	// Expiration *time.Time `json:"expiration"`
}
