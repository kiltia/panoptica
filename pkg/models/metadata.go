package models

import (
	"fmt"

	"crawler/pkg/errors"
)

type Metadata interface {
	GetTable() string
	InsertQuery() string
	QueryParams() []any
}

// Per-URL metadata that gets printed to logs whenever request finishes.
type UrlMetadata struct {
	OriginalUrl     string           `json:"original_url"`
	FinalUrl        string           `json:"final_url"`
	Status          int16            `json:"status"`
	ResponseSize    int64            `json:"response_size"`
	ResponseTime    float64          `json:"response_time"`
	ErrorReason     string           `json:"error_reason"`
	ErrorType       errors.ErrorType `json:"error_type"`
	ErrorCode       errors.ErrorCode `json:"error_code"`
	HeadlessUsed    bool             `json:"headless_used"`
	HtmlTitle       string           `json:"html_title"`
	UrlCount        int              `json:"url_count"`
	RedirectChain   []string         `json:"redirect_chain"`
	TriedUrlOptions []string         `json:"tried_url_options"`
	Instagram       []string         `json:"instagram"`
	LinkedIn        []string         `json:"linkedin"`
	Facebook        []string         `json:"facebook"`
	YouTube         []string         `json:"youtube"`
	Twitter         []string         `json:"twitter"`
	Pinterest       []string         `json:"pinterest"`
	TikTok          []string         `json:"tiktok"`
}

const urlInsertQuery = `
    INSERT INTO %s (
        original_url, final_url, status, response_size, response_time,
        error_reason, error_type, error_code, headless_used,
        html_title, url_count, redirect_chain, tried_url_options,
        instagram, linkedin, facebook, youtube, twitter, pinterest, tiktok,
        timestamp, source_type, origin
    )
    VALUES (
        ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
        ?, ?, ?, ?, ?, ?, now(), 'direct', ''
    )
`

func (md UrlMetadata) GetTable() string {
	return "url_metadata"
}

func (md UrlMetadata) InsertQuery() string {
	return fmt.Sprintf(
		urlInsertQuery,
		md.GetTable(),
	)
}

func (md UrlMetadata) QueryParams() []any {
	return []any{
		md.OriginalUrl, md.FinalUrl, md.Status, md.ResponseSize,
		md.ResponseTime, md.ErrorReason, md.ErrorType, md.ErrorCode,
		md.HeadlessUsed, md.HtmlTitle, md.UrlCount, md.RedirectChain,
		md.TriedUrlOptions, md.Instagram, md.LinkedIn, md.Facebook,
		md.YouTube, md.Twitter, md.Pinterest, md.TikTok,
	}
}

// Per-domain metadata that gets printed to logs whenever request finishes.
type DomainMetadata struct {
	Domain      string           `json:"domain"`
	RobotsTxt   string           `json:"robots_txt"`
	Certificate *CertificateInfo `json:"certificate"`
}

const domainInsertQuery = `
    INSERT INTO %s VALUES (
        ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
        ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
        ?, ?, ?, ?, ?, now(), 'direct', ''
    )
`

const domainInsertQueryNoCertificate = `
    INSERT INTO %s
        (domain, robots_txt, timestamp, source_type, origin)
    VALUES
        (?, ?, now(), 'direct', '')
`

func (md DomainMetadata) GetTable() string {
	return "domain_metadata"
}

func (md DomainMetadata) InsertQuery() string {
	if md.Certificate == nil {
		return fmt.Sprintf(
			domainInsertQueryNoCertificate,
			md.GetTable(),
		)
	}
	return fmt.Sprintf(
		domainInsertQuery,
		md.GetTable(),
	)
}

func (md DomainMetadata) QueryParams() []any {
	fields := []any{md.Domain, md.RobotsTxt}
	if md.Certificate == nil {
		return fields
	}

	fields = append(fields, []any{
		md.Certificate.SerialNumber,
		md.Certificate.NotBefore,
		md.Certificate.NotAfter,
		md.Certificate.Subject.CommonName,
		md.Certificate.Subject.SerialNumber,
		md.Certificate.Subject.LocalityName,
		md.Certificate.Subject.StateOrProvinceName,
		md.Certificate.Subject.OrganizationName,
		md.Certificate.Subject.OrganizationUnitName,
		md.Certificate.Subject.Name,
		md.Certificate.Subject.Surname,
		md.Certificate.Subject.GivenName,
		md.Certificate.Subject.Initials,
		md.Certificate.Subject.GenerationQualifier,
		md.Certificate.Subject.Title,
		md.Certificate.Subject.CountryName,
		md.Certificate.Subject.Pseudonym,
		md.Certificate.Subject.DomainComponent,
		md.Certificate.Subject.EmailAddress,
		md.Certificate.Subject.BusinessCategory,
		md.Certificate.Subject.JurisdictionCountryName,
		md.Certificate.Subject.JurisdictionStateOrProvinceName,
		md.Certificate.Subject.OrganizationalUnitName,
		md.Certificate.Subject.StreetAddress,
		md.Certificate.Subject.PostalCode,
		md.Certificate.Subject.Other,
		md.Certificate.Subject.Duplicated,
		md.Certificate.AltNameDns,
		md.Certificate.AltNameOther,
	}...)
	return fields
}
