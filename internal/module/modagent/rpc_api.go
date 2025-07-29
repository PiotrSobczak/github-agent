package modagent

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
)

// RPCAPI defines the gRPC-specific API for agent modules to use.
type RPCAPI interface {
	modshared.RPCAPI
}
