package certparser

import (
	"crypto/x509/pkix"
	"encoding/asn1"
)

func (cparser *CertificateParser) parseByOidFromExtensions(
	exts []pkix.Extension,
	id asn1.ObjectIdentifier,
) []asn1.RawValue {
	for _, ext := range exts {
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

// nolint: unused
// NOTE(evgenymng): This is currently unused, may be deleted in the future.
func (cparser *CertificateParser) parseByOidFromSubject(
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
