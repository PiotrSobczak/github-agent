//go:build generate_mocks

package mock_modagent

//go:generate mockgen.sh -destination "api.go" -package "mock_modagent" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modagent" "API,Factory,Module,RPCAPI"
