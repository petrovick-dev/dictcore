package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"time"

	pixlogger "github.com/petrovick-dev/pix-logger"
)

type Logger interface {
	Info(string, ...pixlogger.Fields) error
	Error(string, ...pixlogger.Fields) error
}

type contextKey struct{}

type noopLogger struct{}

func (noopLogger) Info(string, ...pixlogger.Fields) error  { return nil }
func (noopLogger) Error(string, ...pixlogger.Fields) error { return nil }

func LoggerFromContext(ctx context.Context) Logger {
	if logger, ok := ctx.Value(contextKey{}).(Logger); ok && logger != nil {
		return logger
	}
	return noopLogger{}
}

type scopedLogger struct {
	base   Logger
	fields pixlogger.Fields
}

func (l scopedLogger) Info(message string, fields ...pixlogger.Fields) error {
	return l.base.Info(message, mergeFields(l.fields, fields...))
}
func (l scopedLogger) Error(message string, fields ...pixlogger.Fields) error {
	return l.base.Error(message, mergeFields(l.fields, fields...))
}

func mergeFields(base pixlogger.Fields, values ...pixlogger.Fields) pixlogger.Fields {
	merged := make(pixlogger.Fields, len(base))
	for key, value := range base {
		merged[key] = value
	}
	for _, fields := range values {
		for key, value := range fields {
			merged[key] = value
		}
	}
	return merged
}

// RequestLogger adds a request-scoped logger and HTTP lifecycle events.
func RequestLogger(next http.Handler, base Logger) http.Handler {
	if base == nil {
		base = noopLogger{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &statusWriter{ResponseWriter: w}
		logger := scopedLogger{base: base, fields: requestFields(r)}
		ctx := context.WithValue(r.Context(), contextKey{}, logger)
		r = r.WithContext(ctx)
		_ = logger.Info("HTTP request started")
		defer func() {
			_ = logger.Info("HTTP request finished", pixlogger.Fields{
				"resp":         pixlogger.Fields{"status": response.Status(), "time": time.Since(started).Milliseconds()},
				"milliseconds": time.Since(started).Milliseconds(),
			})
		}()
		next.ServeHTTP(response, r)
	})
}

func requestFields(r *http.Request) pixlogger.Fields {
	requestID := r.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = newRequestID()
	}
	request := pixlogger.Fields{"method": r.Method, "path": r.URL.Path, "ip": r.RemoteAddr}
	if agent := r.UserAgent(); agent != "" {
		request["agent"] = agent
	}
	return pixlogger.Fields{"req": request, "requestId": requestID}
}

func newRequestID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return fmt.Sprintf("request-%d", time.Now().UnixNano())
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
func (w *statusWriter) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}
