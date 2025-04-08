package certparser

import (
	"crypto/x509/pkix"

	"crawler/pkg/dto"
	"crawler/pkg/util"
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
) *dto.CertificateSubject {
	knownFields, others, duplicate := cparser.parseSubjectNames(
		subj.Names,
	)
	return &dto.CertificateSubject{
		CommonName: util.GetOrNil(knownFields,
			"commonName",
		),
		SerialNumber: util.GetOrNil(
			knownFields,
			"serialNumber",
		),
		LocalityName: util.GetOrNil(
			knownFields,
			"localityName",
		),
		StateOrProvinceName: util.GetOrNil(
			knownFields,
			"stateOrProvinceName",
		),
		OrganizationName: util.GetOrNil(
			knownFields,
			"organizationName",
		),
		OrganizationUnitName: util.GetOrNil(
			knownFields,
			"organizationUnitName",
		),
		CountryName: util.GetOrNil(
			knownFields,
			"countryName",
		),
		BusinessCategory: util.GetOrNil(
			knownFields,
			"businessCategory",
		),
		StreetAddress: util.GetOrNil(
			knownFields,
			"streetAddress",
		),
		PostalCode: util.GetOrNil(
			knownFields,
			"postalCode",
		),
		JurisdictionCountryName: util.GetOrNil(
			knownFields,
			"jurisdictionCountryName",
		),
		JurisdictionStateOrProvinceName: util.GetOrNil(
			knownFields,
			"jurisdictionStateOrProvinceName",
		),
		EmailAddress: util.GetOrNil(
			knownFields,
			"emailAddress",
		),
		DomainComponent: util.GetOrNil(
			knownFields,
			"domainComponent",
		),
		Title: util.GetOrNil(knownFields, "title"),
		GenerationQualifier: util.GetOrNil(
			knownFields,
			"generationQualifier",
		),
		Name: util.GetOrNil(knownFields, "name"),
		Surname: util.GetOrNil(
			knownFields,
			"surname",
		),
		GivenName: util.GetOrNil(
			knownFields,
			"givenName",
		),
		Initials: util.GetOrNil(
			knownFields,
			"initials",
		),
		Other:      others,
		Duplicated: duplicate,
	}
}
