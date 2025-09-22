package mock_rpc

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_configuration/rpc"
	"google.golang.org/grpc"
)

// AgentConfiguration_GetConfigurationServer workaround for https://github.com/uber-go/mock/issues/197.
type AgentConfiguration_GetConfigurationServer interface {
	grpc.ServerStreamingServer[rpc.ConfigurationResponse]
}

// AgentConfiguration_GetConfigurationClient workaround for https://github.com/uber-go/mock/issues/197.
type AgentConfiguration_GetConfigurationClient interface {
	grpc.ServerStreamingClient[rpc.ConfigurationResponse]
}
