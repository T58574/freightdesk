package middleware

import (
	"fmt"
	"net/http"
	"time"

	appLogger "doclogista/backend/internal/logger"

	"github.com/go-chi/chi/v5/middleware"
)

// HTTPStructuredLogger middleware для Chi, заменяющий дефолтный нечитаемый вывод на унифицированный формат
func HTTPStructuredLogger() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			reqID := middleware.GetReqID(r.Context())
			if reqID == "" {
				reqID = "-"
			}

			start := time.Now()
			next.ServeHTTP(ww, r)
			duration := time.Since(start)

			status := ww.Status()
			bytes := ww.BytesWritten()
			level := appLogger.LevelInfo

			if status >= 500 {
				level = appLogger.LevelError
			} else if status >= 400 {
				level = appLogger.LevelWarn
			}

			msg := fmt.Sprintf("[%s] %s %s -> %d in %v (%dB, ip: %s)",
				reqID, r.Method, r.URL.RequestURI(), status, duration, bytes, r.RemoteAddr)

			fields := map[string]interface{}{
				"request_id":   reqID,
				"method":       r.Method,
				"path":         r.URL.Path,
				"status":       status,
				"duration_ms":  float64(duration.Microseconds()) / 1000.0,
				"bytes":        bytes,
				"remote_addr":  r.RemoteAddr,
				"user_agent":   r.UserAgent(),
			}

			appLogger.LogWithFields(appLogger.SubsystemHTTP, level, msg, fields)
		})
	}
}
