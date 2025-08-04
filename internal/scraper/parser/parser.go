package parser

import (
	"crypto/x509"
	"io"

	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
	"crawler/pkg/models"

	"go.uber.org/zap"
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
	cparser models.ContentParserType,
	parseMarkdown bool,
	parseEmails bool,
) (models.ParserResult, error) {
	var data models.HtmlData
	var err error
	zap.S().Debug("Performing full website parsing")

	switch cparser {
	case models.ContentParserHtml:
		data, err = p.htmlParser.Parse(content, url, parseMarkdown, parseEmails)
		// NOTE(evgenymng): possibly more parsers here
	default:
		// Error will be logged in error hook
	}
	if err != nil {
		return models.ParserResult{}, err
	}

	resp := models.ParserResult{HtmlData: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			return models.ParserResult{}, err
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
) (models.TableParseData, error) {
	var data []models.ParsedTable
	var err error
	zap.S().Debug("Performing website table parsing")

	data, err = p.tableParser.Parse(content, classNames, unwrapLinks)
	if err != nil {
		return models.TableParseData{}, err
	}

	return models.TableParseData{ParsedTables: data}, nil
}
