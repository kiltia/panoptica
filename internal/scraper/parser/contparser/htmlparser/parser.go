package htmlparser

import (
	"context"
	"io"
	"regexp"
	"strings"

	htmlutil "crawler/internal/scraper/parser/utils/html"

	"crawler/pkg/models"
	"crawler/pkg/urls"
	ft "crawler/pkg/util/functools"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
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
	ctx context.Context,
	content io.ReadCloser,
	baseUrl string,
	parseMarkdown bool,
	parseEmails bool,
) (models.HtmlData, error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "htmlParser.Parse",
		trace.WithAttributes(
			attribute.String("url", baseUrl),
		),
	)
	defer span.End()

	doc, err := html.Parse(content)
	if err != nil {
		span.RecordError(err)
		return models.HtmlData{}, err
	}

	parsedUrls, warnings := hp.ExtractURLs(doc, baseUrl)
	rawHtml, err := htmlutil.NodeToHtml(doc)
	if err != nil {
		span.RecordError(err)
		return models.HtmlData{}, err
	}
	var pageMarkdown string
	if parseMarkdown {
		pageMarkdown, err = htmltomarkdown.ConvertString(
			rawHtml,
			converter.WithDomain(
				baseUrl,
			),
		)
		if err != nil {
			span.RecordError(err)
			return models.HtmlData{}, err
		}
	}
	var pageEmails []string
	if parseEmails {
		pageEmails = hp.extractEmails(doc)
	}

	strUrls := ft.Map(parsedUrls, func(cu urls.ScrapedURL) string {
		return cu.ResolvedURL
	})

	return models.HtmlData{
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
		SocialLinks: models.SocialLinks{
			Instagram: instagramUrlFilter(strUrls),
			LinkedIn:  linkedUrlFilter(strUrls),
			Facebook:  facebookUrlFilter(strUrls),
			YouTube:   youtubeUrlFilter(strUrls),
			Twitter:   twitterUrlFilter(strUrls),
			Pinterest: pinterestUrlFilter(strUrls),
			TikTok:    tiktokUrlFilter(strUrls),
		},
		FacebookProperties: models.FacebookProperties{
			Title: joinTexts(
				htmlutil.ExtractMetaInfo(doc, "property", "og:title"),
				"\n",
			),
			Description: joinTexts(
				htmlutil.ExtractMetaInfo(doc, "property", "og:description"),
				"\n",
			),
		},
		TwitterProperties: models.TwitterProperties{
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
		Warnings: ft.Map(
			warnings,
			func(w error) string { return w.Error() },
		),
		Emails:       pageEmails,
		PageHtml:     rawHtml,
		PageMarkdown: pageMarkdown,
	}, nil
}

func (hp *HtmlParser) ExtractURLs(
	node *html.Node,
	baseURL string,
) ([]urls.ScrapedURL, []error) {
	collectedUrls := []urls.ScrapedURL{}
	errors := []error{}

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrsMap := make(map[string]string)
			for _, a := range n.Attr {
				attrsMap[a.Key] = a.Val
			}
			for _, pattern := range hp.attrsWithUrls {
				originalURL, ok := attrsMap[pattern]
				if ok {
					resolvedURL, err := urls.JoinURLs(
						baseURL,
						strings.TrimSpace(originalURL),
					)
					if err != nil {
						errors = append(errors, err)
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
					url := urls.ScrapedURL{
						Original:    originalURL,
						ResolvedURL: resolvedURL,
						Type:        pattern,
						TagName:     n.Data,
						AnchorText:  anchorText,
						Attributes: urls.AttributeInfo{
							Rel:      ft.GetOrNil(attrsMap, "rel"),
							HrefLang: ft.GetOrNil(attrsMap, "hreflang"),
							Title:    ft.GetOrNil(attrsMap, "title"),
							Type:     ft.GetOrNil(attrsMap, "type"),
							Alt:      ft.GetOrNil(attrsMap, "alt"),
							Sizes:    ft.GetOrNil(attrsMap, "sizes"),
						},
					}
					collectedUrls = append(collectedUrls, url)
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return collectedUrls, errors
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
	return ft.Keys(emailsSet)
}
