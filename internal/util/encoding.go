package util

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"
)

var encNamesMap = map[string]string{"cp-1251": "windows-1251"}

func ToUtf8(header http.Header, data io.ReadCloser) (string, string, error) {
	encodingName, err := detectEncoding(header, data)
	if err != nil {
		return "", "", err
	}
	enc, err := htmlindex.Get(encodingName)
	if err != nil {
		return "", "", err
	}
	reader := transform.NewReader(
		data,
		enc.NewDecoder(),
	)
	var decodedBytesBuffer bytes.Buffer
	defer decodedBytesBuffer.Reset()
	_, err = io.Copy(&decodedBytesBuffer, reader)
	if err != nil {
		return "", "", err
	}

	return decodedBytesBuffer.String(), encodingName, nil
}

func detectEncoding(header http.Header, data io.ReadCloser) (string, error) {
	contentType := header.Get("Content-Type")

	encodingName := parseCharset(contentType)
	if encodingName == "" {
		detector := chardet.NewTextDetector()
		var buff bytes.Buffer
		defer buff.Reset()
		_, err := io.Copy(&buff, data)
		if err != nil {
			return "", err
		}
		encodingDetectResult, err := detector.DetectBest(buff.Bytes())
		if err != nil {
			return "", err
		}
		encodingName = encodingDetectResult.Charset
		return encodingName, nil
	} else {
		encodinVal, exist := encNamesMap[encodingName]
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
