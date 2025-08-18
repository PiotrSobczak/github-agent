//go:build generate_mocks

package mock_modshared

//go:generate mockgen.sh -destination "api.go" -package "mock_modshared" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared" "RPCAPI,API"
