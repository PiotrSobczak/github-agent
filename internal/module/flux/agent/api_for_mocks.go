package agent

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/flux/rpc"
	"google.golang.org/grpc"
)

type GitLabFlux_ReconcileProjectsClient interface { //nolint:staticcheck
	// Workaround for https://github.com/uber-go/mock/issues/197.
	grpc.ServerStreamingClient[rpc.ReconcileProjectsResponse]
}
