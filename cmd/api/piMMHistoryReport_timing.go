package api

import (
	"fmt"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/internal/historytiming"
)

// Run before JWT verification. Keep the generic URL logger disabled.
func installHistoryTiming(router *gin.Engine) {
	if os.Getenv("TIS_MONTHLY_HISTORY_TIMING") != "1" {
		return
	}
	var sequence atomic.Uint64
	out := gin.DefaultWriter
	router.Use(func(c *gin.Context) {
		route := c.FullPath()
		if c.Request.Method != http.MethodGet || (route != monthlyHistoryPath && route != monthlyHistoryValuesPath) {
			return
		}
		id := sequence.Add(1)
		c.Header("X-History-Trace", fmt.Sprint(id))
		fmt.Fprintf(out, "history start trace=%d GET %s\n", id, route)
		ctx, t := historytiming.Start(c.Request.Context())
		c.Request = c.Request.WithContext(ctx)
		c.Next()
		status := c.Writer.Status()
		if ctx.Err() != nil && !c.Writer.Written() {
			status = 0
		}
		fmt.Fprintf(out, "history end trace=%d GET %s status=%d canceled=%t %s\n", id, route, status, ctx.Err() != nil, t)
	})
}

// Gin marshals JSON before calling Write. Preserve its encoder and write path.
type historyWriter struct {
	gin.ResponseWriter
	trace *historytiming.Trace
}

func (w historyWriter) Write(data []byte) (int, error) {
	w.trace.Mark("json")
	n, err := w.ResponseWriter.Write(data)
	w.trace.Mark("write")
	return n, err
}
