package util

import (
	"net/url"
	"strings"

	"go.uber.org/zap"
)

var UsefulExtensions = []string{
	".html",
}

func GetDomain(input string) (string, error) {
	if !strings.Contains(input, "://") {
		input = "http://" + input
	}
	parsedUrl, err := url.Parse(input)
	if err != nil {
		zap.S().Errorw("Error while parsing URL", "error", err)
		return "", err
	}
	if parsedUrl.Scheme == "" {
		parsedUrl.Host = strings.Split(input, "/")[0]
	}

	return parsedUrl.Host, nil
}
