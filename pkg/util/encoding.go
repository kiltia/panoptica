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

var encNamesMap = map[string]string{
	"cp-1251":  "windows-1251",
	"GB-18030": "gb18030",
}

func ToUtf8(header http.Header, data []byte) (string, string, error) {
	encodingName, err := detectEncoding(header, data)
	if err != nil {
		return "", "", err
	}

	enc, err := htmlindex.Get(encodingName)
	if err != nil {
		encodingName, err = autodetectEncoding(data)
		if err != nil {
			return "", "", err
		}
		enc, err = htmlindex.Get(encodingName)
		if err != nil {
			return "", "", err
		}
	}
	reader := transform.NewReader(
		io.NopCloser(bytes.NewReader(data)),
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

func detectEncoding(
	header http.Header,
	data []byte,
) (encodingName string, err error) {
	contentType := header.Get("Content-Type")

	encodingName = parseCharset(contentType)

	if encodingName == "" {
		encodingName, err = autodetectEncoding(data)
		if err != nil {
			return "", err
		}
	} else {
		if encodingVal, exists := encNamesMap[encodingName]; exists {
			return encodingVal, nil
		}
	}
	return encodingName, nil
}

func parseCharset(contentType string) string {
	parts := strings.SplitSeq(contentType, ";")
	for part := range parts {
		trimmed := strings.TrimSpace(part)
		if after, ok := strings.CutPrefix(trimmed, "charset="); ok {
			encoding := after
			if (strings.HasPrefix(encoding, `"`) && strings.HasSuffix(encoding, `"`)) ||
				(strings.HasPrefix(encoding, "'") && strings.HasSuffix(encoding, "'")) {
				quote := string(encoding[0])
				encoding = strings.TrimPrefix(encoding, quote)
				encoding = strings.TrimSuffix(encoding, quote)
			}
			return encoding
		}
	}
	return ""
}

func autodetectEncoding(data []byte) (encodingName string, err error) {
	detector := chardet.NewTextDetector()
	encodingDetectResult, err := detector.DetectBest(data)
	if err != nil {
		return "", err
	}
	encodingName = encodingDetectResult.Charset
	encodingVal, exist := encNamesMap[encodingName]
	if exist {
		return encodingVal, nil
	}
	return encodingName, nil
}
