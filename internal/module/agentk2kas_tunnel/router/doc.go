package router

//go:generate mockgen.sh -self_package "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agentk2kas_tunnel/router" -destination "mock_for_test.go" -package "router" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/agentk2kas_tunnel/router" "AgentFinder,TunnelFinder,Tracker,RegistrationBuilder,Querier"
