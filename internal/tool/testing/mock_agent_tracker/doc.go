//go:build generate_mocks

package mock_agent_tracker

//go:generate mockgen.sh -destination "tracker.go" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agent_tracker" "Tracker"
