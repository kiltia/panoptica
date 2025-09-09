package tests

import (
	"encoding/json"
	"io"
)

func readBodyToMap(rc io.ReadCloser) (map[string]any, error) {
	body, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rc.Close()
	}()

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
