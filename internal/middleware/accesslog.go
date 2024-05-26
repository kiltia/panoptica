package middleware

import (
	"time"

	"crawler/internal"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func AccessLogMiddleware(ctx *gin.Context) {
	if ctx.Request.URL.Path == "/ping" {
		ctx.Next()
		return
	}

	// access log
	startTime := time.Now()
	query := ctx.Request.URL.Query()
	fields := log.Fields{
		"request_path":   ctx.Request.URL.Path,
		"request_params": query,
		"request_host":   ctx.Request.URL.Hostname(),
		"url":            query.Get("url"),
		"trace_id":       ctx.Request.Header.Get(internal.TRACE_ID_HEADER),
	}

	ctx.Next()

	status := ctx.Writer.Status()
	fields["status_code"] = status
	if status >= 400 {
		fields["exc_info"] = true // NOTE(evgenymng): is it okay?
	}

	if metaInfo, ok := ctx.Get("meta"); ok {
		fields["meta"] = metaInfo
	}
	if errorInfo, ok := ctx.Get("error"); ok {
		fields["error"] = errorInfo
	}
	fields["process_time"] = time.Since(startTime).Seconds()

	log.WithFields(fields).Infoln("Http access result")
}
