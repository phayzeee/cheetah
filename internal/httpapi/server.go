// Package httpapi exposes the application over HTTP.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/phayzeee/cheetah/internal/account"
)

// AccountStore is the storage this package needs.
type AccountStore interface {
	Create(ctx context.Context, a account.Account) error
	Get(ctx context.Context, id string) (account.Account, error)
}

type api struct {
	accounts AccountStore
	logger   *slog.Logger
}

// NewHandler returns the handler for the whole API.
func NewHandler(accounts AccountStore, logger *slog.Logger) http.Handler {
	a := &api{accounts: accounts, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthz", a.getHealth)
	mux.HandleFunc("POST /v1/accounts", a.createAccount)
	mux.HandleFunc("GET /v1/accounts/{id}", a.getAccount)

	// requestID is outermost so every log line has the ID. recoverPanic is inside
	// accessLog so the access log records the 500 from a panic.
	return requestID(accessLog(logger)(recoverPanic(logger)(jsonRouteErrors(logger, mux))))
}

func (a *api) getHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, a.logger, http.StatusOK, map[string]string{"status": "ok"})
}
