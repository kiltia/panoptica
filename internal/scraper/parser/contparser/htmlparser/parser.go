package htmlparser

import (
	"context"
	"io"
	"regexp"
	"strings"

	htmlutil "crawler/internal/scraper/parser/utils/html"

	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	ft "crawler/pkg/util/functools"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/net/html"
)

type ParserFlags struct {
	ParseMarkdown bool
	ParseEmails   bool
}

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
	flags ParserFlags,
) (data scraper.HTMLData, err error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.Parse",
		trace.WithAttributes(
			attribute.String("url", baseUrl),
		),
	)
	defer func() {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
	}()

	doc, err := hp.parseHTMLDocument(ctx, content)
	if err != nil {
		return data, err
	}

	parsedUrls, warnings := hp.extractURLs(ctx, doc, baseUrl)
	rawHtml, err := htmlutil.NodeToHtml(doc)
	if err != nil {
		return data, err
	}

	var emails []string
	if flags.ParseEmails {
		emails = hp.extractEmails(ctx, doc)
	}

	var pageMarkdown string
	if flags.ParseMarkdown {
		pageMarkdown, err = hp.convertToMarkdown(ctx, rawHtml, baseUrl)
		if err != nil {
			return data, err
		}
	}

	strUrls := ft.Map(parsedUrls, func(cu urls.ScrapedURL) string {
		return cu.Resolved
	})

	// Extract all metadata
	metadata := hp.extractMetadata(ctx, doc)
	contentData := hp.extractContent(ctx, doc)
	socialLinks := hp.extractSocialLinks(ctx, strUrls)
	facebookProps := hp.extractOpenGraphMetadata(ctx, doc)
	twitterProps := hp.extractTwitterCardMetadata(ctx, doc)

	data = scraper.HTMLData{
		Title:              metadata.title,
		Description:        metadata.description,
		Keywords:           metadata.keywords,
		Urls:               parsedUrls,
		FullText:           contentData.fullText,
		Header:             contentData.header,
		Footer:             contentData.footer,
		SocialLinks:        socialLinks,
		FacebookProperties: facebookProps,
		TwitterProperties:  twitterProps,
		Warnings: ft.Map(
			warnings,
			func(w error) string { return w.Error() },
		),
		Emails:       emails,
		PageHTML:     rawHtml,
		PageMarkdown: pageMarkdown,
	}
	return data, err
}

func (hp *HtmlParser) extractURLs(
	ctx context.Context,
	node *html.Node,
	baseURL string,
) ([]urls.ScrapedURL, []error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractURLs",
		trace.WithAttributes(
			attribute.String("base_url", baseURL),
		),
	)
	defer span.End()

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
						Original:   originalURL,
						Resolved:   resolvedURL,
						Type:       pattern,
						TagName:    n.Data,
						AnchorText: anchorText,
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

	span.SetAttributes(
		attribute.Int("urls_extracted", len(collectedUrls)),
		attribute.Int("errors_count", len(errors)),
	)
	if len(errors) > 0 {
		otelzap.S().
			Ctx(ctx).
			Warnw("URL extraction had errors", "error_count", len(errors), "errors", errors)
	}

	return collectedUrls, errors
}

type metadataInfo struct {
	title       *string
	description *string
	keywords    *string
}

type contentInfo struct {
	fullText string
	header   string
	footer   string
}

func (hp *HtmlParser) parseHTMLDocument(
	ctx context.Context,
	content io.ReadCloser,
) (*html.Node, error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.parseHTMLDocument")
	defer span.End()

	otelzap.Ctx(ctx).Debug("Parsing HTML document")
	doc, err := html.Parse(content)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	// Add document size estimation (rough)
	var estimateSize func(*html.Node) int
	estimateSize = func(n *html.Node) int {
		size := len(n.Data)
		for _, attr := range n.Attr {
			size += len(attr.Key) + len(attr.Val)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			size += estimateSize(c)
		}
		return size
	}

	span.SetAttributes(attribute.Int("estimated_doc_size", estimateSize(doc)))
	return doc, nil
}

func (hp *HtmlParser) convertToMarkdown(
	ctx context.Context,
	rawHtml string,
	baseUrl string,
) (string, error) {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.convertToMarkdown",
		trace.WithAttributes(
			attribute.Int("input_size", len(rawHtml)),
		),
	)
	defer span.End()

	otelzap.Ctx(ctx).Debug("Converting HTML to Markdown")
	pageMarkdown, err := htmltomarkdown.ConvertString(
		rawHtml,
		converter.WithDomain(baseUrl),
	)
	if err != nil {
		span.RecordError(err)
		return "", err
	}

	span.SetAttributes(attribute.Int("output_size", len(pageMarkdown)))
	return pageMarkdown, nil
}

