package urls

import (
	"slices"
	"strings"
	"sync"

	"crawler/pkg/util/functools"
)

var (
	PriorityLinksMinSize = 10000
	PriorityLinksMaxSize = 0
)

var SizeInitializer sync.Once

// priorityLinkSet - set of priority keywords for different languages
var priorityLinkSet = map[string]struct{}{
	// General English keywords
	"about":    {}, // About us
	"contact":  {}, // Contact
	"info":     {}, // Information
	"addr":     {}, // Address
	"-us":      {}, // About us (-us suffix)
	"index":    {}, // Main page
	"priva":    {}, // Privacy/confidentiality
	"home":     {}, // Home
	"proje":    {}, // Projects
	"location": {}, // Location
	"product":  {}, // Products
	"company":  {}, // Company
	"ation":    {}, // Information (suffix)
	"legal":    {}, // Legal information
	"default":  {}, // Default page
	"ement":    {}, // Management (suffix)
	"refer":    {}, // Reference
	"team":     {}, // Team
	"polic":    {}, // Policy
	"profile":  {}, // Profile
	"firm":     {}, // Firm
	"regul":    {}, // Regulation

	// German keywords
	"konta": {}, // Contact
	"press": {}, // Press
	"ueber": {}, // Über - about us
	"date":  {}, // Date
	"serv":  {}, // Service
	"start": {}, // Start page
	"leist": {}, // Leistung - services
	"aktue": {}, // Aktuell - current
	"unter": {}, // Unternehmen - company

	// Dutch keywords
	"over":  {}, // Over - about us
	"nieuw": {}, // News
	"voor":  {}, // For
	"arden": {}, // Standards

	// French keywords
	"menti": {}, // Mentions
	"alite": {}, // Quality (-alité suffix)
	"nous":  {}, // We

	// Spanish keywords
	"empresa": {}, // Company
	"quienes": {}, // Who we are
	"somos":   {}, // We are

	// Italian keywords
	"contatti":   {}, // Contacts
	"siamo":      {}, // We are
	"azienda":    {}, // Company
	"contattaci": {}, // Contact us
	"acion":      {}, // Action (-azione suffix)

	// Polish keywords
	"nosci": {}, // News (-ności suffix)
	"polit": {}, // Policy
	"o-nas": {}, // About us
	"stron": {}, // Page
	"ofert": {}, // Offer

	// Czech keywords
	"podmi":  {}, // Company (podmínky conditions)
	"obchod": {}, // Commerce
	"osobn":  {}, // Personal

	// Finnish keywords
	"yhtey":   {}, // Yhteystiedot - contact information
	"tieto":   {}, // Tietoa - information
	"palvel":  {}, // Palvelut - services
	"etusivu": {}, // Main page
	"yrity":   {}, // Yritys - company
	"toimi":   {}, // Toiminta - activity

	// Swedish keywords
	"om-os":    {}, // Om oss - about us
	"nyheter":  {}, // News
	"foretag":  {}, // Företag - company
	"tjanster": {}, // Tjänster - services

	// Danish keywords
	"forside": {}, // Main page
	"nyheder": {}, // News

	// Slovak keywords
	"spolocnosti": {}, // Společnosti - companies
	"spolecnosti": {}, // Spelling variant

	// Portuguese keywords
	"sobre":    {}, // About us
	"contato":  {}, // Contact
	"nosotros": {}, // We

	// Other languages
	"accueil":    {}, // French - main page
	"sucursales": {}, // Spanish - branches
	"kapcsolat":  {}, // Hungarian - contact
}

func slidingWindow(s string, size int) map[string]struct{} {
	out := make(map[string]struct{})
	for i := 0; i < len(s)-size+1; i++ {
		out[s[i:i+size]] = struct{}{}
	}
	return out
}

func getWindows(s string, minSize int, maxSize int) map[string]struct{} {
	out := make(map[string]struct{})
	for size := minSize; size <= maxSize; size++ {
		windowResult := slidingWindow(s, size)
		for k := range windowResult {
			out[k] = struct{}{}
		}
	}
	return out
}

func IsPriorityLink(url ScrapedURL) bool {
	parsedURL, err := ParseRawURL(strings.ToLower(url.ResolvedURL))
	if err != nil {
		return false
	}
	path := parsedURL.Path
	ss := getWindows(
		path,
		PriorityLinksMinSize,
		PriorityLinksMaxSize,
	)

	for k := range ss {
		if _, ok := priorityLinkSet[k]; ok {
			return true
		}
	}

	return false
}

func GetPriorityLinks(urls []ScrapedURL, n int) []ScrapedURL {
	SizeInitializer.Do(func() {
		for s := range priorityLinkSet {
			PriorityLinksMinSize = min(PriorityLinksMinSize, len(s))
			PriorityLinksMaxSize = max(PriorityLinksMaxSize, len(s))
		}
	})
	if len(urls) <= n {
		return urls
	}

	highPriority := functools.Filter(
		urls,
		IsPriorityLink,
	)

	lowPriority := functools.Filter(
		urls,
		func(u ScrapedURL) bool {
			return !IsPriorityLink(u)
		},
	)

	slices.SortFunc(lowPriority, func(a, b ScrapedURL) int {
		return len([]rune(a.ResolvedURL)) - len([]rune(b.ResolvedURL))
	})
	slices.SortFunc(highPriority, func(a, b ScrapedURL) int {
		return len([]rune(a.ResolvedURL)) - len([]rune(b.ResolvedURL))
	})

	highPriority = highPriority[:min(n, len(highPriority))]

	return append(
		highPriority,
		lowPriority[:n-len(highPriority)]...,
	)
}
