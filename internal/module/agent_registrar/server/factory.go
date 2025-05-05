package server

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_registrar"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_registrar/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_tracker"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modserver"
	otelmetric "go.opentelemetry.io/otel/metric"
)

const (
	registerAgentEventName                              = "register_agent_at_kas"
	temporaryAgentsWithoutPodNameOrNamespaceCounterName = "temp_agents_wo_pod_name_or_namespace"
)

type Factory struct {
	AgentRegisterer agent_tracker.ExpiringRegisterer
}

func (f *Factory) New(config *modserver.Config) (modserver.Module, error) {
	agentsWoPodNameOrNamespaceCounter, err := config.Meter.Int64Counter(
		temporaryAgentsWithoutPodNameOrNamespaceCounterName,
		otelmetric.WithDescription("Number of agents that register without a pod name or namespace. This is a temporary metric to assess the impact of https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent/-/issues/660"),
	)

	if err != nil {
		return nil, err
	}
	rpc.RegisterAgentRegistrarServer(config.AgentServer, &server{
		agentRegisterer:                   f.AgentRegisterer,
		registerAgentEventTracker:         config.EventTracker.RegisterEvent(registerAgentEventName),
		agentsWoPodNameOrNamespaceCounter: agentsWoPodNameOrNamespaceCounter,
	})

	return nil, nil
}

func (f *Factory) Name() string {
	return agent_registrar.ModuleName
}
