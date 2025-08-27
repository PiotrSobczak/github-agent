package watch_graph //nolint:staticcheck

import (
	"maps"

	corev1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) object2vertexData(obj *unstructured.Unstructured) VertexData {
	o := obj.Object
	if typeMeta(obj) == corev1.SecretTypeMeta {
		// Erase the contents of Secrets.
		o = maps.Clone(o)
		delete(o, "data")
	}
	return VertexData{
		Object:   o,
		JSONPath: vx.info.object.JSONPath,
	}
}
