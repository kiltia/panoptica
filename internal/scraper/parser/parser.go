package parser

import (
	"crypto/x509"
	"io"

	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
	"crawler/pkg/dto"
	"crawler/pkg/enum"

	"go.uber.org/zap"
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
	cparser enum.ContentParserType,
) (dto.ParserResult, error) {
	var data dto.HtmlData
	var err error
	zap.S().Debug("Performing full website parsing")

	switch cparser {
	case enum.ContentParserHtml:
		data, err = p.htmlParser.Parse(content, url)
		// NOTE(evgenymng): possibly more parsers here
	default:
		zap.S().Errorw("Unexpected parser type", "parser", string(cparser))
	}
	if err != nil {
		return dto.ParserResult{}, err
	}

	resp := dto.ParserResult{HtmlData: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			return dto.ParserResult{}, err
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
) (dto.TableParseData, error) {
	var data []dto.ParsedTable
	var err error
	zap.S().Debug("Performing website table parsing")

	data, err = p.tableParser.Parse(content, classNames, unwrapLinks)
	if err != nil {
		return dto.TableParseData{}, err
	}

	return dto.TableParseData{ParsedTables: data}, nil
}

func (p *Parser) ParseUrls(
	body io.ReadCloser,
	url string,
	cparser enum.ContentParserType,
) ([]dto.CrawledUrl, error) {
	var data []dto.CrawledUrl
	switch cparser {
	case enum.ContentParserHtml:
		doc, err := html.Parse(body)
		if err != nil {
			return nil, err
		}
		data, _ = p.htmlParser.ExtractUrls(doc, url)
		// NOTE(sokunkov): possibly more parsers here
	default:
		zap.S().Error("Unexpected parser type", "parser", string(cparser))

	}
	return data, nil
}
