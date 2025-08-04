package parser

import (
	"context"
	"crypto/x509"
	"io"

	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
	"crawler/pkg/models"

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
	content io.ReadCloser,
	certRaw []byte,
	url string,
	cparser models.ContentParserType,
	parseMarkdown bool,
	parseEmails bool,
) (models.ParserResult, error) {
	// Create a context for tracing since we don't have one passed in
	tracer := otel.Tracer("scraper.parser")
	ctx := context.Background()
	ctx, span := tracer.Start(ctx, "Parser.FullParse",
		trace.WithAttributes(
			attribute.String("url", url),
			attribute.String("parser_type", string(cparser)),
			attribute.Bool("has_certificate", len(certRaw) > 0),
		),
	)
	defer span.End()

	var data models.HtmlData
	var err error
	otelzap.Ctx(ctx).Debug("Performing full website parsing")

	switch cparser {
	case models.ContentParserHtml:
		_, htmlSpan := tracer.Start(ctx, "htmlParser.Parse",
			trace.WithAttributes(
				attribute.String("url", url),
			),
		)
		data, err = p.htmlParser.Parse(content, url, parseMarkdown, parseEmails)
		htmlSpan.End()
		if err != nil {
			htmlSpan.RecordError(err)
		}
		// NOTE(evgenymng): possibly more parsers here
	default:
		// Error will be logged in error hook
	}
	if err != nil {
		span.RecordError(err)
		return models.ParserResult{}, err
	}

	resp := models.ParserResult{HtmlData: data}
	if len(certRaw) != 0 {
		_, certSpan := tracer.Start(ctx, "certParser.ParseCertificate")
		cert, err := x509.ParseCertificate(certRaw)
		if err != nil {
			certSpan.RecordError(err)
			certSpan.End()
			span.RecordError(err)
			return models.ParserResult{}, err
		}
		certInfo := p.certParser.ParseCertificate(cert)
		certSpan.End()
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
	// Create context for logging since we don't have one passed in
	ctx := context.Background()
	otelzap.Ctx(ctx).Debug("Performing website table parsing")

	data, err = p.tableParser.Parse(content, classNames, unwrapLinks)
	if err != nil {
		return models.TableParseData{}, err
	}

	return models.TableParseData{ParsedTables: data}, nil
}
