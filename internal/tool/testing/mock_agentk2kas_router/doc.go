package mock_agentk2kas_router

//go:generate mockgen.sh -destination "mock.go" -package "mock_agentk2kas_router" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agentk2kas_tunnel/router" "Handler,Tracker,Querier"
