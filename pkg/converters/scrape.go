// Package converters contains shared conversion functions for scraper proto/service conversions
package converters

import (
	"encoding/json"
	"fmt"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"
	"crawler/pkg/cache"
	"crawler/pkg/cert"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	stderrors "errors"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ConvertReqFromProto converts proto ScrapeRequest to service ScrapeRequest
func ConvertReqFromProto(
	in *scraperapi.ScrapeRequest,
) (*scraper.ScrapeRequest, error) {
	if in == nil {
		return nil, fmt.Errorf("cannot convert nil ScrapeRequest")
	}
	return &scraper.ScrapeRequest{
		URL:             in.Url,
		HeadlessMode:    scraper.HeadlessMode(in.HeadlessMode),
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
		ParseMarkdown:   in.ParseMarkdown,
		ParseEmails:     in.ParseEmails,
		DebugSleep:      int(in.DebugSleep),
	}, nil
}

// ConvertReqToProto converts service ScrapeRequest to proto ScrapeRequest
func ConvertReqToProto(
	in *scraper.ScrapeRequest,
) *scraperapi.ScrapeRequest {
	return &scraperapi.ScrapeRequest{
		Url:             in.URL,
		HeadlessMode:    scraperapi.HeadlessMode(in.HeadlessMode),
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
		ParseMarkdown:   in.ParseMarkdown,
		ParseEmails:     in.ParseEmails,
		DebugSleep:      int32(in.DebugSleep),
	}
}

// ConvertCrawlerErrorToProto converts service CrawlerError to proto CrawlerError
func ConvertCrawlerErrorToProto(
	in *errors.CrawlerError,
) *scraperapi.CrawlerError {
	if in == nil {
		return nil
	}
	return &scraperapi.CrawlerError{
		Type:           string(in.Type),
		Code:           string(in.Code),
		Reason:         in.Reason,
		ErrorRepr:      in.ErrorRepr,
		HeadlessNeeded: in.HeadlessNeeded,
		Retryable:      in.Retryable,
	}
}

// ConvertCrawlerErrorFromProto converts proto CrawlerError to service CrawlerError
func ConvertCrawlerErrorFromProto(
	in *scraperapi.CrawlerError,
) *errors.CrawlerError {
	if in == nil {
		return nil
	}
	return &errors.CrawlerError{
		Type:           errors.ErrorType(in.Type),
		Code:           errors.ErrorCode(in.Code),
		Reason:         in.Reason,
		ErrorRepr:      in.ErrorRepr,
		HeadlessNeeded: in.HeadlessNeeded,
		Retryable:      in.Retryable,
	}
}

// ConvertCacheInfoToProto converts service CacheInfo to proto CacheInfo
func ConvertCacheInfoToProto(
	in *cache.CacheEntry[cache.CachedWebpage],
) *scraperapi.CacheInfo {
	if in == nil {
		return nil
	}
	return &scraperapi.CacheInfo{
		Id:           in.ID,
		LastModified: timestamppb.New(in.LastModified),
		IsFromCache:  in.IsFromCache,
	}
}

// ConvertCacheInfoFromProto converts proto CacheInfo to service CacheInfo
func ConvertCacheInfoFromProto(
	in *scraperapi.CacheInfo,
) *cache.CacheEntry[cache.CachedWebpage] {
	if in == nil {
		return nil
	}
	return &cache.CacheEntry[cache.CachedWebpage]{
		ID:           in.Id,
		LastModified: in.LastModified.AsTime(),
		IsFromCache:  in.IsFromCache,
	}
}

// ConvertCertificateInfoToProto converts service CertificateInfo to proto CertificateInfo
func ConvertCertificateInfoToProto(
	in *cert.CertificateInfo,
) *scraperapi.CertificateInfo {
	if in == nil {
		return nil
	}
	return &scraperapi.CertificateInfo{
		SerialNumber: in.SerialNumber,
		NotBefore:    in.NotBefore,
		NotAfter:     in.NotAfter,
		Subject: &scraperapi.CertificateSubject{
			CommonName:                      in.Subject.CommonName,
			SerialNumber:                    in.Subject.SerialNumber,
			LocalityName:                    in.Subject.LocalityName,
			StateOrProvinceName:             in.Subject.StateOrProvinceName,
			OrganizationName:                in.Subject.OrganizationName,
			OrganizationUnitName:            in.Subject.OrganizationUnitName,
			Name:                            in.Subject.Name,
			Surname:                         in.Subject.Surname,
			GivenName:                       in.Subject.GivenName,
			Initials:                        in.Subject.Initials,
			GenerationQualifier:             in.Subject.GenerationQualifier,
			Title:                           in.Subject.Title,
			CountryName:                     in.Subject.CountryName,
			Pseudonym:                       in.Subject.Pseudonym,
			DomainComponent:                 in.Subject.DomainComponent,
			EmailAddress:                    in.Subject.EmailAddress,
			BusinessCategory:                in.Subject.BusinessCategory,
			JurisdictionCountryName:         in.Subject.JurisdictionCountryName,
			JurisdictionStateOrProvinceName: in.Subject.JurisdictionStateOrProvinceName,
			OrganizationalUnitName:          in.Subject.OrganizationalUnitName,
			StreetAddress:                   in.Subject.StreetAddress,
			PostalCode:                      in.Subject.PostalCode,
			Duplicated:                      in.Subject.Duplicated,
		},
	}
}

// ConvertCertificateInfoFromProto converts proto CertificateInfo to service CertificateInfo
func ConvertCertificateInfoFromProto(
	in *scraperapi.CertificateInfo,
) *cert.CertificateInfo {
	if in == nil {
		return nil
	}

	certInfo := &cert.CertificateInfo{
		SerialNumber: in.SerialNumber,
		NotBefore:    in.NotBefore,
		NotAfter:     in.NotAfter,
	}

	if in.Subject != nil {
		certInfo.Subject = cert.CertificateSubject{
			CommonName:                      in.Subject.CommonName,
			SerialNumber:                    in.Subject.SerialNumber,
			LocalityName:                    in.Subject.LocalityName,
			StateOrProvinceName:             in.Subject.StateOrProvinceName,
			OrganizationName:                in.Subject.OrganizationName,
			OrganizationUnitName:            in.Subject.OrganizationUnitName,
			Name:                            in.Subject.Name,
			Surname:                         in.Subject.Surname,
			GivenName:                       in.Subject.GivenName,
			Initials:                        in.Subject.Initials,
			GenerationQualifier:             in.Subject.GenerationQualifier,
			Title:                           in.Subject.Title,
			CountryName:                     in.Subject.CountryName,
			Pseudonym:                       in.Subject.Pseudonym,
			DomainComponent:                 in.Subject.DomainComponent,
			EmailAddress:                    in.Subject.EmailAddress,
			BusinessCategory:                in.Subject.BusinessCategory,
			JurisdictionCountryName:         in.Subject.JurisdictionCountryName,
			JurisdictionStateOrProvinceName: in.Subject.JurisdictionStateOrProvinceName,
			OrganizationalUnitName:          in.Subject.OrganizationalUnitName,
			StreetAddress:                   in.Subject.StreetAddress,
			PostalCode:                      in.Subject.PostalCode,
			Duplicated:                      in.Subject.Duplicated,
		}
	}

	return certInfo
}

// ConvertHtmlDataToProto converts service HTMLData to proto HtmlData
func ConvertHtmlDataToProto(in *scraper.HTMLData) *scraperapi.HtmlData {
	if in == nil {
		return nil
	}

	var urls []*scraperapi.ScrapedURL
	for _, url := range in.Urls {
		urls = append(urls, &scraperapi.ScrapedURL{
			Original:   url.Original,
			Resolved:   url.Resolved,
			Type:       url.Type,
			TagName:    url.TagName,
			AnchorText: url.AnchorText,
		})
	}

	return &scraperapi.HtmlData{
		Title:    in.Title,
		Header:   in.Header,
		Footer:   in.Footer,
		Urls:     urls,
		Keywords: in.Keywords,
		SocialLinks: &scraperapi.SocialLinks{
			Facebook:  in.SocialLinks.Facebook,
			Twitter:   in.SocialLinks.Twitter,
			Instagram: in.SocialLinks.Instagram,
			Youtube:   in.SocialLinks.YouTube,
			Linkedin:  in.SocialLinks.LinkedIn,
			Pinterest: in.SocialLinks.Pinterest,
			Tiktok:    in.SocialLinks.TikTok,
		},
		FacebookProperties: &scraperapi.Properties{
			Title:       in.FacebookProperties.Title,
			Description: in.FacebookProperties.Description,
		},
		TwitterProperties: &scraperapi.Properties{
			Title:       in.TwitterProperties.Title,
			Description: in.TwitterProperties.Description,
		},
		Emails:       in.Emails,
		Description:  in.Description,
		PageHtml:     in.PageHTML,
		PageMarkdown: in.PageMarkdown,
		FullText:     in.FullText,
		Warnings:     in.Warnings,
	}
}

// ConvertHtmlDataFromProto converts proto HtmlData to service HTMLData
func ConvertHtmlDataFromProto(in *scraperapi.HtmlData) scraper.HTMLData {
	if in == nil {
		return scraper.HTMLData{}
	}

	htmlData := scraper.HTMLData{
		Title:        in.Title,
		Header:       in.Header,
		Footer:       in.Footer,
		Keywords:     in.Keywords,
		Emails:       in.Emails,
		Description:  in.Description,
		PageHTML:     in.PageHtml,
		PageMarkdown: in.PageMarkdown,
		FullText:     in.FullText,
		Warnings:     in.Warnings,
	}

	// Convert URLs
	for _, url := range in.Urls {
		htmlData.Urls = append(htmlData.Urls, urls.ScrapedURL{
			Original:   url.Original,
			Resolved:   url.Resolved,
			Type:       url.Type,
			TagName:    url.TagName,
			AnchorText: url.AnchorText,
		})
	}

	// Convert social links
	if in.SocialLinks != nil {
		htmlData.SocialLinks = scraper.SocialLinks{
			Facebook:  in.SocialLinks.Facebook,
			Twitter:   in.SocialLinks.Twitter,
			Instagram: in.SocialLinks.Instagram,
			YouTube:   in.SocialLinks.Youtube,
			LinkedIn:  in.SocialLinks.Linkedin,
			Pinterest: in.SocialLinks.Pinterest,
			TikTok:    in.SocialLinks.Tiktok,
		}
	}

	// Convert Facebook properties
	if in.FacebookProperties != nil {
		htmlData.FacebookProperties = scraper.FacebookProperties{
			Title:       in.FacebookProperties.Title,
			Description: in.FacebookProperties.Description,
		}
	}

	// Convert Twitter properties
	if in.TwitterProperties != nil {
		htmlData.TwitterProperties = scraper.TwitterProperties{
			Title:       in.TwitterProperties.Title,
			Description: in.TwitterProperties.Description,
		}
	}

	return htmlData
}

// ConvertRespToProto converts service ScrapeResponse to proto ScrapeResponse
func ConvertRespToProto(
	in *scraper.ScrapeResponse,
	request *scraperapi.ScrapeRequest,
) *scraperapi.ScrapeResponse {
	return &scraperapi.ScrapeResponse{
		OriginalUrl:     in.OriginalURL,
		FinalUrl:        in.FinalURL,
		StatusCode:      int32(in.StatusCode),
		Error:           ConvertCrawlerErrorToProto(in.Error),
		Cache:           ConvertCacheInfoToProto(in.Cache),
		Redirects:       in.Redirects,
		TriedUrlOptions: in.TriedURLOptions,
		CertificateInfo: ConvertCertificateInfoToProto(in.CertificateInfo),
		HeadlessUsed:    in.HeadlessUsed,
		Encoding:        in.Encoding,
		UserAgent:       in.UserAgent,
		Request:         request,
		ResponseSize: func() int64 {
			if in.ResponseSize == nil {
				return 0
			}
			return *in.ResponseSize
		}(),
		ResponseTime: func() float64 {
			if in.ResponseTime == nil {
				return 0
			}
			return *in.ResponseTime
		}(),
		HtmlData: ConvertHtmlDataToProto(&in.HtmlData),
	}
}

func ConvertTaskResultToProto(in executor.TaskResult) (*executorapi.TaskResult, error) {
	tr := &executorapi.TaskResult{
		SourceUrl: in.SourceURL,
	}

	m := make(map[string]any)
	if err := json.Unmarshal(in.Analysis, &m); err != nil {
		return nil, fmt.Errorf("unmarshalling analysis: %w", err)
	}

	if in.Analysis != nil {
		var err error
		tr.Analysis, err = structpb.NewStruct(m)
		if err != nil {
			return nil, fmt.Errorf("converting analysis to struct: %w", err)
		}
		// todo: convert analysis
	}

	if in.Error != nil {
		tr.Error = &scraperapi.CrawlerError{Reason: in.Error.Error()}
	}

	return tr, nil
}

func ConvExecutionResultToProto(
	in *executor.ExecutionResult,
) (*executorapi.ExecutionResult, error) {
	if in == nil {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"unexpected nil execution result",
		)
	}

	results := make([]*executorapi.TaskResult, len(in.Results))
	var errs []error
	for i, r := range in.Results {
		var err error
		results[i], err = ConvertTaskResultToProto(r)
		if err != nil {
			return nil, fmt.Errorf("converting task result: %w", err)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}

	reducedResult, err := ConvertTaskResultToProto(in.ReducedResult)
	if err != nil {
		errs = append(errs, err)
	}

	return &executorapi.ExecutionResult{
		Results:       results,
		ReducedResult: reducedResult,
	}, stderrors.Join(errs...)
}

// ConvertRespFromProto converts proto ScrapeResponse to service ScrapeResponse
func ConvertRespFromProto(
	in *scraperapi.ScrapeResponse,
) *scraper.ScrapeResponse {
	response := &scraper.ScrapeResponse{
		OriginalURL:     in.OriginalUrl,
		Error:           ConvertCrawlerErrorFromProto(in.Error),
		Cache:           ConvertCacheInfoFromProto(in.Cache),
		TriedURLOptions: in.TriedUrlOptions,
	}

	// Set FetchResult fields
	response.FetchResult = scraper.FetchResult{
		Cache:        ConvertCacheInfoFromProto(in.Cache),
		StatusCode:   int16(in.StatusCode),
		Redirects:    in.Redirects,
		FinalURL:     in.FinalUrl,
		HeadlessUsed: in.HeadlessUsed,
		Encoding:     in.Encoding,
		UserAgent:    in.UserAgent,
	}

	// Convert response size and time
	if in.ResponseSize > 0 {
		size := in.ResponseSize
		response.ResponseSize = &size
	}

	if in.ResponseTime > 0 {
		time := in.ResponseTime
		response.ResponseTime = &time
	}

	// Set ParserResult fields
	response.ParserResult = scraper.ParserResult{
		HtmlData:        ConvertHtmlDataFromProto(in.HtmlData),
		CertificateInfo: ConvertCertificateInfoFromProto(in.CertificateInfo),
	}

	// Convert request if present
	if in.Request != nil {
		response.Request = scraper.ScrapeRequest{
			URL:             in.Request.Url,
			HeadlessMode:    scraper.HeadlessMode(in.Request.HeadlessMode),
			ForceRefresh:    in.Request.ForceRefresh,
			SkipRobotsCheck: in.Request.SkipRobotsCheck,
			ParseMarkdown:   in.Request.ParseMarkdown,
			ParseEmails:     in.Request.ParseEmails,
			DebugSleep:      int(in.Request.DebugSleep),
		}
	}

	return response
}
