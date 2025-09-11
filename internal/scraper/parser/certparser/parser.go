// Package certparser contains logic related to parsing certificates.
package certparser

import (
	"context"
	"crypto/x509"
	"encoding/asn1"

	"crawler/pkg/cert"

	"go.opentelemetry.io/otel"
)

type CertificateParser struct {
	oidSubjectAltName   asn1.ObjectIdentifier
	extTagToNameMap     map[int]string
	oidToSubjectNameMap map[string]string
}

func New() *CertificateParser {
	return &CertificateParser{
		oidSubjectAltName: asn1.ObjectIdentifier{2, 5, 29, 17},
		extTagToNameMap: map[int]string{
			2: "DNS",
			6: "URI",
			7: "IP",
		},
		oidToSubjectNameMap: map[string]string{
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

func (cparser *CertificateParser) ParseCertificate(
	ctx context.Context,
	certificate *x509.Certificate,
) cert.CertificateInfo {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "certParser.ParseCertificate")
	defer span.End()

	altNameDNS, altNameOthers := cparser.parseSan(
		certificate.Extensions,
	)

	return cert.CertificateInfo{
		// NOTE(sokunkov): The serial number is returned in decimal instead of hexadecimal in python version
		SerialNumber: certificate.SerialNumber.String(),
		// NOTE(sokunkov): The date format does not match the python version. Is this critical?
		NotBefore:    certificate.NotBefore.String(),
		NotAfter:     certificate.NotAfter.String(),
		Subject:      *cparser.parseSubject(certificate.Subject),
		AltNameDNS:   altNameDNS,
		AltNameOther: altNameOthers,
	}
}
