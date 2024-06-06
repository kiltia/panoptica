package certparser

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"

	"crawler/internal/util"
)

type CertificateParser struct {
	OidSubjectAltName      asn1.ObjectIdentifier
	ExtensionsTagToNameMap map[int]string
	OidToNameSubjectMap    map[string]string
}

func NewCertificateParser() *CertificateParser {
	return &CertificateParser{
		OidSubjectAltName: asn1.ObjectIdentifier{2, 5, 29, 17},
		ExtensionsTagToNameMap: map[int]string{
			2: "DNS",
			6: "URI",
			7: "IP",
		},
		OidToNameSubjectMap: map[string]string{
			"2.5.4.41":                 "name",
			"2.5.4.4":                  "surname",
			"2.5.4.42":                 "givenName",
			"2.5.4.43":                 "initials",
			"2.5.4.12":                 "title",
			"2.5.4.44":                 "generationQualifier",
			"0.9.19200300.100.1.25":    "domainComponent",
			"1.2.840.113549.1.9.1":     "emailAddress",
			"1.3.6.1.4.1.311.60.2.1.2": "jurisdictionStateOrProvinceName",
			"1.3.6.1.4.1.311.60.2.1.3": "jurisdictionCountryName",
			"2.5.4.15":                 "businessCategory",
			"2.5.4.3":                  "commonName",
			"2.5.4.10":                 "organizationName",
			"2.5.4.11":                 "organizationUnitName",
			"2.5.4.8":                  "stateOrProvinceName",
			"2.5.4.7":                  "localityName",
			"2.5.4.5":                  "serialNumber",
			"2.5.4.6":                  "countryName",
			"2.5.4.9":                  "streetAddress",
			"2.5.4.17":                 "postalCode",
		},
	}
}

func (certificateParser *CertificateParser) ParseSubject(
	subject pkix.Name,
) *Subject {
	knownFields, others, duplicate := certificateParser.ParseCertificateSubjectNames(
		subject.Names,
	)
	return &Subject{
		CommonName: util.GetOrEmpty(knownFields,
			"commonName",
		),
		SerialNumber: util.GetOrEmpty(
			knownFields,
			"serialNumber",
		),
		LocalityName: util.GetOrEmpty(
			knownFields,
			"localityName",
		),
		StateOrProvinceName: util.GetOrEmpty(
			knownFields,
			"stateOrProvinceName",
		),
		OrganizationName: util.GetOrEmpty(
			knownFields,
			"organizationName",
		),
		OrganizationUnitName: util.GetOrEmpty(
			knownFields,
			"organizationUnitName",
		),
		CountryName: util.GetOrEmpty(
			knownFields,
			"countryName",
		),
		BusinessCategory: util.GetOrEmpty(
			knownFields,
			"businessCategory",
		),
		StreetAddress: util.GetOrEmpty(
			knownFields,
			"streetAddress",
		),
		PostalCode: util.GetOrEmpty(
			knownFields,
			"postalCode",
		),
		JurisdictionCountryName: util.GetOrEmpty(
			knownFields,
			"jurisdictionCountryName",
		),
		JurisdictionStateOrProvinceName: util.GetOrEmpty(
			knownFields,
			"jurisdictionStateOrProvinceName",
		),
		EmailAddress: util.GetOrEmpty(
			knownFields,
			"emailAddress",
		),
		DomainComponent: util.GetOrEmpty(
			knownFields,
			"domainComponent",
		),
		Title: util.GetOrEmpty(knownFields, "title"),
		GenerationQualifier: util.GetOrEmpty(
			knownFields,
			"generationQualifier",
		),
		Name: util.GetOrEmpty(knownFields, "name"),
		Surname: util.GetOrEmpty(
			knownFields,
			"surname",
		),
		GivenName: util.GetOrEmpty(
			knownFields,
			"givenName",
		),
		Initials: util.GetOrEmpty(
			knownFields,
			"initials",
		),
		Other:      others,
		Duplicated: duplicate,
	}
}

func (certificateParser *CertificateParser) ParseCertificateSubjectNames(
	names []pkix.AttributeTypeAndValue,
) (map[string]string, [][]string, []string) {
	knownFields := make(map[string]string)
	others := make([][]string, 0)
	duplicate := make([]string, 0)
	for _, name := range names {
		nameType := name.Type.String()
		if value, ok := name.Value.(string); ok {
			OidVal, keyKnown := certificateParser.OidToNameSubjectMap[nameType]
			if keyKnown {
				_, valueExist := knownFields[OidVal]
				if valueExist {
					duplicate = append(duplicate, value)
				} else {
					knownFields[OidVal] = value
				}
			} else {
				others = append(others, []string{nameType, value})
			}
		}
	}
	return knownFields, others, duplicate
}

func (certificateParser *CertificateParser) ParseCertificate(
	certificate *x509.Certificate,
) *CertificateInfo {
	altNameDns, altNameOthers := certificateParser.ParseSanFromExtensions(
		certificate.Extensions,
	)
	return &CertificateInfo{
		// NOTE(sokunkov): The serial number is returned in decimal instead of hexadecimal in python version
		SerialNumber: certificate.SerialNumber.String(),
		// NOTE(sokunkov): The date format does not match the python version. Is this critical?
		NotBefore:    certificate.NotBefore.String(),
		NotAfter:     certificate.NotAfter.String(),
		Subject:      *certificateParser.ParseSubject(certificate.Subject),
		AltNameDns:   altNameDns,
		AltNameOther: altNameOthers,
	}
}

func (certificateParser *CertificateParser) ParseByOidFromExtensions(
	extensions []pkix.Extension,
	id asn1.ObjectIdentifier,
) []asn1.RawValue {
	for _, ext := range extensions {
		if ext.Id.Equal(id) {
			var rawValues []asn1.RawValue
			if _, err := asn1.Unmarshal(ext.Value, &rawValues); err != nil {
				return nil
			}
			return rawValues
		}
	}
	return nil
}

func (certificateParser *CertificateParser) ParseSanFromExtensions(
	extensions []pkix.Extension,
) ([]string, [][]string) {
	rawValues := certificateParser.ParseByOidFromExtensions(
		extensions,
		certificateParser.OidSubjectAltName,
	)
	var altNameDns []string
	var altNameOthers [][]string
	for _, raw := range rawValues {
		if raw.Tag == 2 {
			altNameDns = append(altNameDns, string(raw.Bytes))
		} else {
			altNameOthers = append(altNameOthers,
				[]string{
					certificateParser.ExtensionsTagToNameMap[raw.Tag],
					string(raw.Bytes),
				},
			)
		}
	}
	return altNameDns, altNameOthers
}

func (certificateParser *CertificateParser) ParseByOidFromSubject(
	names []pkix.AttributeTypeAndValue,
	oid asn1.ObjectIdentifier,
) *string {
	for _, name := range names {
		if name.Type.Equal(oid) {
			if value, ok := name.Value.(string); ok {
				return &value
			}
		}
	}
	return nil
}
