package agentw

import (
	"context"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/agentwcfg"
)

type configurationWatcher struct{}

func (w *configurationWatcher) Watch(ctx context.Context, _ func(context.Context, *agentwcfg.AgentConfiguration)) {
	<-ctx.Done()
}
