package main

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/cmd"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/cmd/autoflow/autoflowapp"
)

func main() {
	cmd.Run(autoflowapp.NewCommand())
}
