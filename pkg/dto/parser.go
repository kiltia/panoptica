package dto

type ParserResult struct {
	HtmlData        HtmlData
	CertificateInfo *CertificateInfo
}

type TableParseData struct {
	ParsedTables []ParsedTable
}
