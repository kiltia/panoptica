// Package cert contains the models for the certificates.
package cert

// CertificateInfo contains SSL certificate information.
type CertificateInfo struct {
	SerialNumber string             `json:"serial_number"`
	NotBefore    string             `json:"not_before"`
	NotAfter     string             `json:"not_after"`
	Subject      CertificateSubject `json:"subject"`
	AltNameDNS   []string           `json:"alt_name_dns"`
	AltNameOther [][]string         `json:"alt_name_other"`
}

// CertificateSubject contains SSL certificate subject information.
type CertificateSubject struct {
	// NOTE(sokunkov): About field duplicated: It seems to me that this is an inherently
	// bad decision: just making an array of values, without taking into account the name of the parameters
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
	StreetAddress                   *string    `json:"street_address"`
	PostalCode                      *string    `json:"postal_code"`
	Other                           [][]string `json:"other"`
	Duplicated                      []string   `json:"duplicated"`
}
