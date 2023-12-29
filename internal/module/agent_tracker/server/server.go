package server

import (
	"context"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/module/agent_tracker"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/module/agent_tracker/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/module/modserver"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/module/modshared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	rpc.UnimplementedAgentTrackerServer
	agentQuerier agent_tracker.Querier
}

func (s *server) GetConnectedAgentsByProjectIDs(ctx context.Context, req *rpc.GetConnectedAgentsByProjectIDsRequest) (*rpc.GetConnectedAgentsByProjectIDsResponse, error) {
	rpcApi := modserver.RpcApiFromContext(ctx)
	log := rpcApi.Log()
	var infos agent_tracker.ConnectedAgentInfoCollector
	for _, projectID := range req.ProjectIds {
		err := s.agentQuerier.GetConnectionsByProjectID(ctx, projectID, infos.Collect)
		if err != nil {
			rpcApi.HandleProcessingError(log, modshared.NoAgentId, "GetConnectionsByProjectID() failed", err)
			return nil, status.Error(codes.Unavailable, "GetConnectionsByProjectID() failed")
		}
	}
	return &rpc.GetConnectedAgentsByProjectIDsResponse{
		Agents: infos,
	}, nil
}

// This method has been deprecated and will be removed in favour of GetConnectedAgentsByProjectIDs.
func (s *server) GetConnectedAgentsByProjectIds(ctx context.Context, req *rpc.GetConnectedAgentsByProjectIDsRequest) (*rpc.GetConnectedAgentsByProjectIDsResponse, error) {
	return s.GetConnectedAgentsByProjectIDs(ctx, req)
}

func (s *server) GetConnectedAgentsByAgentIDs(ctx context.Context, req *rpc.GetConnectedAgentsByAgentIDsRequest) (*rpc.GetConnectedAgentsByAgentIDsResponse, error) {
	rpcApi := modserver.RpcApiFromContext(ctx)
	log := rpcApi.Log()
	var infos agent_tracker.ConnectedAgentInfoCollector
	for _, agentId := range req.AgentIds {
		err := s.agentQuerier.GetConnectionsByAgentID(ctx, agentId, infos.Collect)
		if err != nil {
			rpcApi.HandleProcessingError(log, modshared.NoAgentId, "GetConnectionsByAgentID() failed", err)
			return nil, status.Error(codes.Unavailable, "GetConnectionsByAgentID() failed")
		}
	}
	return &rpc.GetConnectedAgentsByAgentIDsResponse{
		Agents: infos,
	}, nil
}

// This method has been deprecated and will be removed in favour of GetConnectedAgentsByAgentIDs.
func (s *server) GetConnectedAgentsByAgentIds(ctx context.Context, req *rpc.GetConnectedAgentsByAgentIDsRequest) (*rpc.GetConnectedAgentsByAgentIDsResponse, error) {
	return s.GetConnectedAgentsByAgentIDs(ctx, req)
}

func (s *server) GetConnectedAgents(ctx context.Context, req *rpc.GetConnectedAgentsRequest) (*rpc.GetConnectedAgentsResponse, error) {
	rpcApi := modserver.RpcApiFromContext(ctx)
	log := rpcApi.Log()

	switch v := req.Request.(type) {
	case *rpc.GetConnectedAgentsRequest_AgentId:
		var infos agent_tracker.ConnectedAgentInfoCollector
		err := s.agentQuerier.GetConnectionsByAgentID(ctx, v.AgentId, infos.Collect)
		if err != nil {
			rpcApi.HandleProcessingError(log, modshared.NoAgentId, "GetConnectionsByAgentID() failed", err)
			return nil, status.Error(codes.Unavailable, "GetConnectionsByAgentID() failed")
		}
		return &rpc.GetConnectedAgentsResponse{
			Agents: infos,
		}, nil
	case *rpc.GetConnectedAgentsRequest_ProjectId:
		var infos agent_tracker.ConnectedAgentInfoCollector
		err := s.agentQuerier.GetConnectionsByProjectID(ctx, v.ProjectId, infos.Collect)
		if err != nil {
			rpcApi.HandleProcessingError(log, modshared.NoAgentId, "GetConnectionsByProjectID() failed", err)
			return nil, status.Error(codes.Unavailable, "GetConnectionsByProjectID() failed")
		}
		return &rpc.GetConnectedAgentsResponse{
			Agents: infos,
		}, nil
	default:
		// Should never happen
		return nil, status.Errorf(codes.InvalidArgument, "Unexpected field type: %T", req.Request)
	}
}
