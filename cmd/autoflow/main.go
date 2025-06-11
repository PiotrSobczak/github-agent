package main

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/cmd/autoflow/autoflowapp"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/cmd"
)

func main() {
	cmd.Run(autoflowapp.NewCommand())
}
