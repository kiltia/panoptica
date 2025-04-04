package htmlparser

import (
	"io"
	"regexp"
	"strings"

	htmlutil "crawler/internal/scraper/parser/utils/html"

	"crawler/internal/scraper/util"
	"crawler/pkg/parse"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"
)

type HtmlParser struct {
	// A list of HTML attribute names, which have a higher
	// chance of containing URLs.
	attrsWithUrls []string
}

func New() *HtmlParser {
	return &HtmlParser{
		attrsWithUrls: []string{"href", "aHref", "action", "src", "realsrc"},
	}
}

func (hp *HtmlParser) Parse(
	content io.ReadCloser,
	baseUrl string,
) (HtmlData, error) {
	doc, err := html.Parse(content)
	if err != nil {
		return HtmlData{}, err
	}

	parsedUrls, warnings := hp.ExtractUrls(doc, baseUrl)
	rawHtml, err := htmlutil.NodeToHtml(doc)
	if err != nil {
		return HtmlData{}, err
	}
	pageMarkdown, err := htmltomarkdown.ConvertString(
		rawHtml,
		converter.WithDomain(
			baseUrl,
		),
	)
	if err != nil {
		return HtmlData{}, err
	}

	strUrls := util.Map(parsedUrls, func(cu parse.CrawledUrl) string {
		return cu.FinalUrl
	})

	return HtmlData{
		Title: joinTexts(htmlutil.ExtractTextTitles(doc), "\n"),
		Description: joinTexts(
			htmlutil.ExtractMetaInfo(doc, "name", "description"),
			"\n",
		),
		Urls:     parsedUrls,
		FullText: strings.Join(htmlutil.ExtractFullTexts(doc), "\n"),
		Header:   strings.Join(htmlutil.ExtractHeadings(doc), "\n"),
		Footer:   strings.Join(htmlutil.ExtractFooters(doc), "\n"),
		Keywords: joinTexts(
			htmlutil.ExtractMetaInfo(doc, "name", "keywords"),
			" ",
		),
		SocialLinks: SocialLinks{
			Instagram: instagramUrlFilter(strUrls),
			LinkedIn:  linkedUrlFilter(strUrls),
			Facebook:  facebookUrlFilter(strUrls),
			YouTube:   youtubeUrlFilter(strUrls),
			Twitter:   twitterUrlFilter(strUrls),
			Pinterest: pinterestUrlFilter(strUrls),
			TikTok:    tiktokUrlFilter(strUrls),
		},
		FacebookProperties: FacebookProperties{
			Title: joinTexts(
				htmlutil.ExtractMetaInfo(doc, "property", "og:title"),
				"\n",
			),
			Description: joinTexts(
				htmlutil.ExtractMetaInfo(doc, "property", "og:description"),
				"\n",
			),
		},
		TwitterProperties: TwitterProperties{
			Title: joinTexts(
				htmlutil.ExtractMetaInfo(
					doc,
					"property",
					"twitter:description",
				),
				"\n",
			),
			Description: joinTexts(
				htmlutil.ExtractMetaInfo(doc, "property", "twitter:title"),
				"\n",
			),
		},
		Warnings:     warnings,
		Emails:       hp.extractEmails(doc),
		PageHtml:     rawHtml,
		PageMarkdown: pageMarkdown,
	}, nil
}

func (hp *HtmlParser) ExtractUrls(
	node *html.Node,
	baseUrl string,
) ([]parse.CrawledUrl, []UrlParseError) {
	urls := []parse.CrawledUrl{}
	errors := []UrlParseError{}

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrsMap := make(map[string]string)
			for _, a := range n.Attr {
				attrsMap[a.Key] = a.Val
			}
			for _, pattern := range hp.attrsWithUrls {
				originalUrl, isUrl := attrsMap[pattern]
				if isUrl {
					finalUrl, err := joinUrls(
						baseUrl,
						strings.TrimSpace(originalUrl),
					)
					if err != nil {
						errors = append(errors, *err)
						return
					}
					var anchorText *string
					if n.FirstChild != nil {
						anchorText = &n.FirstChild.Data
					}
					// NOTE(sokunkov): Bad, currently only used for
					// backwards compatibility
					if anchorText == nil && pattern == "href" {
						defaultAnchorText := ""
						anchorText = &defaultAnchorText
					}
					url := parse.CrawledUrl{
						Original:   originalUrl,
						FinalUrl:   finalUrl,
						Type:       pattern,
						TagName:    n.Data,
						AnchorText: anchorText,
						PathText:   getPathText(finalUrl),
						Attributes: parse.AttributeInfo{
							Rel:      util.GetOrNil(attrsMap, "rel"),
							HrefLang: util.GetOrNil(attrsMap, "hreflang"),
							Title:    util.GetOrNil(attrsMap, "title"),
							Type:     util.GetOrNil(attrsMap, "type"),
							Alt:      util.GetOrNil(attrsMap, "alt"),
							Sizes:    util.GetOrNil(attrsMap, "sizes"),
						},
					}
					urls = append(urls, url)
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return urls, errors
}

func (hp *HtmlParser) extractEmails(node *html.Node) []string {
	emailRegex := regexp.MustCompile(
		`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`,
	)
	emailsSet := make(map[string]bool, 0)

	var traverse func(n *html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Key == "href" && strings.HasPrefix(a.Val, "mailto:") {
					emailsSet[strings.TrimPrefix(a.Val, "mailto:")] = true
				} else {
					matches := emailRegex.FindAllString(a.Val, -1)
					for _, email := range matches {
						emailsSet[strings.TrimPrefix(email, "mailto:")] = true
					}
				}
			}
		}
		if n.Type == html.TextNode {
			matches := emailRegex.FindAllString(n.Data, -1)
			for _, email := range matches {
				emailsSet[strings.TrimPrefix(email, "mailto:")] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return util.Keys(emailsSet)
}
