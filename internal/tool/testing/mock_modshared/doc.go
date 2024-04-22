package mock_modshared

//go:generate mockgen.sh -destination "api.go" -package "mock_modshared" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modshared" "RPCAPI,API"
