package htmlparser

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"crawler/internal/util"
)

var ignoredExtensions = []string{
	"avi",
	"csv",
	"doc",
	"docx",
	"dotx",
	"exe",
	"gif",
	"jpeg",
	"jpg",
	"mp3",
	"odt",
	"pdf",
	"png",
	"rar",
	"rtf",
	"sha512",
	"wav",
	"wmv",
	"xls",
	"xlsx",
	"xml",
	"zip",
}

var (
	reInstagram = regexp.MustCompile(
		`^https?://(?:www\.)?(?:instagram\.com|instagr\.am|instagr\.com)/.*`,
	)
	reLinkedIn = regexp.MustCompile(
		`^https?://(?:www\.)?(?:linkedin\.com|linked\.in|linkedin\.cn)/(?:in|pub|profile|company|school|groups)/.*`,
	)
	reFacebook = regexp.MustCompile(
		`^https?://(?:www\.)?(?:facebook\.com|fb\.com|facebook\.net)/.*`,
	)
	reFacebookSkip = regexp.MustCompile(
		`^https?://(?:www\.)?(?:facebook\.com|fb\.com|facebook\.net)/(?:(?:plugins|media|events|images|video|careers|policies|create|legal|facebook)/|sharer\.php|login\.php|photo\.php|video\.php)(?:/|$)`,
	)
	reYouTube = regexp.MustCompile(
		`^https?://(?:www\.)?(?:youtube\.com|youtu\.be)/.*`,
	)
	reTwitter = regexp.MustCompile(
		`^https?://(?:www\.)?(?:twitter\.com|x\.com)/.*`,
	)
	rePinterest = regexp.MustCompile(`^https?://(?:www\.)?pinterest\.com/.*`)
	reTikTok    = regexp.MustCompile(`^https?://(?:www\.)?tiktok\.com/.*`)
)

func urlFilter(
	re *regexp.Regexp,
	skipRe *regexp.Regexp,
) func([]string) []string {
	return func(urls []string) []string {
		return util.Unique(
			util.Filter(
				urls,
				func(s string) bool {
					if skipRe != nil {
						return re.MatchString(s) && !skipRe.MatchString(s)
					}
					return re.MatchString(s)
				},
			),
		)
	}
}

var (
	instagramUrlFilter = urlFilter(reInstagram, nil)
	linkedUrlFilter    = urlFilter(reLinkedIn, nil)
	facebookUrlFilter  = urlFilter(reFacebook, reFacebookSkip)
	youtubeUrlFilter   = urlFilter(reYouTube, nil)
	twitterUrlFilter   = urlFilter(reTwitter, nil)
	pinterestUrlFilter = urlFilter(rePinterest, nil)
	tiktokUrlFilter    = urlFilter(reTikTok, nil)
)

func joinUrls(baseUrlStr string, urlStr string) (string, *UrlParseError) {
	baseURL, err := url.Parse(baseUrlStr)
	if err != nil {
		return "", &UrlParseError{baseUrlStr, UrlTypeBase, err.Error()}
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", &UrlParseError{urlStr, UrlTypeParsed, err.Error()}
	}
	resolvedURL := baseURL.ResolveReference(parsedURL).String()
	return resolvedURL, nil
}

func joinTexts(texts []string, sep string) *string {
	if len(texts) == 0 {
		return nil
	} else {
		text := strings.Join(texts, sep)
		return &text
	}
}

func getPathText(finalUrl string) string {
	parsedURL, _ := url.Parse(finalUrl)
	urlString := fmt.Sprintf(
		"%s %s %s",
		parsedURL.Path,
		parsedURL.RawQuery,
		parsedURL.Fragment,
	)

	nonWordCharRegex := regexp.MustCompile(`[\W_]+`)
	urlString = nonWordCharRegex.ReplaceAllString(urlString, " ")

	spaceRegex := regexp.MustCompile(`\s+`)
	urlString = spaceRegex.ReplaceAllString(urlString, " ")

	urlString = strings.TrimSpace(urlString)

	return urlString
}
