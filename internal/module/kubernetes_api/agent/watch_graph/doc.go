//go:build generate_mocks

package watch_graph //nolint:staticcheck

//go:generate mockgen.sh  -destination "mock_for_test.go" -package "watch_graph" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph" "ObjectGraphObserver"
