package metadata

import (
	"fmt"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser/certparser"
)

// Per-domain metadata that gets printed to logs whenever request finishes.
type FullParseDomainMetadata struct {
	Domain      string                      `json:"domain"`
	RobotsTxt   string                      `json:"robots_txt"`
	Certificate *certparser.CertificateInfo `json:"certificate"`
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

func (md FullParseDomainMetadata) InsertQuery() string {
	if md.Certificate == nil {
		return fmt.Sprintf(
			domainInsertQueryNoCertificate,
			config.C.Metadata.DomainMetadataTable,
		)
	}
	return fmt.Sprintf(
		domainInsertQuery,
		config.C.Metadata.DomainMetadataTable,
	)
}

func (md FullParseDomainMetadata) QueryParams() []any {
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
