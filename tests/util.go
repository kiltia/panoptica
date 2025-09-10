package tests

import (
	"encoding/json"
	"errors"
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

func varToEnv(args ...string) (map[string]string, error) {
	if len(args)%2 != 0 {
		return nil, errors.New("bad num of args")
	}

	m := make(map[string]string)

	var k string
	for i, v := range args {
		if i%2 == 0 {
			k = v
		} else {
			m[k] = v
		}
	}

	return m, nil
}
