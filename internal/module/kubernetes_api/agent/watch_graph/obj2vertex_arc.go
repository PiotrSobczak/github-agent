package watch_graph //nolint:staticcheck

import (
	helmv2 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/github.com/fluxcd/helm-controller/api/v2"
	kustomizev1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/github.com/fluxcd/kustomize-controller/api/v1"
	sourcev1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/github.com/fluxcd/source-controller/api/v1"
	appsv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/apps/v1"
	autoscalingv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/autoscaling/v1"
	autoscalingv2 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/autoscaling/v2"
	batchv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/batch/v1"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/core"
	corev1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/core/v1"
	eventsv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/events/v1"
	networkingv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/networking/v1"
	rbacv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/rbac/v1"
	storagev1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/storage/v1"
	gatewayapiv1 "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/sigs.k8s.io/gateway-api/apis/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func (vx *wgObject2vertex) collectArcs(obj *unstructured.Unstructured) *Error {
	vx.collectOwnerReferencesArcs(obj)
	return vx.collectKindSpecificArcs(obj)
}

func (vx *wgObject2vertex) collectKindSpecificArcs(obj *unstructured.Unstructured) *Error {
	switch typeMeta(obj) {

	// Core
	case corev1.PodTypeMeta:
		return vx.collectPodV1Arcs(obj)
	case corev1.ReplicationControllerTypeMeta:
		return vx.collectReplicationControllerV1Arcs(obj)
	case corev1.ServiceAccountTypeMeta:
		return vx.collectServiceAccountV1Arcs(obj)
	case corev1.PersistentVolumeClaimTypeMeta:
		return vx.collectPersistentVolumeClaimV1Arcs(obj)
	case corev1.PersistentVolumeTypeMeta:
		return vx.collectPersistentVolumeV1Arcs(obj)

	// Events
	case eventsv1.EventTypeMeta:
		return vx.collectEventV1Arcs(obj)

	// Apps
	case appsv1.DeploymentTypeMeta:
		return vx.collectDeploymentV1Arcs(obj)
	case appsv1.ReplicaSetTypeMeta:
		return vx.collectReplicaSetV1Arcs(obj)
	case appsv1.DaemonSetTypeMeta:
		return vx.collectDaemonSetV1Arcs(obj)
	case appsv1.StatefulSetTypeMeta:
		return vx.collectStatefulSetV1Arcs(obj)

	// RBAC
	case rbacv1.ClusterRoleBindingTypeMeta:
		return vx.collectClusterRoleBindingV1Arcs(obj)
	case rbacv1.RoleBindingTypeMeta:
		return vx.collectRoleBindingV1Arcs(obj)

	// Batch
	case batchv1.JobTypeMeta:
		return vx.collectJobV1Arcs(obj)
	case batchv1.CronJobTypeMeta:
		return vx.collectCronJobV1Arcs(obj)

	// Autoscaling
	case autoscalingv1.HorizontalPodAutoscalerTypeMeta:
		return vx.collectHorizontalPodAutoscalerV1Arcs(obj)
	case autoscalingv2.HorizontalPodAutoscalerTypeMeta:
		return vx.collectHorizontalPodAutoscalerV2Arcs(obj)

	// Networking
	case networkingv1.IngressTypeMeta:
		return vx.collectIngressV1Arcs(obj)

	// Gateway API (networking sig)
	case gatewayapiv1.GatewayTypeMeta:
		return vx.collectGatewayV1Arcs(obj)
	case gatewayapiv1.GatewayClassTypeMeta:
		return vx.collectGatewayClassV1Arcs(obj)
	case gatewayapiv1.HTTPRouteTypeMeta:
		return vx.collectGatewayHTTPRouteV1Arcs(obj)
	case gatewayapiv1.GRPCRouteTypeMeta:
		return vx.collectGatewayGRPCRouteV1Arcs(obj)

	// Storage
	case storagev1.CSIStorageCapacityTypeMeta:
		return vx.collectCSIStorageCapacityV1Arcs(obj)
	case storagev1.VolumeAttachmentTypeMeta:
		return vx.collectVolumeAttachmentV1Arcs(obj)

	// FluxCD
	case sourcev1.GitRepositoryTypeMeta:
		return vx.collectFluxCDSourceControllerGitRepositoryV1Arcs(obj)
	case sourcev1.OCIRepositoryTypeMeta:
		return vx.collectFluxCDSourceControllerOCIRepositoryV1Arcs(obj)
	case sourcev1.HelmRepositoryTypeMeta:
		return vx.collectFluxCDSourceControllerHelmRepositoryV1Arcs(obj)
	case sourcev1.HelmChartTypeMeta:
		return vx.collectFluxCDSourceControllerHelmChartV1Arcs(obj)
	case sourcev1.BucketTypeMeta:
		return vx.collectFluxCDSourceControllerBucketV1Arcs(obj)

	case kustomizev1.KustomizationTypeMeta:
		return vx.collectFluxCDKustomizeControllerKustomizationV1Arcs(obj)

	case helmv2.HelmReleaseTypeMeta:
		return vx.collectFluxCDHelmControllerHelmReleaseV2Arcs(obj)
	}
	return nil
}

