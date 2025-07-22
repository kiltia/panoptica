package util

import "encoding/json"

type JSONString string

func (js *JSONString) UnmarshalJSON(b []byte) error {
	*js = JSONString(b)
	return nil
}

func ObjectToMap(obj any) (map[string]any, error) {
	var m map[string]any
	data, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func FilterMapKeys(
	fields []string,
	m map[string]any,
) (map[string]any, error) {
	mapResp := make(map[string]any)
	for _, field := range fields {
		if v, ok := m[field]; ok {
			mapResp[field] = v
		}
	}
	return mapResp, nil
}
