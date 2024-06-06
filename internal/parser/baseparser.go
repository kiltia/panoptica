package parser

import (
	"crypto/x509"
	"fmt"
	"io"

	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser"
)

type BaseParser struct {
	HtmlParser        *contparser.HtmlParser
	CertificateParser *certparser.CertificateParser
}

func NewBaseParser() *BaseParser {
	return &BaseParser{
		HtmlParser:        contparser.NewHtmlParser(),
		CertificateParser: certparser.NewCertificateParser(),
	}
}

func (baseParser *BaseParser) Parse(
	body io.ReadCloser,
	certificate *x509.Certificate,
	baseUrl string,
	bodyParser string,
) (*ParsedResponse, error) {
	var parsedData *contparser.ParsedData
	var parseError error
	switch bodyParser {
	case string(contparser.HTML):
		parsedData, parseError = baseParser.HtmlParser.ParseBody(body, baseUrl)
	default:
		parseError = fmt.Errorf("Input unknown parser name: %s", bodyParser)
	}
	if parseError != nil {
		return nil, parseError
	}
	certificateInfo := baseParser.CertificateParser.ParseCertificate(
		certificate,
	)
	return &ParsedResponse{
		ParsedBody:      parsedData,
		CertificateInfo: certificateInfo,
	}, nil
}
