package watch_graph //nolint:stylecheck

import (
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) collectClusterRoleBindingV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[rbacv1.ClusterRoleBinding](obj)
	if err != nil {
		return err
	}
	// Can only reference ClusterRole, so version from that GVK.
	vx.setArcTo(o.RoleRef.APIGroup, o.RoleRef.Kind, o.RoleRef.Name, clusterRoleGVK.Version, "", nil, referenceArcType)

	collectEach(o.Subjects, referenceArcType, vx.collectRBACSubjectV1Arcs)

	return nil
}
