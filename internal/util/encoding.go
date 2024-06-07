package util

import (
	"io"
	"net/http"
	"strings"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"
)

var UndefineEncodingsNames = map[string]string{"cp-1251": "windows-1251"}

func ToUtf8(header http.Header, data []byte) (string, string, error) {
	encodingName, err := detectEncoding(header, data)
	if err != nil {
		return "", "", err
	}
	enc, err := htmlindex.Get(encodingName)
	if err != nil {
		return "", "", err
	}
	reader := transform.NewReader(
		strings.NewReader(string(data)),
		enc.NewDecoder(),
	)
	decodedBytes, err := io.ReadAll(reader)
	if err != nil {
		return "", "", err
	}
	return string(decodedBytes), encodingName, nil

}

func detectEncoding(header http.Header, data []byte) (string, error) {
	contentType := header.Get("Content-Type")

	encodingName := parseCharset(contentType)
	if encodingName == "" {
		detector := chardet.NewTextDetector()
		encodingDetectResult, err := detector.DetectBest(data)
		if err != nil {
			return "", err
		}
		encodingName = encodingDetectResult.Charset
		return encodingName, nil
	} else {
		encodinVal, exist := UndefineEncodingsNames[encodingName]
		if exist {
			return encodinVal, nil
		}
		return encodingName, nil
	}
}

func parseCharset(contentType string) string {
	parts := strings.Split(contentType, ";")
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if strings.HasPrefix(trimmed, "charset=") {
			return strings.TrimPrefix(trimmed, "charset=")
		}
	}
	return ""
}
