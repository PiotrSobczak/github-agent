package mock_gitaly

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/gitaly/vendored/gitalypb"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agent_configuration"
	"go.uber.org/mock/gomock"
)

func LastCommitForPathRequestForAgentConfig(agentName string) gomock.Matcher {
	expectedPath := agent_configuration.FileForAgent(agentName)
	return gomock.Cond(func(r *gitalypb.LastCommitForPathRequest) bool {
		return string(r.Path) == expectedPath
	})
}

func TreeEntryRequestForAgentConfig(agentName string) gomock.Matcher {
	expectedPath := agent_configuration.FileForAgent(agentName)
	return gomock.Cond(func(r *gitalypb.TreeEntryRequest) bool {
		return string(r.Path) == expectedPath
	})
}
