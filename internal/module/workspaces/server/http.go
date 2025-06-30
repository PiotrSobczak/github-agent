package server

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/httpz"
)

const (
	baseAPIPath               = "/-/api"
	oauthRedirectCallbackPath = baseAPIPath + "/oauth/redirect"
)

// middleware is func type that allows for chaining middleware
type middleware func(http.HandlerFunc) http.HandlerFunc

// compileMiddleware takes the base http.HandlerFunc h
// and wraps it around the given list of middleware m
// The middlewares run in the order given.
func compileMiddleware(h http.HandlerFunc, m []middleware) http.HandlerFunc {
	if len(m) == 0 {
		return h
	}

	wrapped := h

	// loop in reverse to preserve middleware order
	for i := len(m) - 1; i >= 0; i-- {
		wrapped = m[i](wrapped)
	}

	return wrapped
}

type httpServer struct {
	log         *slog.Logger
	authHandler *authHandler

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

	// TODO: Add host for the workspaces server's oauth callback endpoint
	//       https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent/-/issues/737
	// API traffic
	mux.Handle(oauthRedirectCallbackPath, compileMiddleware(s.authHandler.oauthRedirectCallback, []middleware{}))

	// Workspaces traffic
	workspacesMiddlewares := []middleware{
		s.authHandler.middleware,
	}
	mux.Handle("/", compileMiddleware(s.defaultHandler(), workspacesMiddlewares))

	return mux
}

func (s *httpServer) defaultHandler() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello from Workspaces Server"))
	}
}
