package parser

import (
	"crypto/x509"
	"io"

	"crawler/internal/log"
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser"
)

type Parser struct {
	HtmlParser        *contparser.HtmlParser
	CertificateParser *certparser.CertificateParser
}

func New() *Parser {
	return &Parser{
		HtmlParser:        contparser.New(),
		CertificateParser: certparser.New(),
	}
}

func (p *Parser) Parse(
	body io.ReadCloser,
	certRaw []byte,
	url string,
	cparser contparser.ContentParserType,
) (ParsedResponse, error) {
	var data contparser.ParsedData
	var err error
	logObject := log.L{
		Event: log.LogEventParse,
	}
	switch cparser {
	case contparser.ContentParserHtml:
		data, err = p.HtmlParser.ParseBody(body, url)
		// NOTE(evgenymng): possibly more parsers here
	default:
		log.S.Errorw("Unexpected parser type", logObject)

	}

	if err != nil {
		return ParsedResponse{}, err
	}

	resp := ParsedResponse{ParsedBody: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			return ParsedResponse{}, err
		}
		certInfo := p.CertificateParser.ParseCertificate(cert)
		resp.CertificateInfo = &certInfo
	}
	return resp, nil
}
