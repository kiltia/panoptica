// Package cache contains entities related to Mongo caching logic.
package mongodb

type Collection string

const (
	CollectionFastRotateHeadless Collection = "fast_rotate_headless"
	CollectionFastRotateSimple   Collection = "fast_rotate"
	CollectionRobots             Collection = "robots"
)
