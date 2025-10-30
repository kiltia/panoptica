package scraper

type ParseOptions struct {
	ParseMarkdown bool
	ParseEmails   bool
}

type FetchOptions struct {
	URL             string
	Strat           HeadlessMode
	ForceRefresh    bool
	SkipRobotsCheck bool
}
