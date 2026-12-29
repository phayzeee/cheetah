package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type logLine struct {
	Level  string `json:"level"`
	Msg    string `json:"msg"`
	Panic  string `json:"panic"`
	Status int    `json:"status"`
}

// serveOnce sends one request to handler, behind the middleware, on a real
// server. It returns the status the client got, or 0 if there was no response,
// the log lines, and the error from reading the response.
func serveOnce(t *testing.T, handler http.HandlerFunc) (int, []logLine, error) {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	srv := httptest.NewUnstartedServer(requestID(accessLog(logger)(recoverPanic(logger)(handler))))
	// net/http reports superfluous WriteHeader calls here.
	srv.Config.ErrorLog = slog.NewLogLogger(slog.DiscardHandler, slog.LevelError)
	srv.Start()
	defer srv.Close()

	status := 0
	resp, err := srv.Client().Get(srv.URL)
	if err == nil {
		status = resp.StatusCode
		_, err = io.ReadAll(resp.Body)
		resp.Body.Close()
	}
	srv.Close() // waits for the handler, so the log is complete

	var lines []logLine
	for dec := json.NewDecoder(&buf); dec.More(); {
		var l logLine
		if err := dec.Decode(&l); err != nil {
			t.Fatalf("log is not JSON: %v", err)
		}
		lines = append(lines, l)
	}
	return status, lines, err
}

func TestPanicAfterResponseStarted(t *testing.T) {
	tests := []struct {
		name         string
		handler      http.HandlerFunc
		clientStatus int // 0: the connection closed before anything was sent
		logStatus    int
	}{
		{"after WriteHeader", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			panic("boom")
		}, 0, 201},
		{"after Write", func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"partial":`)
			panic("boom")
		}, 0, 200},
		{"after Flush", func(w http.ResponseWriter, r *http.Request) {
			http.NewResponseController(w).Flush()
			panic("boom")
		}, 200, 200},
		{"after Write and Flush", func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, `{"partial":`)
			http.NewResponseController(w).Flush()
			panic("boom")
		}, 200, 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, lines, err := serveOnce(t, tc.handler)
			if err == nil {
				t.Error("client read a complete response, want an error")
			}
			if status != tc.clientStatus {
				t.Errorf("client status = %d, want %d", status, tc.clientStatus)
			}
			if len(lines) != 2 {
				t.Fatalf("got %d log lines, want the panic and the access log: %+v", len(lines), lines)
			}
			if lines[0].Level != "ERROR" || lines[0].Panic != "boom" {
				t.Errorf("first line = %+v, want the panic", lines[0])
			}
			if lines[1].Msg != "request" || lines[1].Status != tc.logStatus {
				t.Errorf("second line = %+v, want the access log with status %d", lines[1], tc.logStatus)
			}
		})
	}
}

func TestAbortBeforeResponseIsLogged(t *testing.T) {
	_, lines, err := serveOnce(t, func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	})
	if err == nil {
		t.Error("client got a response, want an error")
	}
	if len(lines) != 1 || lines[0].Msg != "request" || lines[0].Status != 0 {
		t.Errorf("log = %+v, want one access log line with status 0", lines)
	}
}

func TestLoggedStatusMatchesSentStatus(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    int
	}{
		{"WriteHeader twice", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			w.WriteHeader(http.StatusInternalServerError)
		}, 201},
		{"Write then WriteHeader", func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "ok")
			w.WriteHeader(http.StatusInternalServerError)
		}, 200},
		{"nothing written", func(http.ResponseWriter, *http.Request) {}, 200},
		{"early hints first", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusEarlyHints)
			w.WriteHeader(http.StatusNotFound)
		}, 404},
		{"invalid status", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(0) // net/http panics, and nothing has been sent yet
		}, 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, lines, err := serveOnce(t, tc.handler)
			if err != nil {
				t.Fatal(err)
			}
			if status != tc.want {
				t.Errorf("client status = %d, want %d", status, tc.want)
			}
			if len(lines) == 0 || lines[len(lines)-1].Status != tc.want {
				t.Errorf("log = %+v, want the last line to have status %d", lines, tc.want)
			}
		})
	}
}
