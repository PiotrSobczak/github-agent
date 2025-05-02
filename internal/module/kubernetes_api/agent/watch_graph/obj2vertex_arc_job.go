package watch_graph //nolint:stylecheck

import (
	batchv1 "k8s.io/api/batch/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) collectJobV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[batchv1.Job](obj)
	if err != nil {
		return err
	}

	// Job transitively references things in the Pod's spec. Hence, use transitive ref type.
	err = vx.collectPodSpecV1Arcs(&o.Spec.Template.Spec, transitiveReferenceArcType)
	if err != nil {
		return err
	}

	return nil
}
