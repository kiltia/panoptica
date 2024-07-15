package htmlutil

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Renders [html.Node] to its string representation.
func NodeToHtml(node *html.Node) (string, error) {
	var buf bytes.Buffer
	err := html.Render(&buf, node)
	if err != nil {
		return "", nil
	}
	return buf.String(), nil
}

// Extracts [class] attribute from a given node, splits
// it by whitespace, and returns the list of class names.
func GetElementClassNames(node *html.Node) (res []string) {
	res = []string{}
	for _, a := range node.Attr {
		if a.Key == "class" {
			res = strings.Fields(a.Val)
			break
		}
	}
	return res
}

// Recursively searches for elements with the matching tag name.
func GetElementsByTagName(
	node *html.Node,
	tagName string,
) (elems []*html.Node) {
	var finder func(*html.Node)
	finder = func(node *html.Node) {
		if node.Type == html.ElementNode &&
			(tagName == "*" || node.Data == tagName) {
			elems = append(elems, node)
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			finder(child)
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		finder(child)
	}
	if len(elems) == 0 {
		return nil
	}
	return elems
}

// Extracts full text of the current element and all its children.
func ExtractFullTexts(node *html.Node) (texts []string) {
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.TextNode && n.Parent != nil &&
			n.Parent.DataAtom != atom.Script && n.Parent.DataAtom != atom.Style {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				texts = append(texts, text)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return texts
}

// Recursively searches for heading elements and extracts their texts.
// Also extracts text content of the [header] HTML element.
func ExtractHeadings(node *html.Node) (headings []string) {
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.TextNode {
						headings = append(headings, strings.TrimSpace(c.Data))
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	headerElements := GetElementsByTagName(node, "header")

	for _, headerElement := range headerElements {
		headerFullTexts := ExtractFullTexts(headerElement)
		if len(headerFullTexts) != 0 {
			headings = append(headings, headerFullTexts...)
		}
	}

	traverse(node)
	return headings
}

// Extracts text content of [footer] elements.
func ExtractFooters(node *html.Node) (footers []string) {
	footerElements := GetElementsByTagName(node, "footer")

	for _, footerElement := range footerElements {
		footerFullTexts := ExtractFullTexts(footerElement)
		if len(footerFullTexts) != 0 {
			footers = append(footers, footerFullTexts...)
		}
	}
	return footers
}

func ExtractMetaInfo(
	node *html.Node,
	attrName string,
	attrValue string,
) (contents []string) {
	attrName = strings.ToLower(attrName)
	attrValue = strings.ToLower(attrValue)

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.Meta {
			for _, a := range n.Attr {
				if strings.ToLower(a.Key) == attrName &&
					strings.ToLower(a.Val) == attrValue {
					for _, attr := range n.Attr {
						if attr.Key == "content" {
							contents = append(contents, attr.Val)
							break
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return contents
}

func ExtractTextTitles(node *html.Node) (titles []string) {
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.Title {
			if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
				titles = append(titles, strings.TrimSpace(n.FirstChild.Data))
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return titles
}
