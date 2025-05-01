package watch_graph //nolint:stylecheck

import (
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) collectDeploymentV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[appsv1.Deployment](obj)
	if err != nil {
		return err
	}

	// Deployment transitively references things in the Pod's spec. Hence, use transitive ref type.
	err = vx.collectPodSpecV1Arcs(&o.Spec.Template.Spec, transitiveReferenceArcType)
	if err != nil {
		return err
	}

	// TODO look for ReplicaSets based on label selector?

	return nil
}
