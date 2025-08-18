//go:build generate_mocks

package agent

//go:generate mockgen.sh  -destination "mock_for_test.go" -package "agent" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/cmd/agent" "Runner,LeaderElector"
