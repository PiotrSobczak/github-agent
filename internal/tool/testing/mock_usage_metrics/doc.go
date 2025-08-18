//go:build generate_mocks

package mock_usage_metrics

//go:generate mockgen.sh -destination "api.go" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/usage_metrics" "UsageTrackerInterface,Counter,UniqueCounter"
