package log

type LogEvent string

const (
	LogEventStartup             LogEvent = "startup"
	LogEventLogParsing          LogEvent = "log_parsing"
	LogEventFetching            LogEvent = "fetching"
	LogEventSimpleFetch         LogEvent = "simple_fetch"
	LogEventParse               LogEvent = "parse"
	LogEventHeadlessFetch       LogEvent = "headless_fetch"
	LogEventServerRunning       LogEvent = "server_running"
	LogEventSimpleHandleError   LogEvent = "simple_handle_error"
	LogEventHeadlessHandleError LogEvent = "headless_handle_error"
	LogEventRequest             LogEvent = "request"
	LogEventResponse            LogEvent = "response"
	LogEventProcessingRequest   LogEvent = "processing_request"
	LogEventProcessingError     LogEvent = "processing_error"
	LogEventShutdown            LogEvent = "shutdown"
)

// Implement [fmt.Stringer] interface.
func (e LogEvent) String() string {
	return string(e)
}
