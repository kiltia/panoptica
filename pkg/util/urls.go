package util

import (
	"net/url"
	"strings"

	"crawler/pkg/log"

	"go.uber.org/zap"
)

var IgnoredExtensions = []string{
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

func GetDomain(input string) (string, error) {
	parsedUrl, err := url.Parse(input)
	if err != nil {
		log.S.Errorw("Error while parsing URL", zap.Error(err))
		return "", err
	}
	if parsedUrl.Scheme == "" {
		parsedUrl.Host = strings.Split(input, "/")[0]
	}
	domain := strings.TrimPrefix(parsedUrl.Host, "www.")

	return domain, nil
}