func (vx *wgObject2vertex) setArcToConfigMap(name string, arcAttrs ArcAttrs, arcType ArcType) { //nolint:unparam
	vx.setArcToGK(core.ConfigMapGK, name, arcAttrs, arcType)
}

func (vx *wgObject2vertex) setArcToSecret(name string, arcAttrs ArcAttrs, arcType ArcType) { //nolint:unparam
	vx.setArcToSecretNs(name, "", arcAttrs, arcType)
}

func (vx *wgObject2vertex) setArcToSecretNs(name, namespaceOverride string, arcAttrs ArcAttrs, arcType ArcType) {
	vx.setArcToGKNs(core.SecretGK, name, namespaceOverride, arcAttrs, arcType)
}

func (vx *wgObject2vertex) setArcToGK(gk schema.GroupKind, name string, arcAttrs ArcAttrs, arcType ArcType) {
	vx.setArcToGKNs(gk, name, "", arcAttrs, arcType)
}

func (vx *wgObject2vertex) setArcToGKNs(gk schema.GroupKind, name, namespaceOverride string, arcAttrs ArcAttrs, arcType ArcType) {
	arc2id := ArcToID[vertexGKID, ArcType]{
		To: vertexGKID{
			GK:                gk,
			NamespaceOverride: namespaceOverride,
			Name:              name,
		},
		ArcType: arcType,
	}
	vx.setArc(arc2id, arcAttrs)
}

func (vx *wgObject2vertex) setArcTo(group, kind, name, namespaceOverride string, arcAttrs ArcAttrs, arcType ArcType) {
	vx.setArcToGKNs(schema.GroupKind{Group: group, Kind: kind}, name, namespaceOverride, arcAttrs, arcType)
}

func (vx *wgObject2vertex) setArc(arc2id ArcToID[vertexGKID, ArcType], arcAttrs ArcAttrs) {
	if vx.arcSet == nil { // allocate the map lazily, only when needed.
		vx.arcSet = make(ArcSetWithData[vertexGKID, ArcType, ArcAttrs])
	}
	vx.arcSet[arc2id] = arcAttrs
}

func collectEach[T any](vals []T, arcType ArcType, f func(*T, ArcType)) {
	for i := range vals {
		f(&vals[i], arcType) // avoid copying, just pass a pointer
	}
}

func unstructuredToTyped[T any](obj *unstructured.Unstructured) (*T, *Error) {
	var o T
	err := runtime.DefaultUnstructuredConverter.FromUnstructured(obj.Object, &o)
	if err != nil {
		return nil, &Error{
			Message: err.Error(),
			Code:    InvalidArgument,
		}
	}
	return &o, nil
}

// no parsing vs GVK
func typeMeta(obj *unstructured.Unstructured) metav1.TypeMeta {
	return metav1.TypeMeta{
		Kind:       obj.GetKind(),
		APIVersion: obj.GetAPIVersion(),
	}
}
