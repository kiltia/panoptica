package parser

import (
	"crypto/x509"
	"io"

	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
	"crawler/pkg/log"
	"crawler/pkg/parse"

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
) (ParseData, error) {
	var data htmlparser.HtmlData
	var err error
	log.S.Debug("Performing full website parsing")

	switch cparser {
	case ContentParserHtml:
		data, err = p.htmlParser.Parse(content, url)
		// NOTE(evgenymng): possibly more parsers here
	default:
		log.S.Error("Unexpected parser type")
	}
	if err != nil {
		return ParseData{}, err
	}

	resp := ParseData{HtmlData: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			return ParseData{}, err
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
	log.S.Debug("Performing website table parsing")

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
) ([]parse.CrawledUrl, error) {
	var data []parse.CrawledUrl
	switch cparser {
	case ContentParserHtml:
		doc, err := html.Parse(body)
		if err != nil {
			return nil, err
		}
		data, _ = p.htmlParser.ExtractUrls(doc, url)
		// NOTE(sokunkov): possibly more parsers here
	default:
		log.S.Error("Unexpected parser type")

	}
	return data, nil
}
