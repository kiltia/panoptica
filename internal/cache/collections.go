// Package cache contains entities related to Mongo caching logic.
package cache

type Collection string

const (
	CollectionFastRotateHeadless Collection = "fast_rotate_headless"
	CollectionFastRotateSimple   Collection = "fast_rotate"
	CollectionRobots             Collection = "robots"
)
