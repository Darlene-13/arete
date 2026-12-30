package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Observe(log *slog.Logger, onPanic gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				log.Error("panic", "route", c.FullPath(), "type", slog.AnyValue(p).Kind().String())
				if !c.Writer.Written() {
					onPanic(c)
				}
				c.Abort()
			}
			if route := c.FullPath(); route != "" && route != "/healthz" {
				log.Info("request", "method", c.Request.Method, "route", route, "status", c.Writer.Status(), "ms", time.Since(start).Milliseconds())
			}
		}()
		c.Next()
	}
}
