package parser

import (
	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/parser/contparser/tableparser"
)

type ParseData struct {
	HtmlData        htmlparser.HtmlData
	CertificateInfo *certparser.CertificateInfo
}

type TableParseData struct {
	ParsedTables []tableparser.ParsedTable
}
