package parser

import (
	"crypto/x509"
	"io"

	"crawler/internal/log"
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser/htmlparser"
	"crawler/internal/parser/contparser/tableparser"

	"golang.org/x/net/html"
)

type Parser struct {
	htmlParser  *htmlparser.HtmlParser
	certParser  *certparser.CertificateParser
	tableParser *tableparser.TableParser
}

func New() *Parser {
	return &Parser{
		htmlParser:  htmlparser.New(),
		certParser:  certparser.New(),
		tableParser: tableparser.New(),
	}
}

func (p *Parser) FullParse(
	content io.ReadCloser,
	certRaw []byte,
	url string,
	cparser ContentParserType,
) (FullParseData, error) {
	var data htmlparser.HtmlData
	var err error
	l := log.L().Tag(log.TagFullParse).Add("parser", cparser)
	log.S.Debug("Performing full website parsing", l)

	switch cparser {
	case ContentParserHtml:
		data, err = p.htmlParser.Parse(content, url)
		// NOTE(evgenymng): possibly more parsers here
	default:
		log.S.Error("Unexpected parser type", l)
	}
	if err != nil {
		return FullParseData{}, err
	}

	resp := FullParseData{HtmlData: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			return FullParseData{}, err
		}
		certInfo := p.certParser.ParseCertificate(cert)
		resp.CertificateInfo = &certInfo
	}
	return resp, nil
}

func (p *Parser) ParseTables(
	content io.ReadCloser,
	classNames []string,
	unwrapLinks bool,
) (TableParseData, error) {
	var data []tableparser.ParsedTable
	var err error
	l := log.L().Tag(log.TagTableParse)
	log.S.Debug("Performing website table parsing", l)

	data, err = p.tableParser.Parse(content, classNames, unwrapLinks)
	if err != nil {
		return TableParseData{}, err
	}

	return TableParseData{ParsedTables: data}, nil
}

func (p *Parser) ParseUrls(
	body io.ReadCloser,
	url string,
	cparser ContentParserType,
) ([]htmlparser.CrawledUrl, error) {
	var data []htmlparser.CrawledUrl
	l := log.L().Tag(log.TagUrlParse)
	switch cparser {
	case ContentParserHtml:
		doc, err := html.Parse(body)
		if err != nil {
			return nil, err
		}
		data, _ = p.htmlParser.ExtractUrls(doc, url)
		// NOTE(sokunkov): possibly more parsers here
	default:
		log.S.Error("Unexpected parser type", l)

	}
	return data, nil
}
