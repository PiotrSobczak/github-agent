package server

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_registrar/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_tracker"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/event_tracker"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modserver"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/fieldz"
	otelmetric "go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RegisterAgentEvent struct {
	ProjectID          int64             `json:"project_id"`
	AgentVersion       string            `json:"agent_version"`
	Architecture       string            `json:"architecture"`
	ConnectionID       int64             `json:"-"`
	AgentID            int64             `json:"agent_id"`
	KubernetesVersion  string            `json:"kubernetes_version"`
	ExtraTelemetryData map[string]string `json:"extra_telemetry_data"`
}

func (e RegisterAgentEvent) DeduplicateKey() string {
	return strconv.FormatInt(e.ConnectionID, 10)
}

type server struct {
	rpc.UnsafeAgentRegistrarServer
	agentRegisterer           agent_tracker.ExpiringRegisterer
	registerAgentEventTracker event_tracker.EventsInterface

	// NOTE: this is a temporary metric to assess the impact of
	// https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent/-/issues/660
	// We expect it to remove it again before 18.0.
	agentsWoPodNameOrNamespaceCounter otelmetric.Int64Counter
}

func (s *server) Register(ctx context.Context, req *rpc.RegisterRequest) (*rpc.RegisterResponse, error) {
	rpcAPI := modserver.AgentRPCAPIFromContext(ctx)
	log := rpcAPI.Log()

	// Get agent info
	agentInfo, err := rpcAPI.AgentInfo(ctx, log)
	if err != nil {
		return nil, err
	}

	// If GitRef is not set, use CommitId for backward compatibility
	if req.AgentMeta.CommitId != "" && req.AgentMeta.GitRef == "" { //nolint:staticcheck,nolintlint
		req.AgentMeta.GitRef = req.AgentMeta.CommitId //nolint:staticcheck,nolintlint
	}

	// NOTE: temporary count, see description of agentsWoPodNameOrNamespaceCounter field.
	if req.AgentMeta.PodName == "" || req.AgentMeta.PodNamespace == "" {
		s.agentsWoPodNameOrNamespaceCounter.Add(ctx, 1)
	}

	connectedAgentInfo := &agent_tracker.ConnectedAgentInfo{
		AgentMeta:    req.AgentMeta,
		ConnectedAt:  timestamppb.Now(),
		ConnectionId: req.InstanceId,
		AgentId:      agentInfo.ID,
		ProjectId:    agentInfo.ProjectID,
	}

	// Register agent
	err = s.agentRegisterer.RegisterExpiring(ctx, connectedAgentInfo)
	if err != nil {
		rpcAPI.HandleProcessingError(log, "Failed to register agent", err, fieldz.AgentID(agentInfo.ID))
		return nil, status.Error(codes.Unavailable, "failed to register agent")
	}

	event := RegisterAgentEvent{
		ProjectID:          agentInfo.ProjectID,
		AgentVersion:       req.AgentMeta.Version,
		Architecture:       extractArch(req.AgentMeta.KubernetesVersion.Platform),
		ConnectionID:       req.InstanceId,
		AgentID:            agentInfo.ID,
		KubernetesVersion:  fmt.Sprintf("%s.%s", req.AgentMeta.KubernetesVersion.Major, req.AgentMeta.KubernetesVersion.Minor),
		ExtraTelemetryData: req.AgentMeta.ExtraTelemetryData,
	}
	s.registerAgentEventTracker.EmitEvent(event)
	return &rpc.RegisterResponse{}, nil
}

func (s *server) Unregister(ctx context.Context, req *rpc.UnregisterRequest) (*rpc.UnregisterResponse, error) {
	rpcAPI := modserver.AgentRPCAPIFromContext(ctx)
	log := rpcAPI.Log()

	// Get agent info
	agentInfo, err := rpcAPI.AgentInfo(ctx, log)
	if err != nil {
		return nil, err
	}

	disconnectAgentInfo := &agent_tracker.DisconnectAgentInfo{
		AgentMeta:    req.AgentMeta,
		ConnectionId: req.InstanceId,
		AgentId:      agentInfo.ID,
		ProjectId:    agentInfo.ProjectID,
	}

	// Register agent
	err = s.agentRegisterer.Unregister(ctx, disconnectAgentInfo)
	if err != nil {
		rpcAPI.HandleProcessingError(log, "Failed to unregister agent", err, fieldz.AgentID(agentInfo.ID))
		return nil, status.Error(codes.Unavailable, "failed to unregister agent")
	}

	return &rpc.UnregisterResponse{}, nil
}

func extractArch(platform string) string {
	_, arch, found := strings.Cut(platform, "/")
	if !found {
		return ""
	}
	return arch
}
