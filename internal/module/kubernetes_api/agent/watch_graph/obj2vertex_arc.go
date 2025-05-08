package watch_graph //nolint:stylecheck

import (
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func (vx *wgObject2vertex) collectArcs(obj *unstructured.Unstructured) *Error {
	err := vx.collectOwnerReferencesArcs(obj)
	if err != nil {
		return err
	}
	return vx.collectKindSpecificArcs(obj)
}

func (vx *wgObject2vertex) collectKindSpecificArcs(obj *unstructured.Unstructured) *Error {
	switch obj.GroupVersionKind() {

	// Core
	case podGVK:
		return vx.collectPodV1Arcs(obj)
	case replicationControllerGVK:
		return vx.collectReplicationControllerV1Arcs(obj)
	case serviceAccountGVK:
		return vx.collectServiceAccountV1Arcs(obj)
	case persistentVolumeClaimGVK:
		return vx.collectPersistentVolumeClaimV1Arcs(obj)
	case persistentVolumeGVK:
		return vx.collectPersistentVolumeV1Arcs(obj)

	// Events
	case eventGVK:
		return vx.collectEventV1Arcs(obj)

	// Apps
	case deploymentGVK:
		return vx.collectDeploymentV1Arcs(obj)
	case replicaSetGVK:
		return vx.collectReplicaSetV1Arcs(obj)
	case daemonSetGVK:
		return vx.collectDaemonSetV1Arcs(obj)
	case statefulSetGVK:
		return vx.collectStatefulSetV1Arcs(obj)

	// RBAC
	case clusterRoleBindingGVK:
		return vx.collectClusterRoleBindingV1Arcs(obj)
	case roleBindingGVK:
		return vx.collectRoleBindingV1Arcs(obj)

	// Batch
	case jobGVK:
		return vx.collectJobV1Arcs(obj)
	case cronJobGVK:
		return vx.collectCronJobV1Arcs(obj)

	// Autoscaling
	case hpaV1GVK:
		return vx.collectHorizontalPodAutoscalerV1Arcs(obj)
	case hpaV2GVK:
		return vx.collectHorizontalPodAutoscalerV2Arcs(obj)

	// Networking
	case ingressGVK:
		return vx.collectIngressV1Arcs(obj)

	// Storage
	case csiStorageCapacityGVK:
		return vx.collectCSIStorageCapacityV1Arcs(obj)
	case volumeAttachmentGVK:
		return vx.collectVolumeAttachmentV1Arcs(obj)
	}
	return nil
}

func (vx *wgObject2vertex) setArcToConfigMap(name string, arcData ArcData, arcType ArcType) { //nolint:unparam
	vx.setArcToGVK(configMapGVK, name, arcData, arcType)
}

func (vx *wgObject2vertex) setArcToSecret(name string, arcData ArcData, arcType ArcType) { //nolint:unparam
	vx.setArcToGVK(secretGVK, name, arcData, arcType)
}

func (vx *wgObject2vertex) setArcToGVK(gvk schema.GroupVersionKind, name string, arcData ArcData, arcType ArcType) {
	vx.setArcTo(gvk.Group, gvk.Kind, name, gvk.Version, "", arcData, arcType)
}

// defaultVersion is the version to use if we didn't select any versions for that GVR.
// TODO make it possible to detect default version from discovery.
func (vx *wgObject2vertex) setArcTo(group, kind, name, defaultVersion, namespaceOverride string, arcData ArcData, arcType ArcType) {
	gk := schema.GroupKind{Group: group, Kind: kind}
	info := vx.gk2info(gk)
	var emptyInfo gvrInfoLite
	if info == emptyInfo {
		vx.appendObjectProcessingWarning(fmt.Sprintf("unknown object group/kind: %s", gk))
		return
	}
	if info.gvr.Version == "" {
		info.gvr.Version = defaultVersion
	}
	ns := metav1.NamespaceNone
	if info.namespaced { // if it's a ref to a namespaced object
		if namespaceOverride != "" {
			ns = namespaceOverride
		} else {
			ns = vx.ns // then use the namespace of the object (presume same namespace).
		}
	}
	arc2id := ArcToID[VertexID, ArcType]{
		To: VertexID{
			GVR:       info.gvr,
			Namespace: ns,
			Name:      name,
		},
		ArcType: arcType,
	}
	vx.setArc(arc2id, arcData)
}

func (vx *wgObject2vertex) setArc(arc2id ArcToID[VertexID, ArcType], arcData ArcData) {
	if vx.arcSet == nil { // allocate the map lazily, only when needed.
		vx.arcSet = make(arcSet[VertexID, ArcType, ArcData])
	}
	vx.arcSet[arc2id] = arcData
}

func collectEach[T any](vals []T, arcType ArcType, f func(*T, ArcType)) {
	for i := range vals {
		f(&vals[i], arcType) // avoid copying, just pass a pointer
	}
}

func collectEachErr[T any](vals []T, arcType ArcType, f func(*T, ArcType) *Error) *Error {
	for i := range vals {
		err := f(&vals[i], arcType) // avoid copying, just pass a pointer
		if err != nil {
			return err
		}
	}
	return nil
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
