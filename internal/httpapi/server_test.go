package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/phayzeee/cheetah/internal/account"
	"github.com/phayzeee/cheetah/internal/httpapi"
	"github.com/phayzeee/cheetah/internal/memstore"
)

var discard = slog.New(slog.DiscardHandler)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func checkError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q is not JSON: %v", rec.Body, err)
	}
	if got.Error.Code != code || got.Error.Message == "" {
		t.Errorf("error = %+v, want code %q and a message", got.Error, code)
	}
}

func TestHealthz(t *testing.T) {
	rec := do(httpapi.NewHandler(memstore.New(), discard), "GET", "/v1/healthz", "")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
}

func TestCreateThenGetAccount(t *testing.T) {
	h := httpapi.NewHandler(memstore.New(), discard)

	created := do(h, "POST", "/v1/accounts", `{"owner":"Ali","currency":"PKR"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201; body %s", created.Code, created.Body)
	}
	location := created.Header().Get("Location")
	if !strings.HasPrefix(location, "/v1/accounts/") {
		t.Fatalf("Location = %q", location)
	}

	got := do(h, "GET", location, "")
	if got.Code != http.StatusOK {
		t.Errorf("GET status = %d, want 200", got.Code)
	}
	if got.Body.String() != created.Body.String() {
		t.Errorf("GET body = %s, want %s", got.Body, created.Body)
	}
}

func TestErrors(t *testing.T) {
	const valid = `{"owner":"Ali","currency":"PKR"}`
	big := strings.Repeat("a", 1<<20)

	tests := []struct {
		name               string
		method, path, body string
		status             int
		code               string
	}{
		{"empty body", "POST", "/v1/accounts", "", 400, "malformed_body"},
		{"bad syntax", "POST", "/v1/accounts", `{"owner":`, 400, "malformed_body"},
		{"wrong type", "POST", "/v1/accounts", `{"owner":5}`, 400, "malformed_body"},
		{"unknown field", "POST", "/v1/accounts", `{"owner":"Ali","currency":"PKR","x":1}`, 400, "malformed_body"},
		{"two values", "POST", "/v1/accounts", valid + valid, 400, "malformed_body"},
		{"trailing garbage", "POST", "/v1/accounts", valid + "x", 400, "malformed_body"},
		{"too large", "POST", "/v1/accounts", `{"owner":"` + big + `"}`, 413, "body_too_large"},
		{"too large after value", "POST", "/v1/accounts", valid + strings.Repeat(" ", 1<<20), 413, "body_too_large"},
		{"blank owner", "POST", "/v1/accounts", `{"owner":" ","currency":"PKR"}`, 422, "validation_failed"},
		{"bad currency", "POST", "/v1/accounts", `{"owner":"Ali","currency":"rupees"}`, 422, "validation_failed"},
		{"missing account", "GET", "/v1/accounts/nope", "", 404, "account_not_found"},
		{"unknown route", "GET", "/nope", "", 404, "route_not_found"},
		{"wrong method", "DELETE", "/v1/accounts", "", 405, "method_not_allowed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(httpapi.NewHandler(memstore.New(), discard), tc.method, tc.path, tc.body)
			checkError(t, rec, tc.status, tc.code)
			if tc.status == 405 && rec.Header().Get("Allow") == "" {
				t.Error("405 without an Allow header")
			}
		})
	}
}

type brokenStore struct{}

func (brokenStore) Create(context.Context, account.Account) error {
	return errors.New("secret db details")
}

func (brokenStore) Get(context.Context, string) (account.Account, error) {
	return account.Account{}, errors.New("secret db details")
}

func TestInternalErrorIsNotLeaked(t *testing.T) {
	rec := do(httpapi.NewHandler(brokenStore{}, discard), "GET", "/v1/accounts/1", "")
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("body leaks the internal error: %s", rec.Body)
	}
	checkError(t, rec, 500, "internal")
}

func TestInternalErrorIsLogged(t *testing.T) {
	var buf bytes.Buffer
	h := httpapi.NewHandler(brokenStore{}, slog.New(slog.NewJSONHandler(&buf, nil)))

	req := httptest.NewRequest("GET", "/v1/accounts/1", nil)
	req.Header.Set("X-Request-ID", "abc-123")
	h.ServeHTTP(httptest.NewRecorder(), req)

	// The first line is the internal error, the second is the access log.
	var got struct {
		Level     string `json:"level"`
		Error     string `json:"error"`
		RequestID string `json:"request_id"`
	}
	if err := json.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatalf("log is not JSON: %v", err)
	}
	if got.Level != "ERROR" || got.Error != "secret db details" {
		t.Errorf("logged %s %q, want ERROR \"secret db details\"", got.Level, got.Error)
	}
	if got.RequestID != "abc-123" {
		t.Errorf("request_id = %q, want %q", got.RequestID, "abc-123")
	}
}

func TestRequestID(t *testing.T) {
	h := httpapi.NewHandler(memstore.New(), discard)

	t.Run("generate when missing", func(t *testing.T) {
		rec := do(h, "GET", "/v1/healthz", "")

		if got := rec.Header().Get("X-Request-ID"); got == "" {
			t.Error("X-Request-ID is empty, want a generated ID")
		}
	})

	t.Run("kept when sent", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/v1/healthz", nil)
		req.Header.Set("X-Request-ID", "abc-123")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get("X-Request-ID"); got != "abc-123" {
			t.Errorf("X-Request-ID = %q, want %q", got, "abc-123")
		}
	})

	longest := strings.Repeat("a", 64)
	tests := []struct {
		name, id string
		keep     bool
	}{
		{"all allowed characters", "azAZ09_-", true},
		{"one character", "a", true},
		{"longest", longest, true},
		{"one too long", longest + "a", false},
		{"huge", strings.Repeat("a", 500_000), false},
		{"space", "abc 123", false},
		{"newline", "abc\n", false},
		{"quote", `abc"123`, false},
		{"not ASCII", "abcé", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := httpapi.NewHandler(memstore.New(), slog.New(slog.NewJSONHandler(&buf, nil)))
			req := httptest.NewRequest("GET", "/v1/healthz", nil)
			req.Header.Set("X-Request-ID", tc.id)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			got := rec.Header().Get("X-Request-ID")
			if kept := got == tc.id; kept != tc.keep {
				t.Errorf("ID kept = %t, want %t", kept, tc.keep)
			}
			if got == "" || len(got) > 64 {
				t.Errorf("X-Request-ID has length %d, want 1 to 64", len(got))
			}

			var access struct {
				RequestID string `json:"request_id"`
			}
			if err := json.Unmarshal(buf.Bytes(), &access); err != nil {
				t.Fatalf("access log is not one JSON line: %v", err)
			}
			if access.RequestID != got {
				t.Error("access log and response header have different IDs")
			}
		})
	}
}

