package watch_graph //nolint:stylecheck

import (
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) collectRoleBindingV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[rbacv1.RoleBinding](obj)
	if err != nil {
		return err
	}
	vx.setArcTo(o.RoleRef.APIGroup, o.RoleRef.Kind, o.RoleRef.Name, "v1", "", nil, referenceArcType)

	return nil
}
