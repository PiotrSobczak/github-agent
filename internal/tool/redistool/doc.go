//go:build generate_mocks

package redistool

//go:generate mockgen.sh -self_package "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/redistool" -destination "mock_for_test.go" -package "redistool" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/redistool" "RPCAPI"
