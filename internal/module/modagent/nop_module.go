package modagent

import (
	"context"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/pkg/agentcfg"
)

type NopModule struct {
	ModuleName string
}

func (m *NopModule) Run(ctx context.Context, cfg <-chan *agentcfg.AgentConfiguration) error {
	return nil
}

func (m *NopModule) DefaultAndValidateConfiguration(config *agentcfg.AgentConfiguration) error {
	return nil
}

func (m *NopModule) Name() string {
	return m.ModuleName
}
