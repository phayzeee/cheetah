package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

const testTimeout = 5 * time.Second

// waitFor returns the next value from ch, or fails the test after testTimeout.
func waitFor[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testTimeout):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

func TestRun(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	logs, stdout := io.Pipe()
	defer logs.Close()
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"-addr", "127.0.0.1:0"}, stdout) }()

	// The first log line holds the port the system picked.
	var started struct {
		Addr string `json:"addr"`
	}
	if err := json.NewDecoder(logs).Decode(&started); err != nil {
		t.Fatalf("read the first log line: %v", err)
	}
	go func() { _, _ = io.Copy(io.Discard, logs) }()

	client := &http.Client{Timeout: testTimeout}
	resp, err := client.Get("http://" + started.Addr + "/v1/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	cancel()
	if err := waitFor(t, done, "run to return"); err != nil {
		t.Errorf("run = %v, want nil", err)
	}
}

func TestShutdownWaitsForRequest(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()

	started := make(chan struct{})
	release := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- serve(ctx, ln, slow, slog.New(slog.DiscardHandler)) }()

	type result struct {
		status int
		err    error
	}
	got := make(chan result, 1)
	go func() {
		client := &http.Client{Timeout: 2 * testTimeout}
		resp, err := client.Get("http://" + addr)
		if err != nil {
			got <- result{err: err}
			return
		}
		resp.Body.Close()
		got <- result{status: resp.StatusCode}
	}()

	waitFor(t, started, "the request to start")
	cancel()

	// Shutdown has begun once new connections are refused.
	for deadline := time.Now().Add(testTimeout); ; time.Sleep(5 * time.Millisecond) {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			break
		}
		conn.Close()
		if time.Now().After(deadline) {
			t.Fatal("server still accepts connections after cancel")
		}
	}

	// The request is still running, so serve must not have returned.
	select {
	case err := <-served:
		t.Fatalf("serve returned before the request finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	if res := waitFor(t, got, "the response"); res.err != nil || res.status != http.StatusOK {
		t.Errorf("slow request: status = %d, err = %v, want 200", res.status, res.err)
	}
	if err := waitFor(t, served, "serve to return"); err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
}
