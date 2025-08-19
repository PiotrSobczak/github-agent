package watch_graph //nolint:staticcheck

import (
	gatewayapiv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/sigs.k8s.io/gateway-api/apis/v1"
	"k8s.io/utils/ptr"
)

func (vx *wgObject2vertex) collectGatewayParentRefV1Arcs(o *gatewayapiv1.ParentReference, arcType ArcType) {
	vx.setArcTo(
		string(ptr.Deref(o.Group, "gateway.networking.k8s.io")),
		string(ptr.Deref(o.Kind, "")),
		string(o.Name),
		string(ptr.Deref(o.Namespace, "")),
		ArcAttrs{},
		arcType,
	)
}
