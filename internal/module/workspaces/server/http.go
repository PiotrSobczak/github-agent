package server

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/httpz"
)

type httpServer struct {
	log *slog.Logger

	idleTimeout         time.Duration
	listenerGracePeriod time.Duration
	readHeaderTimeout   time.Duration
	shutdownTimeout     time.Duration
}

func (s *httpServer) Run(ctx context.Context, listener net.Listener) error {
	srv := &http.Server{
		Handler:           s.constructHandler(),
		ReadHeaderTimeout: s.readHeaderTimeout,
		IdleTimeout:       s.idleTimeout,
	}
	return httpz.RunServer(ctx, srv, listener, s.listenerGracePeriod, s.shutdownTimeout)
}

func (s *httpServer) constructHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(s.defaultHandler()))

	return mux
}

func (s *httpServer) defaultHandler() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello from Workspaces Server"))
	}
}
