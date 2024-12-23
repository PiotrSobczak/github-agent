package server

import (
	"context"
	_ "embed"
	"net/http"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/api"
	kubernetes_api_rpc "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/managed_resources"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/managed_resources/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modserver"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modshared"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/fieldz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/logz"
	"google.golang.org/grpc"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

//go:embed default_template.yaml
var defaultTemplate []byte

type Factory struct {
}

func (f *Factory) New(config *modserver.Config) (modserver.Module, error) {
	restCfg := &rest.Config{
		//Host:                "",
		//APIPath: "",
		//ContentConfig:       rest.ContentConfig{},
		//Username:            "",
		//Password:            "",
		//BearerToken:         "",
		//BearerTokenFile:     "",
		//Impersonate:         rest.ImpersonationConfig{},
		//AuthProvider:        nil,
		//AuthConfigPersister: nil,
		//ExecProvider:        nil,
		//TLSClientConfig:     rest.TLSClientConfig{},
		UserAgent: config.KASNameVersion,
		//DisableCompression: true,
		//Transport:           nil,
		//WrapTransport:       nil,
		QPS: -1,
		//Burst:               0,
		//RateLimiter:         nil,
		//WarningHandler:      nil,
		//Timeout:             0,
		//Dial:                nil,
		//Proxy:               nil,
	}
	mapper := newMapper()
	srv := &server{
		agentClient: func(agentID int64, rpcAPI modshared.RPCAPI) (dynamic.Interface, error) {
			log := rpcAPI.Log().With(logz.AgentID(agentID))
			httpClient := &http.Client{
				Transport: &grpctool.HTTPRoundTripperToOutboundGRPC{
					HTTP2GRPC: grpctool.HTTPToOutboundGRPC{
						Log: log,
						HandleProcessingErrorFunc: func(msg string, err error) {
							rpcAPI.HandleProcessingError(log, msg, err, fieldz.AgentID(agentID))
						},
						CheckHeader: func(statusCode int32, header http.Header) error {
							return nil
						},
					},
					NewClient: func(ctx context.Context) (grpctool.HTTPRequestClient, error) {
						return kubernetes_api_rpc.NewKubernetesApiClient(config.AgentConnPool(agentID)).
							MakeRequest(ctx, grpc.WaitForReady(true))
					},
				},
				CheckRedirect: func(req *http.Request, via []*http.Request) error {
					return http.ErrUseLastResponse
				},
			}
			return dynamic.NewForConfigAndClient(restCfg, httpClient)
		},
		defaultTemplate: &managed_resources.EnvironmentTemplate{
			Name: managed_resources.DefaultTemplateName,
			Data: defaultTemplate,
		},
		mapper: mapper,
		renderer: &managed_resources.Renderer{
			Mapper: mapper,
		},
		fieldManager: api.FieldManager,
	}
	rpc.RegisterProvisionerServer(config.APIServer, srv)
	return nil, nil
}

// newMapper returns a fixed REST mapper for the supported resources.
// This code intentionally supports only a limited set of resources.
// GitLab Managed Resources is not GitOps.
// Use Flux if these objects are not enough to bootstrap your environment.
func newMapper() meta.RESTMapper {
	dm := meta.NewDefaultRESTMapper(nil)
	dm.AddSpecific(
		schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Namespace"},
		schema.GroupVersionResource{Group: "", Version: "v1", Resource: "namespaces"},
		schema.GroupVersionResource{Group: "", Version: "v1", Resource: "namespace"},
		meta.RESTScopeRoot,
	)
	dm.AddSpecific(
		schema.GroupVersionKind{Group: "", Version: "v1", Kind: "ServiceAccount"},
		schema.GroupVersionResource{Group: "", Version: "v1", Resource: "serviceaccounts"},
		schema.GroupVersionResource{Group: "", Version: "v1", Resource: "serviceaccount"},
		meta.RESTScopeNamespace,
	)
	dm.AddSpecific(
		schema.GroupVersionKind{Group: "rbac.authorization.k8s.io", Version: "v1", Kind: "RoleBinding"},
		schema.GroupVersionResource{Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "rolebindings"},
		schema.GroupVersionResource{Group: "rbac.authorization.k8s.io", Version: "v1", Resource: "rolebinding"},
		meta.RESTScopeNamespace,
	)
	return dm
}

func (f *Factory) Name() string {
	return managed_resources.ModuleName
}
