package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/phayzeee/cheetah/internal/httpapi"
	"github.com/phayzeee/cheetah/internal/memstore"
)

func main() {

	err := run()

	if err != nil {
		log.Fatal(err)
	}
}

func run() error {

	addr := flag.String("addr", ":4000", "HTTP listen address")
	flag.Parse()

	// Wire the store into the HTTP layer.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := httpapi.NewHandler(memstore.New(), logger)

	// Configure HTTP server.
	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Listen for termination signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	// Start server in a separate goroutine.
	serverErrors := make(chan error, 1)

	go func() {

		log.Printf("Starting server on %s", *addr)

		serverErrors <- server.ListenAndServe()
	}()

	// Wait for server failure or shutdown signal.
	select {

	case err := <-serverErrors:

		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err

	case <-ctx.Done():

		log.Println("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		defer cancel()

		err := server.Shutdown(shutdownCtx)

		if err != nil {

			_ = server.Close()

			return fmt.Errorf(
				"graceful shutdown failed: %w",
				err,
			)
		}

		// Wait for ListenAndServe to return.
		err = <-serverErrors

		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		log.Println("Server stopped")

		return nil
	}
}
