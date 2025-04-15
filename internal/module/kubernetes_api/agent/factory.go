package agent

import (
	"os"
	"slices"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/modagent"
	"google.golang.org/grpc"
	"k8s.io/client-go/rest"
)

type Factory struct {
}

func (f *Factory) IsProducingLeaderModules() bool {
	return false
}

func (f *Factory) New(config *modagent.Config) (modagent.Module, error) {
	restConfig, err := config.K8sUtilFactory.ToRESTConfig()
	if err != nil {
		return nil, err
	}

	restConfig = rest.CopyConfig(restConfig)
	// Clients and the server already do rate limiting. agentk doesn't need to add an extra layer.
	// See https://kubernetes.io/docs/concepts/cluster-administration/flow-control/
	restConfig.QPS = -1
	restConfig.UserAgent = config.AgentNameVersion
	baseURL, _, err := rest.DefaultServerUrlFor(restConfig)
	if err != nil {
		return nil, err
	}

	s, err := newServer(config.Validator, restConfig, baseURL, config.AgentNameVersion, config.AgentMeta.Version)
	if err != nil {
		return nil, err
	}
	if isFeatureFlagEnabled(kubernetes_api.GraphAPIFeatureFlagEnvVarName) {
		rpc.RegisterKubernetesApiServer(config.APIServer, s)
	} else {
		// Filter out the RPC from descriptor
		sd := rpc.KubernetesApi_ServiceDesc
		sd.Streams = slices.DeleteFunc(slices.Clone(sd.Streams), func(streamDesc grpc.StreamDesc) bool {
			return streamDesc.StreamName == "WatchGraph"
		})
		config.APIServer.RegisterService(&sd, s)
	}
	return nil, nil
}

func (f *Factory) Name() string {
	return kubernetes_api.ModuleName
}

func isFeatureFlagEnabled(ffName string) bool {
	return os.Getenv(ffName) == "true"
}
