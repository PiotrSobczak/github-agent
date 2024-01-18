package tunserver

//go:generate mockgen.sh -self_package "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/tunnel/server" -destination "mock_for_test.go" -package "server" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/tunnel/tunserver" "DataCallback,Querier,Tracker,Tunnel,Finder,FindHandle,PollingQuerier"
