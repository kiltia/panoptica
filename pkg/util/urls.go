package util

import (
	"net/url"
	"strings"

	"go.uber.org/zap"
)

var IgnoredExtensions = []string{
	"avi",
	"css",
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
	"ico",
}

func GetDomain(input string) (string, error) {
	parsedUrl, err := url.Parse(input)
	if err != nil {
		zap.S().Errorw("Error while parsing URL", "error", err)
		return "", err
	}
	if parsedUrl.Scheme == "" {
		parsedUrl.Host = strings.Split(input, "/")[0]
	}
	domain := strings.TrimPrefix(parsedUrl.Host, "www.")

	return domain, nil
}
