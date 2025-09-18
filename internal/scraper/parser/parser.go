// Package parser contains logic related to parsing website content
package parser

import (
	"context"
	"crypto/x509"
	"io"

	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
	"crawler/pkg/scraper"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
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
	ctx context.Context,
	content io.ReadCloser,
	certRaw []byte,
	url string,
	parseMarkdown bool,
	parseEmails bool,
) (scraper.ParserResult, error) {
	tracer := otel.Tracer("scraper.parser")
	ctx, span := tracer.Start(ctx, "Parser.FullParse",
		trace.WithAttributes(
			attribute.String("url", url),
			attribute.Bool("has_certificate", len(certRaw) > 0),
		),
	)
	defer span.End()

	otelzap.Ctx(ctx).Debug("Performing full website parsing")

	data, err := p.htmlParser.Parse(
		ctx,
		content,
		url,
		parseMarkdown,
		parseEmails,
	)
	if err != nil {
		span.RecordError(err)
		return scraper.ParserResult{}, err
	}

	resp := scraper.ParserResult{HtmlData: data}
	if len(certRaw) != 0 {
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			span.RecordError(err)
			return scraper.ParserResult{}, err
		}
		certInfo := p.certParser.ParseCertificate(ctx, cert)
		resp.CertificateInfo = &certInfo
	}
	return resp, nil
}

func (p *Parser) ParseTables(
	ctx context.Context,
	content io.ReadCloser,
	classNames []string,
	unwrapLinks bool,
) (scraper.TableParseData, error) {
	var data []scraper.ParsedTable
	var err error
	otelzap.Ctx(ctx).Debug("Performing website table parsing")

	data, err = p.tableParser.Parse(ctx, content, classNames, unwrapLinks)
	if err != nil {
		return scraper.TableParseData{}, err
	}

	return scraper.TableParseData{ParsedTables: data}, nil
}
