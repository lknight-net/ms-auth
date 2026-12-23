package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type HTTPServer struct {
	server *http.Server
}

const (
	defaultReadTimeout  = 10 * time.Minute
	defaultWriteTimeout = 10 * time.Minute
	defaultIdleTimeout  = 30 * time.Second
)

func NewServer(port string, handler http.Handler) *HTTPServer {
	return &HTTPServer{
		server: &http.Server{
			Addr:         ":" + port,
			Handler:      handler,
			ReadTimeout:  defaultReadTimeout,
			WriteTimeout: defaultWriteTimeout,
			IdleTimeout:  defaultIdleTimeout,
		},
	}
}

func (h *HTTPServer) SetReadTimeout(timeout time.Duration) {
	h.server.ReadTimeout = timeout
}
func (h *HTTPServer) SetWriteTimeout(timeout time.Duration) {
	h.server.WriteTimeout = timeout
}
func (h *HTTPServer) SetIdleTimeout(timeout time.Duration) {
	h.server.IdleTimeout = timeout
}

func (h *HTTPServer) Run() error {
	if err := h.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}
func (h *HTTPServer) Shutdown(ctx context.Context) error {
	if err := h.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server.go, failed to shutdown server: %w", err)
	}
	return nil
}
