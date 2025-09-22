package mock_kubernetes_api

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/grpctool"
	"google.golang.org/grpc"
)

// KubernetesApi_MakeRequestClient workaround for https://github.com/uber-go/mock/issues/197.
type KubernetesApi_MakeRequestClient interface {
	grpc.BidiStreamingClient[grpctool.HttpRequest, grpctool.HttpResponse]
}
