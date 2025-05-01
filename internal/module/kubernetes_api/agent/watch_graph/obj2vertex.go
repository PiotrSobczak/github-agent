package watch_graph //nolint:stylecheck

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	secretGVK    = corev1.SchemeGroupVersion.WithKind("Secret")
	configMapGVK = corev1.SchemeGroupVersion.WithKind("ConfigMap")
	podGVK       = corev1.SchemeGroupVersion.WithKind("Pod")

	clusterRoleBindingGVK = rbacv1.SchemeGroupVersion.WithKind("ClusterRoleBinding")
	roleBindingGVK        = rbacv1.SchemeGroupVersion.WithKind("RoleBinding")

	deploymentGVK = appsv1.SchemeGroupVersion.WithKind("Deployment")
	replicaSetGVK = appsv1.SchemeGroupVersion.WithKind("ReplicaSet")
)

// wgObject2vertex collects vertex and arc data for a Kubernetes object.
// Instances are not reusable.
type wgObject2vertex struct {
	info    gvrInfo
	gk2info func(schema.GroupKind) gvrInfoLite // returns an empty struct if mapping was not found

	// Fields below accumulate results for Get().
	ns       string // empty or namespace of the object
	name     string // name of the object
	arcSet   arcSet[VertexID, ArcType, ArcData]
	warnings []Warning
}

func (vx *wgObject2vertex) Get(obj *unstructured.Unstructured) (VertexData, arcSet[VertexID, ArcType, ArcData], []Warning, *Error) {
	vx.ns = obj.GetNamespace()
	vx.name = obj.GetName()
	vd, err := vx.object2vertexData(obj)
	if err != nil {
		return VertexData{}, nil, vx.warnings, err
	}
	err = vx.collectArcs(obj)
	if err != nil {
		return VertexData{}, nil, vx.warnings, err
	}
	return vd, vx.arcSet, vx.warnings, nil
}

func (vx *wgObject2vertex) appendWarning(warning Warning) {
	vx.warnings = append(vx.warnings, warning)
}

func (vx *wgObject2vertex) appendObjectProcessingWarning(message string) {
	vx.appendWarning(NewObjectProcessingWarning(vx.info.gvr, vx.ns, vx.name, message))
}
