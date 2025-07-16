package htmlparser

import (
	"regexp"
	"strings"

	"crawler/pkg/urls"
	ft "crawler/pkg/util/functools"
)

var (
	reInstagram = regexp.MustCompile(
		`^https?://(?:(?:w{3}|i|l)\.)?(?:instagram\.com|instagr\.am|instagr\.com)/.*$`,
	)
	reInstagramSkip = regexp.MustCompile(
		`^https?://(?:(?:w{3}|i|l)\.)?(?:instagram\.com|instagr\.am|instagr\.com)/(?:accounts|web|explore|p|reel|direct|stories|tags|about|developer|press|legal|terms|privacy|safety|support|help|shop|creators|business)(?:/.*)?$`,
	)
	reLinkedIn = regexp.MustCompile(
		`^https?://(?:(?:w{3,4}|m|[a-z]{2})\.)?(?:linkedin\.com|linked\.in)/(?:in|pub|profile|company|school|groups)/.*$`,
	)
	reFacebook = regexp.MustCompile(
		`^https?://(?:(?:w{3,4}|m|l|[a-z]{2}|[a-z]{2}-[a-z]{2})\.)?(?:facebook\.com|fb\.com|fb\.me)/.*$`,
	)
	reFacebookSkip = regexp.MustCompile(
		`^https?://(?:(?:w{3,4}|m|l|[a-z]{2}|[a-z]{2}-[a-z]{2})\.)?(?:facebook\.com|fb\.com|fb\.me)/(?:(?:plugins|media|events|images|video|careers|policies|create|legal|facebook)/|sharer\.php|login\.php|photo\.php|video\.php)(?:/.*)?$`,
	)
	reYouTube = regexp.MustCompile(
		`^https?://(?:(?:w{3}|[a-z]{2}|m|s)\.)?(?:youtube\.com|youtu\.be)/(?:channel/|c/|user/|@).*$`,
	)
	reTwitter = regexp.MustCompile(
		`^https?://(?:(?:w{3}|m)\.)?(?:twitter\.com|x\.com)/.*$`,
	)
	reTwitterSkip = regexp.MustCompile(
		`^https?://(?:(?:w{3}|m)\.)?(?:twitter\.com|x\.com)/(?:i|explore|home|notifications|messages|settings|signup|login|logout|search|hashtag|intent|compose|status|help|privacy|tos|ads|analytics|moments|lists|topics|spaces|support|business|developers|login_verification|account|subscriptions)(?:/.*)?$`,
	)
	rePinterest = regexp.MustCompile(
		`^https?://(?:(?:w{3}|[a-z]{2}|m)\.)?pinterest\.com/.*$`,
	)
	rePinterestSkip = regexp.MustCompile(
		`^https?://(?:(?:w{3}|[a-z]{2}|m)\.)?pinterest\.com/(?:pin|explore|topics|ideas|search|about|business|login|signup|help)(?:/.*)?$`,
	)
	reTikTok = regexp.MustCompile(
		`^https?://(?:w{3}\.)?tiktok\.com/@.*$`,
	)
)

func urlNormalize(s string) string {
	u, err := urls.ParseRawURL(s)
	if err != nil {
		return ""
	}

	u.RawQuery = ""
	u.Host = strings.TrimPrefix(u.Host, "www.")
	u.Path = strings.TrimSuffix(u.Path, "/")
	u.Scheme = "https"

	return u.String()
}

func urlFilter(
	re *regexp.Regexp,
	skipRe *regexp.Regexp,
) func([]string) []string {
	return func(urls []string) []string {
		return ft.Unique(
			ft.Filter(
				ft.Map(
					ft.Filter(
						urls,
						func(s string) bool {
							if skipRe != nil {
								return re.MatchString(s) &&
									!skipRe.MatchString(s)
							}
							return re.MatchString(s)
						},
					),
					urlNormalize,
				),
				func(s string) bool { return len(s) != 0 },
			),
		)
	}
}

var (
	instagramUrlFilter = urlFilter(reInstagram, reInstagramSkip)
	linkedUrlFilter    = urlFilter(reLinkedIn, nil)
	facebookUrlFilter  = urlFilter(reFacebook, reFacebookSkip)
	youtubeUrlFilter   = urlFilter(reYouTube, nil)
	twitterUrlFilter   = urlFilter(reTwitter, reTwitterSkip)
	pinterestUrlFilter = urlFilter(rePinterest, rePinterestSkip)
	tiktokUrlFilter    = urlFilter(reTikTok, nil)
)
