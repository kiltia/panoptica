package tableparser

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	htmlutil "crawler/internal/scraper/parser/utils/html"

	"crawler/pkg/scraper"
	ft "crawler/pkg/util/functools"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/net/html"
)

type TableParser struct {
	// A list of HTML attribute names, which have a higher
	// chance of containing URLs.
	attrsWithUrls []string

	// A list of HTML names of tags, which content should
	// be ignored when parsing table data.
	ignoreTableTags []string

	// A list of HTML names of tags, which, once parsed,
	// should be converted to the whitespace character.
	lineBrTags []string

	// A list of whitespace characters.
	whitespaceChars []string
}

func New() *TableParser {
	return &TableParser{
		attrsWithUrls:   []string{"href", "action", "src", "realsrc"},
		ignoreTableTags: []string{"sup"},
		lineBrTags:      []string{"br", "hr"},
		whitespaceChars: []string{"\n", "\t", "\r", "&nbsp;", "\xa0"},
	}
}

// Searches for tables that match given class
// names and tries to extract their content in a
// JSON representation.
func (tp *TableParser) Parse(
	ctx context.Context,
	content io.ReadCloser,
	classNames []string,
	unwrapLinks bool,
) (data []scraper.ParsedTable, err error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "TableParser.Parse",
		trace.WithAttributes(
			attribute.Int("class_count", len(classNames)),
			attribute.Bool("unwrap_links", unwrapLinks),
		),
	)
	defer span.End()
	data = []scraper.ParsedTable{}

	// try to parse page's content
	doc, err := html.Parse(content)
	if err != nil {
		span.RecordError(err)
		return data, err
	}

	classesSet := ft.SliceToSet(classNames)

	// get all tables on the page
	tables := htmlutil.GetElementsByTagName(doc, "table")
	if len(classesSet) > 0 {
		// find tables that match the class names
		tables = ft.Filter(tables, func(t *html.Node) bool {
			elemClasses := ft.SliceToSet(htmlutil.GetElementClassNames(t))
			intersection := ft.Intersect(elemClasses, classesSet)
			return len(intersection) == len(classesSet)
		})
	}

	span.SetAttributes(attribute.Int("tables_found", len(tables)))

	for _, table := range tables {
		tableData, err := tp.parseTable(ctx, table, unwrapLinks)
		if err != nil {
			span.RecordError(err)
			return nil, err
		}
		data = append(data, tableData)
	}
	return data, nil
}

// For a given [table] node extracts its data in the
// specific format.
func (tp *TableParser) parseTable(
	ctx context.Context,
	table *html.Node,
	unwrapLinks bool,
) (
	parsed scraper.ParsedTable,
	err error,
) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "TableParser.parseTable",
		trace.WithAttributes(
			attribute.Bool("unwrap_links", unwrapLinks),
		),
	)
	defer span.End()
	// iterate over the children of the table
	for c := table.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "thead" {
			parsed.Headers = tp.extractHeadersFromThead(c, unwrapLinks)
			break
		}
	}

	skipRow := -1
	// if there was no [thead] found in the table
	if parsed.Headers == nil {
		// try to find headers in the [tbody]
		for c := table.FirstChild; c != nil; c = c.NextSibling {
			if c.Data == "tbody" {
				parsed.Headers, skipRow = tp.extractHeadersFromTbody(
					c,
					unwrapLinks,
				)
			}
		}
	}

	// extract data from regular rows
	args := tableDataExtractionArgs{
		skipRow:     skipRow,
		unwrapLinks: unwrapLinks,
	}
	for c := table.FirstChild; c != nil; c = c.NextSibling {
		if c.Data == "tbody" {
			if parsed.Headers == nil {
				// give up and use generated headers
				args.generateHeaders = true
				args.skipRow = -1
			}
			parsed.Rows = tp.extractTableDataRows(c, parsed.Headers, args)
		}
	}

	// serialize the table to HTML string
	parsed.TableHTML, err = htmlutil.NodeToHtml(table)
	if err != nil {
		span.RecordError(err)
	}
	parsed.ClassNames = htmlutil.GetElementClassNames(table)

	span.SetAttributes(
		attribute.Int("headers_count", len(parsed.Headers)),
		attribute.Int("rows_count", len(parsed.Rows)),
		attribute.Int("class_names_count", len(parsed.ClassNames)),
	)

	return parsed, err
}

