//go:build generate_mocks

// Mocks for Gitaly.
package mock_gitaly

//go:generate mockgen.sh -source "../../../gitaly/vendored/gitalypb/commit_grpc.pb.go" -destination "gitaly.go" -package "mock_gitaly"

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock.go" -package "mock_gitaly"
