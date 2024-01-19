package mock_tunnel_kas

//go:generate mockgen.sh -destination "mock.go" -package "mock_tunnel_kas" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/tunnel/kas" "Handler,Tracker,Querier"
