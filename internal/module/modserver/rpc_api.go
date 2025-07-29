package modserver

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
)

// RPCAPI defines the gRPC-specific API for server modules to use.
type RPCAPI interface {
	modshared.RPCAPI
}
