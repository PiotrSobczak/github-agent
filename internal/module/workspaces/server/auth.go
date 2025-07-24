package server

import (
	"log/slog"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/gitlab"
	"golang.org/x/oauth2"
)

type authHandlerInterface interface {
	middleware(next http.HandlerFunc) http.HandlerFunc
	oauthRedirectCallback(w http.ResponseWriter, r *http.Request)
}

type authHandler struct {
	log          *slog.Logger
	gitLabClient gitlab.ClientInterface
	oidcProvider *oidc.Provider
	oauthConfig  *oauth2.Config
}

func newAuthHandler(log *slog.Logger, gitLabClient gitlab.ClientInterface, oidcProvider *oidc.Provider, oauthConfig *oauth2.Config) *authHandler {
	return &authHandler{
		log:          log,
		gitLabClient: gitLabClient,
		oidcProvider: oidcProvider,
		oauthConfig:  oauthConfig,
	}
}

// middleware handles OAuth authentication
func (h *authHandler) middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: add oauth middleware logic
		next.ServeHTTP(w, r)
	}
}

// oauthRedirectCallback handles OAuth callback after authentication
func (h *authHandler) oauthRedirectCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	// TODO: add oauth redirect callback logic
	_, _ = w.Write([]byte("Hello from Workspaces Server's OAuth Redirect Callback"))
}
