package mock_gitlab_access

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/grpctool"
	"google.golang.org/grpc"
)

// GitlabAccess_MakeRequestClient workaround for https://github.com/uber-go/mock/issues/197.
type GitlabAccess_MakeRequestClient interface {
	grpc.BidiStreamingClient[grpctool.HttpRequest, grpctool.HttpResponse]
}