func TestAccessLog(t *testing.T) {
	var buf bytes.Buffer
	h := httpapi.NewHandler(memstore.New(), slog.New(slog.NewJSONHandler(&buf, nil)))

	req := httptest.NewRequest("GET", "/v1/accounts/nope", nil)
	req.Header.Set("X-Request-ID", "abc-123")
	h.ServeHTTP(httptest.NewRecorder(), req)

	// Unmarshal also fails if there is more than one log line.
	var got struct {
		Method    string   `json:"method"`
		Path      string   `json:"path"`
		Status    int      `json:"status"`
		Duration  *float64 `json:"duration_ms"`
		RequestID string   `json:"request_id"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("log %q is not one JSON line: %v", buf.String(), err)
	}
	if got.Method != "GET" || got.Path != "/v1/accounts/nope" {
		t.Errorf("logged %s %s, want GET /v1/accounts/nope", got.Method, got.Path)
	}
	if got.Status != http.StatusNotFound {
		t.Errorf("status = %d, want 404", got.Status)
	}
	if got.RequestID != "abc-123" {
		t.Errorf("request_id = %q, want %q", got.RequestID, "abc-123")
	}
	if got.Duration == nil {
		t.Error("duration_ms is missing")
	}
}

type panicStore struct{}

func (panicStore) Create(context.Context, account.Account) error { panic("boom") }
func (panicStore) Get(context.Context, string) (account.Account, error) {
	panic("boom")
}

func TestPanic(t *testing.T) {
	var buf bytes.Buffer
	h := httpapi.NewHandler(panicStore{}, slog.New(slog.NewJSONHandler(&buf, nil)))

	req := httptest.NewRequest("GET", "/v1/accounts/1", nil)
	req.Header.Set("X-Request-ID", "abc-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	checkError(t, rec, 500, "internal")

	// The panic is logged first, then the access log line. Nothing else.
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d log lines, want 2:\n%s", len(lines), buf.String())
	}

	var panicLog struct {
		Level     string `json:"level"`
		Panic     string `json:"panic"`
		Stack     string `json:"stack"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &panicLog); err != nil {
		t.Fatalf("panic log is not JSON: %v", err)
	}
	if panicLog.Level != "ERROR" || panicLog.Panic != "boom" {
		t.Errorf("logged %s %q, want ERROR \"boom\"", panicLog.Level, panicLog.Panic)
	}
	if !strings.Contains(panicLog.Stack, "panicStore") {
		t.Errorf("stack does not show where the panic happened: %s", panicLog.Stack)
	}
	if panicLog.RequestID != "abc-123" {
		t.Errorf("panic log request_id = %q, want %q", panicLog.RequestID, "abc-123")
	}

	var access struct {
		Status    int    `json:"status"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &access); err != nil {
		t.Fatalf("access log is not JSON: %v", err)
	}
	if access.Status != 500 || access.RequestID != "abc-123" {
		t.Errorf("access log = %+v, want status 500 and request_id abc-123", access)
	}

	// The same handler still serves the next request.
	if rec := do(h, "GET", "/v1/healthz", ""); rec.Code != http.StatusOK {
		t.Errorf("request after the panic: status = %d, want 200", rec.Code)
	}
}
