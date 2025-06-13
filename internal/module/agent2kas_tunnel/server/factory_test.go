package server

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modserver"
)

var (
	_ modserver.Factory = &Factory{}
)