// Extracts table's headers from the given [tbody] node.
//
// Note that sometimes tables don't have a dedicated [thead] section,
// so this function was created to account for that case.
// It takes [tbody] as an argument, and it tries to find the row that
// has [th] elements and extracts data from them.
func (tp *TableParser) extractHeadersFromTbody(
	tbody *html.Node,
	unwrapLinks bool,
) (
	headers []string,
	headerRow int,
) {
	headerRow = -1
	rowIdx := 0
	for c := tbody.FirstChild; c != nil; c = c.NextSibling {
		// find header row
		if c.Type == html.ElementNode && c.Data == "tr" {
			for h := c.FirstChild; h != nil; h = h.NextSibling {
				// extract table column headers
				if h.Type == html.ElementNode && h.Data == "th" {
					headers = append(
						headers,
						tp.extractCellData(h, unwrapLinks),
					)
				}
			}
			if headers != nil {
				// keep track of which rows were headers
				headerRow = rowIdx
				break
				// NOTE(evgenymng): we don't support more than
				// one header row per table
			}
			rowIdx++
		}
	}
	return headers, headerRow
}

// Extracts table's headers from the given [thead] node.
func (tp *TableParser) extractHeadersFromThead(
	thead *html.Node,
	unwrapLinks bool,
) (
	headers []string,
) {
	for c := thead.FirstChild; c != nil; c = c.NextSibling {
		// find header row
		if c.Type == html.ElementNode && c.Data == "tr" {
			for h := c.FirstChild; h != nil; h = h.NextSibling {
				// extract table column headings
				if h.Type == html.ElementNode &&
					(h.Data == "th" || h.Data == "td") {
					headers = append(
						headers,
						tp.extractCellData(h, unwrapLinks),
					)
				}
			}
		}
	}
	return headers
}

type tableDataExtractionArgs struct {
	skipRow         int
	generateHeaders bool
	unwrapLinks     bool
}

// Extracts table's data from a given [tbody] node.
func (tp *TableParser) extractTableDataRows(
	tbody *html.Node,
	headers []string,
	args tableDataExtractionArgs,
) (
	rows []map[string]string,
) {
	rows = []map[string]string{}
	rowIdx := -1
	for r := tbody.FirstChild; r != nil; r = r.NextSibling {
		// find table rows
		if r.Type == html.ElementNode && r.Data == "tr" {
			// skip header row
			rowIdx += 1
			if args.skipRow >= 0 && args.skipRow == rowIdx {
				continue
			}

			row := map[string]string{}
			colIdx := 0
			for d := r.FirstChild; d != nil; d = d.NextSibling {
				// find data cells
				if d.Type == html.ElementNode && d.Data == "td" {
					// extract cell contents
					var header string
					if args.generateHeaders {
						header = fmt.Sprintf("%d", colIdx)
					} else if colIdx < len(headers) {
						header = headers[colIdx]
					}
					row[header] = tp.extractCellData(
						d,
						args.unwrapLinks,
					)
					colIdx++
				}
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// Extracts cell content from a given HTML [node] (table cell).
func (tp *TableParser) extractCellData(
	node *html.Node,
	unwrapLinks bool,
) string {
	var traverse func(*html.Node) string
	traverse = func(n *html.Node) string {
		if n == nil {
			return ""
		}

		var text string
		switch n.Type {
		case html.TextNode:
			text = n.Data
		case html.ElementNode:
			switch d := n.Data; {
			case slices.Contains(tp.ignoreTableTags, d):
				return ""
			case slices.Contains(tp.lineBrTags, d):
				return " "
			}
			if unwrapLinks {
				tp.unwrapUrls(n)
			}
		}

		// recursively get text from child nodes
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			text += traverse(child)
		}
		return text
	}

	text := traverse(node)
	for _, wsChar := range tp.whitespaceChars {
		text = strings.ReplaceAll(text, wsChar, " ")
	}
	return strings.TrimSpace(text)
}

// Unwraps tags that contain URLs by converting the element
// to [div] and then rearranging it so that the first child
// in that [div] is a [span], containing link as a text content,
// and the rest of the children of that [div] are old [root]'s
// children.
func (tp *TableParser) unwrapUrls(
	node *html.Node,
) {
	for _, a := range node.Attr {
		if linkUrl := a.Val; slices.Contains(tp.attrsWithUrls, a.Key) {
			// replace link node with the div
			node.Data = "div"
			node.Attr = []html.Attribute{}

			// create a span for the link
			textNode := &html.Node{
				Type: html.TextNode,
				Data: linkUrl,
			}
			span := *node
			span.Parent = node
			span.Data = "span"
			span.FirstChild = textNode
			span.LastChild = textNode
			span.PrevSibling = nil
			span.NextSibling = node.FirstChild

			node.FirstChild = &span
			if node.LastChild == nil {
				node.LastChild = &span
			}
			break
		}
	}
}
