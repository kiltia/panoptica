package cache

import "time"

type CacheEntry[T any] struct {
	Id           string    `json:"-"             bson:"_id,omitempty"`
	LastModified time.Time `json:"last_modified" bson:"last_modified,omitempty"`
	Data         T         `json:"-"             bson:"data,omitempty"`
}
