package metadata

type Metadata interface {
	InsertQuery() string
	QueryParams() []any
}
