package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"
)

type requestIDKey struct{}

// validRequestID limits the client IDs we accept, since they are echoed in the
// response and written to the logs.
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// statusWriter records the status that net/http sends. It is 0 until the
// response starts.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) started() bool { return w.status != 0 }

func (w *statusWriter) start(status int) {
	if !w.started() {
		w.status = status
	}
}

func (w *statusWriter) WriteHeader(status int) {
	// net/http panics on an invalid status, so record it only after the call.
	w.ResponseWriter.WriteHeader(status)

	// 1xx replies come before the real response, except 101, which is final.
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.start(status)
	}
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.start(http.StatusOK)
	return w.ResponseWriter.Write(b)
}

// FlushError is called by http.ResponseController. A flush also sends the
// headers, and without this method Unwrap would let it go unrecorded.
func (w *statusWriter) FlushError() error {
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if !errors.Is(err, http.ErrNotSupported) {
		w.start(http.StatusOK)
	}
	return err
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validRequestID.MatchString(id) {
			id = rand.Text()
		}
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestIDFrom(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		return ""
	}
	return id
}

func accessLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			// Deferred so that a request aborted by a panic is logged too.
			defer func() {
				logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", sw.status, "duration_ms", float64(time.Since(start).Microseconds())/1000, "request_id", requestIDFrom(r.Context()))
			}()

			next.ServeHTTP(sw, r)

			// net/http sends 200 when a handler returns without writing. After a
			// panic this is skipped: status 0 means nothing was sent.
			sw.start(http.StatusOK)
		})
	}
}

func recoverPanic(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sw := &statusWriter{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}

				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.Error("panic recovered", "panic", fmt.Sprint(v), "stack", string(debug.Stack()), "request_id", requestIDFrom(r.Context()))

				// Too late for an error reply: cut the connection so the client
				// can tell that the response is incomplete.
				if sw.started() {
					panic(http.ErrAbortHandler)
				}
				writeJSON(sw, r, logger, http.StatusInternalServerError, errorResponse{Error: errorDetail{Code: "internal", Message: "internal server error"}})
			}()
			next.ServeHTTP(sw, r)
		})
	}
}
