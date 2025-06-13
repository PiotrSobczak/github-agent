package agent

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modagentk"
)

var (
	_ modagentk.Module  = (*module)(nil)
	_ modagentk.Factory = (*Factory)(nil)
)
