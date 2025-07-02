package certparser

import (
	"crypto/x509/pkix"

	"crawler/pkg/models"
	ft "crawler/pkg/util/functools"
)

func (cparser *CertificateParser) parseSubjectNames(
	names []pkix.AttributeTypeAndValue,
) (map[string]string, [][]string, []string) {
	knownFields := make(map[string]string)
	others := make([][]string, 0)
	duplicate := make([]string, 0)
	for _, name := range names {
		nameType := name.Type.String()
		if value, ok := name.Value.(string); ok {
			oidVal, keyKnown := cparser.oidToSubjectNameMap[nameType]
			if keyKnown {
				_, valueExist := knownFields[oidVal]
				if valueExist {
					duplicate = append(duplicate, value)
				} else {
					knownFields[oidVal] = value
				}
			} else {
				others = append(others, []string{nameType, value})
			}
		}
	}
	return knownFields, others, duplicate
}

func (cparser *CertificateParser) parseSubject(
	subj pkix.Name,
) *models.CertificateSubject {
	knownFields, others, duplicate := cparser.parseSubjectNames(
		subj.Names,
	)
	return &models.CertificateSubject{
		CommonName: ft.GetOrNil(knownFields,
			"commonName",
		),
		SerialNumber: ft.GetOrNil(
			knownFields,
			"serialNumber",
		),
		LocalityName: ft.GetOrNil(
			knownFields,
			"localityName",
		),
		StateOrProvinceName: ft.GetOrNil(
			knownFields,
			"stateOrProvinceName",
		),
		OrganizationName: ft.GetOrNil(
			knownFields,
			"organizationName",
		),
		OrganizationUnitName: ft.GetOrNil(
			knownFields,
			"organizationUnitName",
		),
		CountryName: ft.GetOrNil(
			knownFields,
			"countryName",
		),
		BusinessCategory: ft.GetOrNil(
			knownFields,
			"businessCategory",
		),
		StreetAddress: ft.GetOrNil(
			knownFields,
			"streetAddress",
		),
		PostalCode: ft.GetOrNil(
			knownFields,
			"postalCode",
		),
		JurisdictionCountryName: ft.GetOrNil(
			knownFields,
			"jurisdictionCountryName",
		),
		JurisdictionStateOrProvinceName: ft.GetOrNil(
			knownFields,
			"jurisdictionStateOrProvinceName",
		),
		EmailAddress: ft.GetOrNil(
			knownFields,
			"emailAddress",
		),
		DomainComponent: ft.GetOrNil(
			knownFields,
			"domainComponent",
		),
		Title: ft.GetOrNil(knownFields, "title"),
		GenerationQualifier: ft.GetOrNil(
			knownFields,
			"generationQualifier",
		),
		Name: ft.GetOrNil(knownFields, "name"),
		Surname: ft.GetOrNil(
			knownFields,
			"surname",
		),
		GivenName: ft.GetOrNil(
			knownFields,
			"givenName",
		),
		Initials: ft.GetOrNil(
			knownFields,
			"initials",
		),
		Other:      others,
		Duplicated: duplicate,
	}
}
