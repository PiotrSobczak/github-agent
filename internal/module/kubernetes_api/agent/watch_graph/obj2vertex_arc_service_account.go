package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (vx *wgObject2vertex) collectServiceAccountV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[corev1.ServiceAccount](obj)
	if err != nil {
		return err
	}

	return collectEach(o.ImagePullSecrets, referenceArcType, func(ref *corev1.LocalObjectReference, arcType ArcType) *Error {
		vx.setArcToSecret(ref.Name, nil, arcType)
		return nil
	})
}
