package server

import (
	"log/slog"
	"net/http"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/gitlab"
	"google.golang.org/grpc"
)

type tunnelHandlerInterface interface {
	tunnel(w http.ResponseWriter, r *http.Request)
}

type tunnelHandler struct {
	log           *slog.Logger
	gitLabClient  gitlab.ClientInterface
	agentConnPool func(agentKey api.AgentKey) grpc.ClientConnInterface
}

func newTunnelHandler(log *slog.Logger, gitLabClient gitlab.ClientInterface, agentConnPool func(agentKey api.AgentKey) grpc.ClientConnInterface) *tunnelHandler {
	return &tunnelHandler{
		log:           log,
		gitLabClient:  gitLabClient,
		agentConnPool: agentConnPool,
	}
}

// tunnel handles all workspaces traffic and tunnels them into the appropriate agentw
func (h *tunnelHandler) tunnel(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("Hello from Workspaces Server"))
}
