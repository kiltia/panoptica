package tableparser

// Table data that was parsed from the page.
type ParsedTable struct {
	Headers    []string            `json:"headers"`
	Rows       []map[string]string `json:"rows"`
	ClassNames []string            `json:"class_names"`
	TableHtml  string              `json:"table_html"`
}
