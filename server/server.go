/*
Copyright © 2026 John, Sing Dao, Siu <john.sd.siu@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/J-Siu/go-helper-mini/ver"
	"github.com/J-Siu/go-my-mcp/conf"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type TypeServer struct {
	Server *mcp.Server
	Auth   TypeAuth
}

var requestSequence atomic.Uint64

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Flush() {
	w.statusRecorderWriteHeaderIfNeeded()
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *statusRecorder) statusRecorderWriteHeaderIfNeeded() {
	if w.status == 0 {
		w.status = http.StatusOK
	}
}

func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func requestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("req-%d", requestSequence.Add(1))
		}
		w.Header().Set("X-Request-ID", requestID)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(recorder, r)
		slog.Info("http request",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"remote", r.RemoteAddr,
			"elapsed_ms", time.Since(start).Milliseconds())
	})
}

func newHTTPHandler(mcpHandler http.Handler, auth TypeAuth) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", auth.Middleware(mcpHandler))
	mux.Handle("/mcp", auth.Middleware(mcpHandler))
	mux.HandleFunc("/mcp/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp/" {
			http.NotFound(w, r)
			return
		}
		normalized := r.Clone(r.Context())
		urlCopy := *r.URL
		urlCopy.Path = "/mcp"
		normalized.URL = &urlCopy
		auth.Middleware(mcpHandler).ServeHTTP(w, normalized)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	return requestLogging(mux)
}

// Run - register all tools in `tool.Tools` and start mcp server
func (t *TypeServer) Run() (err error) {
	prefix := "TypeServer.Run"

	t.Auth.Key = ConfServer.ApiKey
	t.Server = mcp.NewServer(&mcp.Implementation{
		Name:    conf.AppName,
		Version: ver.BuildVersion(),
	}, &mcp.ServerOptions{Logger: slog.Default()})

	// Register all tools into Server
	Tools.Register(t.Server)

	// MCP server using mcp go-sdk
	slog.Debug(prefix, "listen", ConfServer.ListenAddress, "auth", ConfServer.ApiKey != "")
	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return t.Server },
		nil,
	)
	httpHandler := newHTTPHandler(handler, t.Auth)

	httpServer := &http.Server{
		Addr:              ConfServer.ListenAddress,
		Handler:           httpHandler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case err = <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("%s: %w", prefix, err)
		}
		return nil
	case <-ctx.Done():
		slog.Info(prefix, "shutdown", "started")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err = httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("%s: graceful shutdown failed: %w", prefix, err)
		}
		if serveErr := <-errCh; serveErr != nil && serveErr != http.ErrServerClosed {
			return fmt.Errorf("%s: %w", prefix, serveErr)
		}
		slog.Info(prefix, "shutdown", "complete")
		return nil
	}
}

var Server TypeServer
