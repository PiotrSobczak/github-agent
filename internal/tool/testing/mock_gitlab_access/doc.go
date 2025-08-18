//go:build generate_mocks

// Mocks for GitLab access RPC.
package mock_gitlab_access

//go:generate mockgen.sh -source "../../../module/gitlab_access/rpc/rpc_grpc.pb.go" -destination "gitlab_access.go" -package "mock_gitlab_access"

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock.go" -package "mock_gitlab_access"
