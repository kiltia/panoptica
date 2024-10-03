package log

type LogEvent string

const (
	LogEventStartup              LogEvent = "startup"
	LogEventLogParsing           LogEvent = "log_parsing"
	LogEventFetching             LogEvent = "fetching"
	LogEventSimpleFetch          LogEvent = "simple_fetch"
	LogEventFullParse            LogEvent = "full_parse"
	LogEventUrlParse             LogEvent = "url_parse"
	LogEventTableParse           LogEvent = "table_parse"
	LogEventHeadlessFetch        LogEvent = "headless_fetch"
	LogEventServerRunning        LogEvent = "server_running"
	LogEventLimitMiddlware       LogEvent = "limit_middleware"
	LogEventLoadMonitor          LogEvent = "load_monitor"
	LogEventSimpleHandleError    LogEvent = "simple_handle_error"
	LogEventHeadlessHandleError  LogEvent = "headless_handle_error"
	LogEventRequest              LogEvent = "request"
	LogEventResponse             LogEvent = "response"
	LogEventProcessingRequest    LogEvent = "processing_request"
	LogEventProcessingResponse   LogEvent = "processing_response"
	LogEventUrlMetadata          LogEvent = "url_metadata"
	LogEventDomainMetadata       LogEvent = "domain_metadata"
	LogEventShutdown             LogEvent = "shutdown"
	LogEventClickHouseConnect    LogEvent = "clickhouse_connect"
	LogEventMetadataPush         LogEvent = "metadata_push"
	LogEventMetadataUnload       LogEvent = "metadata_unload"
	LogEventMetadataQueueMonitor LogEvent = "metadata_queue_monitor"
	LogEventCacheUpsert          LogEvent = "cache_upsert"
	LogEventCacheFetch           LogEvent = "cache_fetch"
)

// Implement [fmt.Stringer] interface.
func (e LogEvent) String() string {
	return string(e)
}
