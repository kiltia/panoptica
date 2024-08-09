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
	logObject := log.L{
		Event: log.LogEventFullParse,
		Extra: []any{"parser", cparser},
	}
	log.S.Debugw("Performing full website parsing", logObject)

	switch cparser {
	case ContentParserHtml:
		data, err = p.htmlParser.Parse(content, url)
		// NOTE(evgenymng): possibly more parsers here
	default:
		log.S.Errorw("Unexpected parser type", logObject)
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
	logObject := log.L{
		Event: log.LogEventTableParse,
	}
	log.S.Debugw("Performing website table parsing", logObject)

	data, err = p.tableParser.Parse(content, classNames, unwrapLinks)
	if err != nil {
		return TableParseData{}, err
	}

	return TableParseData{ParsedTables: data}, nil
}

func (p *Parser) ParseUrls(
	body io.ReadCloser,
	url string,
	cparser contparser.ContentParserType,
) ([]contparser.CrawledUrl, error) {
	var data []contparser.CrawledUrl
	logObject := log.L{
		Event: log.LogEventParse,
	}
	switch cparser {
	case contparser.ContentParserHtml:
		doc, err := html.Parse(body)
		if err != nil {
			return nil, err
		}
		data, _ = p.HtmlParser.GetUrls(doc, url)
		// NOTE(sokunkov): possibly more parsers here
	default:
		log.S.Errorw("Unexpected parser type", logObject)

	}
	return data, nil
}

func (p *Parser) ParseUrls(
	body io.ReadCloser,
	url string,
	cparser contparser.ContentParserType,
) ([]contparser.CrawledUrl, error) {
	var data []contparser.CrawledUrl
	logObject := log.L{
		Event: log.LogEventParse,
	}
	switch cparser {
	case contparser.ContentParserHtml:
		doc, err := html.Parse(body)
		if err != nil {
			return nil, err
		}
		data, _ = p.HtmlParser.GetUrls(doc, url)
		// NOTE(sokunkov): possibly more parsers here
	default:
		log.S.Errorw("Unexpected parser type", logObject)

	}
	return data, nil
}
