package api

import (
	"context"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/gitlab"
)

const (
	AgentInfoAPIPath = "/api/v4/internal/kubernetes/agent_info"
)

func GetAgentInfo(ctx context.Context, client gitlab.ClientInterface, agentTokenWithType api.AgentTokenWithType, opts ...gitlab.DoOption) (*api.AgentInfo, error) {
	response := &GetAgentInfoResponse{}
	err := client.Do(ctx,
		joinOpts(opts,
			gitlab.WithPath(AgentInfoAPIPath),
			gitlab.WithAgentToken(agentTokenWithType.Token),
			gitlab.WithJWT(true),
			gitlab.WithResponseHandler(gitlab.ProtoJSONResponseHandler(response)),
		)...,
	)
	if err != nil {
		return nil, err
	}
	return response.ToAPIAgentInfo(), nil
}
