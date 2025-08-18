package mock_gitaly

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/gitaly/vendored/gitalypb"
	"google.golang.org/grpc"
)

// Workaround for https://github.com/uber-go/mock/issues/197.
type CommitService_GetTreeEntriesClient interface {
	grpc.ServerStreamingClient[gitalypb.GetTreeEntriesResponse]
}

// Workaround for https://github.com/uber-go/mock/issues/197.
type CommitService_TreeEntryClient interface {
	grpc.ServerStreamingClient[gitalypb.TreeEntryResponse]
}
