package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/phayzeee/cheetah/internal/account"
)

var (
	errMalformedBody    = errors.New("malformed request body")
	errRouteNotFound    = errors.New("no such route")
	errMethodNotAllowed = errors.New("method not allowed for this route")
)

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError is the only place where errors become HTTP statuses.
func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	var status int
	var code string
	message := err.Error()

	_, tooLarge := errors.AsType[*http.MaxBytesError](err)

	switch {
	case tooLarge:
		status, code = http.StatusRequestEntityTooLarge, "body_too_large"
		message = "request body must not exceed 1 MB"
	case errors.Is(err, errMalformedBody):
		status, code = http.StatusBadRequest, "malformed_body"
	case errors.Is(err, account.ErrInvalidOwner), errors.Is(err, account.ErrInvalidCurrency):
		status, code = http.StatusUnprocessableEntity, "validation_failed"
	case errors.Is(err, account.ErrNotFound):
		status, code = http.StatusNotFound, "account_not_found"
	case errors.Is(err, account.ErrAlreadyExists):
		status, code = http.StatusConflict, "account_exists"
	case errors.Is(err, errRouteNotFound):
		status, code = http.StatusNotFound, "route_not_found"
	case errors.Is(err, errMethodNotAllowed):
		status, code = http.StatusMethodNotAllowed, "method_not_allowed"
	default:
		// Unknown errors may hold internal details: log them, don't send them.
		logger.Error("internal error", "error", err, "request_id", requestIDFrom(r.Context()))
		status, code = http.StatusInternalServerError, "internal"
		message = "internal server error"
	}

	writeJSON(w, r, logger, status, errorResponse{Error: errorDetail{Code: code, Message: message}})
}

// jsonRouteErrors replaces the mux's plain-text 404 and 405 replies with the
// API's error format.
func jsonRouteErrors(logger *slog.Logger, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// No route matched: run the mux's own reply against a probe to see which it is.
		probe := &probeWriter{header: make(http.Header)}
		h.ServeHTTP(probe, r)

		switch probe.status {
		case http.StatusNotFound:
			writeError(w, r, logger, errRouteNotFound)
		case http.StatusMethodNotAllowed:
			w.Header().Set("Allow", probe.header.Get("Allow"))
			writeError(w, r, logger, errMethodNotAllowed)
		default:
			mux.ServeHTTP(w, r)
		}
	})
}

// probeWriter records the status and headers and drops the body.
type probeWriter struct {
	header http.Header
	status int
}

func (p *probeWriter) Header() http.Header         { return p.header }
func (p *probeWriter) WriteHeader(status int)      { p.status = status }
func (p *probeWriter) Write(b []byte) (int, error) { return len(b), nil }
