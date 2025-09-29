package scraper

type ParseOptions struct {
	ParseMarkdown bool
	ParseEmails   bool
}

type FetchOptions struct {
	URL                   string
	Strat                 ScrapingMode
	HeadlessRandomPercent int
	ForceRefresh          bool
	SkipRobotsCheck       bool
}
