package parser

import (
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser"
)

type ParsedResponse struct {
    ParsedBody      contparser.ParsedData
    CertificateInfo *certparser.CertificateInfo
}
