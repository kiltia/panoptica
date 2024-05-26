package stype

import (
	"fmt"
	"strings"
)

const (
	Mongodb CacheStorageType = iota
	// TODO(evgenymng): support more cache storages
)

type CacheStorageType uint8

func (t CacheStorageType) String() string {
	if b, err := t.MarshalText(); err == nil {
		return string(b)
	} else {
		return "unknown"
	}
}

func Parse(s string) (CacheStorageType, error) {
	switch strings.ToLower(s) {
	case "mongodb":
		return Mongodb, nil
	}

	var t CacheStorageType
	return t, fmt.Errorf("not a valid cache storage: %q", s)
}

func (t CacheStorageType) MarshalText() ([]byte, error) {
	switch t {
	case Mongodb:
		return []byte("mongodb"), nil
	}

	return nil, fmt.Errorf("not a valid cache storage: %d", t)
}

func (t *CacheStorageType) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}
