package log

// Logger event tag. Guaranteed to be present in every log message.
//
// It defaults to the [TagUnset].
//
// [Tag] is a lightweight identifier. It is simply a [uint] under the hood,
// which transforms into [string] when needed.
type Tag uint

const (
	TagUnset Tag = iota
	TagUnknown

	TagStartup
	TagLogParsing
	TagFetching
	TagSimpleFetch
	TagFullParse
	TagUrlParse
	TagTableParse
	TagHeadlessFetch
	TagServerRunning
	TagLimitMiddlware
	TagSimpleHandleError
	TagHeadlessHandleError
	TagRequest
	TagResponse
	TagProcessingRequest
	TagProcessingResponse
	TagUrlMetadata
	TagDomainMetadata
	TagShutdown
	TagClickHouseConnect
	TagMetadataPush
	TagMetadataUnload
	TagMetadataQueueMonitor
	TagCacheUpsert
	TagCacheFetch
	TagModelEvaluation
)

var tagToString = map[Tag]string{
	TagStartup:              "startup",
	TagLogParsing:           "log_parsing",
	TagFetching:             "fetching",
	TagSimpleFetch:          "simple_fetch",
	TagFullParse:            "full_parse",
	TagUrlParse:             "url_parse",
	TagTableParse:           "table_parse",
	TagHeadlessFetch:        "headless_fetch",
	TagServerRunning:        "server_running",
	TagLimitMiddlware:       "limit_middleware",
	TagSimpleHandleError:    "simple_handle_error",
	TagHeadlessHandleError:  "headless_handle_error",
	TagRequest:              "request",
	TagResponse:             "response",
	TagProcessingRequest:    "processing_request",
	TagProcessingResponse:   "processing_response",
	TagUrlMetadata:          "url_metadata",
	TagDomainMetadata:       "domain_metadata",
	TagShutdown:             "shutdown",
	TagClickHouseConnect:    "clickhouse_connect",
	TagMetadataPush:         "metadata_push",
	TagMetadataUnload:       "metadata_unload",
	TagMetadataQueueMonitor: "metadata_queue_monitor",
	TagCacheUpsert:          "cache_upsert",
	TagCacheFetch:           "cache_fetch",
	TagModelEvaluation:      "model_evaluation",
}

// Implement [fmt.Stringer] interface.
func (e Tag) String() string {
	if tag, ok := tagToString[e]; ok {
		return tag
	}
	return TagUnknown.String()
}
