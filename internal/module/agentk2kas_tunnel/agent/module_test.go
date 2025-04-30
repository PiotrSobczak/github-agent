package agent

import "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modagent"

var (
	_ modagent.Module  = (*module)(nil)
	_ modagent.Factory = (*Factory)(nil)
)
