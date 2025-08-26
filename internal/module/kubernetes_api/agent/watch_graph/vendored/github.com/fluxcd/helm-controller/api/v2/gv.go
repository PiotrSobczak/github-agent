package v2

import (
	helmapi "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/github.com/fluxcd/helm-controller/api"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Version    = "v2"
	APIVersion = helmapi.GroupName + "/" + Version
)

var (
	GroupVersion = schema.GroupVersion{Group: helmapi.GroupName, Version: Version}

	HelmReleaseTypeMeta = tm("HelmRelease")
)

func tm(kind string) metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: APIVersion,
		Kind:       kind,
	}
}
