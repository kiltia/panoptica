package interceptors

// import (
// 	"github.com/gin-gonic/gin"
// 	"github.com/google/uuid"
// )

// func TraceIDMiddleware(traceIDHeaders []string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		traceID := ""
// 		for _, header := range traceIDHeaders {
// 			traceID = c.Request.Header.Get(header)
// 			if traceID != "" {
// 				break
// 			}
// 		}
// 		if traceID == "" {
// 			newTraceID, _ := uuid.NewRandom()
// 			traceID = newTraceID.String()
// 		}
// 		c.Set("trace_id", traceID)
// 		c.Next()
// 	}
// }
