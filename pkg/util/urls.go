package util

import (
	"net/url"
	"strings"

	"crawler/pkg/log"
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
		log.S.Error("Error while parsing URL")
		return "", err
	}
	if parsedUrl.Scheme == "" {
		parsedUrl.Host = strings.Split(input, "/")[0]
	}
	domain := strings.TrimPrefix(parsedUrl.Host, "www.")

	return domain, nil
}
