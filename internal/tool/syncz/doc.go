//go:build generate_mocks

package syncz

//go:generate mockgen.sh -destination "mock1_for_test.go" -package "syncz" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/syncz" "Worker"
//go:generate mockgen.sh -source "worker_manager.go" -destination "mock2_for_test.go" -package "syncz"
