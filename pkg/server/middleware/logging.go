package middleware

import (
	"log"
	"net/http"
	"time"
)

type wrappedWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *wrappedWriter) WriteHeader(statusCode int) {
	w.ResponseWriter.WriteHeader(statusCode)
	w.statusCode = statusCode
}

// Logging writes one log line per request using the default logger.
func Logging(next http.Handler) http.Handler {
	return LoggingWith(log.Default())(next)
}

// LoggingWith returns middleware that writes one log line per request to
// logger. A nil logger selects the default logger.
func LoggingWith(logger *log.Logger) Middleware {
	if logger == nil {
		logger = log.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			wrapped := &wrappedWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(wrapped, r)
			logger.Println(wrapped.statusCode, r.Method, r.URL.Path, time.Since(start))
		})
	}
}
