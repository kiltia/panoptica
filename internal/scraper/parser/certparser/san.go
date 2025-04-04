package certparser

import "crypto/x509/pkix"

func (cparser *CertificateParser) parseSan(
	exts []pkix.Extension,
) (altNameDns []string, altNameOthers [][]string) {
	rawValues := cparser.parseByOidFromExtensions(
		exts,
		cparser.oidSubjectAltName,
	)
	for _, raw := range rawValues {
		if raw.Tag == 2 {
			altNameDns = append(altNameDns, string(raw.Bytes))
		} else {
			altNameOthers = append(altNameOthers,
				[]string{
					cparser.extTagToNameMap[raw.Tag],
					string(raw.Bytes),
				},
			)
		}
	}
	return altNameDns, altNameOthers
}
