//go:build generate_mocks

// Package mock_cmd_agent contains mocks for interfaces in internal/cmd/agent.
package mock_cmd_agent

//go:generate mockgen.sh -destination "agent.go" -package "mock_cmd_agent" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/cmd/agent" "ConfigurationWatcher"