func (hp *HtmlParser) extractMetadata(
	ctx context.Context,
	doc *html.Node,
) metadataInfo {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractMetadata")
	defer span.End()

	title := joinTexts(htmlutil.ExtractTextTitles(doc), "\n")
	description := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "name", "description"),
		"\n",
	)
	keywords := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "name", "keywords"),
		" ",
	)

	span.SetAttributes(
		attribute.Bool("has_title", title != nil),
		attribute.Bool("has_description", description != nil),
		attribute.Bool("has_keywords", keywords != nil),
	)

	return metadataInfo{
		title:       title,
		description: description,
		keywords:    keywords,
	}
}

func (hp *HtmlParser) extractContent(
	ctx context.Context,
	doc *html.Node,
) contentInfo {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractContent")
	defer span.End()

	fullText := strings.Join(htmlutil.ExtractFullTexts(doc), "\n")
	header := strings.Join(htmlutil.ExtractHeadings(doc), "\n")
	footer := strings.Join(htmlutil.ExtractFooters(doc), "\n")

	span.SetAttributes(
		attribute.Int("full_text_length", len(fullText)),
		attribute.Bool("has_header", header != ""),
		attribute.Bool("has_footer", footer != ""),
	)

	return contentInfo{
		fullText: fullText,
		header:   header,
		footer:   footer,
	}
}

func (hp *HtmlParser) extractSocialLinks(
	ctx context.Context,
	strUrls []string,
) scraper.SocialLinks {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractSocialLinks")
	defer span.End()

	links := scraper.SocialLinks{
		Instagram: instagramUrlFilter(strUrls),
		LinkedIn:  linkedUrlFilter(strUrls),
		Facebook:  facebookUrlFilter(strUrls),
		YouTube:   youtubeUrlFilter(strUrls),
		Twitter:   twitterUrlFilter(strUrls),
		Pinterest: pinterestUrlFilter(strUrls),
		TikTok:    tiktokUrlFilter(strUrls),
	}

	socialCount := 0
	if len(links.Instagram) > 0 {
		socialCount++
	}
	if len(links.LinkedIn) > 0 {
		socialCount++
	}
	if len(links.Facebook) > 0 {
		socialCount++
	}
	if len(links.YouTube) > 0 {
		socialCount++
	}
	if len(links.Twitter) > 0 {
		socialCount++
	}
	if len(links.Pinterest) > 0 {
		socialCount++
	}
	if len(links.TikTok) > 0 {
		socialCount++
	}

	span.SetAttributes(
		attribute.Int("social_links_found", socialCount),
	)

	return links
}

func (hp *HtmlParser) extractOpenGraphMetadata(
	ctx context.Context,
	doc *html.Node,
) scraper.FacebookProperties {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractOpenGraphMetadata")
	defer span.End()

	ogTitle := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "property", "og:title"),
		"\n",
	)
	ogDescription := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "property", "og:description"),
		"\n",
	)

	span.SetAttributes(
		attribute.Bool("has_og_title", ogTitle != nil),
		attribute.Bool("has_og_description", ogDescription != nil),
	)

	return scraper.FacebookProperties{
		Title:       ogTitle,
		Description: ogDescription,
	}
}

func (hp *HtmlParser) extractTwitterCardMetadata(
	ctx context.Context,
	doc *html.Node,
) scraper.TwitterProperties {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractTwitterCardMetadata")
	defer span.End()

	// Note: There seems to be a bug here - title and description are swapped
	twitterTitle := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "property", "twitter:description"),
		"\n",
	)
	twitterDescription := joinTexts(
		htmlutil.ExtractMetaInfo(doc, "property", "twitter:title"),
		"\n",
	)

	span.SetAttributes(
		attribute.Bool("has_twitter_title", twitterTitle != nil),
		attribute.Bool("has_twitter_description", twitterDescription != nil),
	)

	return scraper.TwitterProperties{
		Title:       twitterTitle,
		Description: twitterDescription,
	}
}

func (hp *HtmlParser) extractEmails(
	ctx context.Context,
	node *html.Node,
) []string {
	tracer := otel.Tracer("scraper.parser")
	_, span := tracer.Start(ctx, "HtmlParser.extractEmails")
	defer span.End()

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
	res := ft.Keys(emailsSet)
	span.SetAttributes(attribute.Int("emails_found", len(res)))
	return res
}
