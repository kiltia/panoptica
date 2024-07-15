package parser

import (
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser/htmlparser"
	"crawler/internal/parser/contparser/tableparser"
)

type FullParseData struct {
	HtmlData        htmlparser.HtmlData
	CertificateInfo *certparser.CertificateInfo
}

type TableParseData struct {
	ParsedTables []tableparser.ParsedTable
}
