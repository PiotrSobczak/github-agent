package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
)

func (vx *wgObject2vertex) collectPersistentVolumeClaimV1Arcs(obj *unstructured.Unstructured) *Error {
	o, err := unstructuredToTyped[corev1.PersistentVolumeClaim](obj)
	if err != nil {
		return err
	}
	vx.setArcTo(
		persistentVolumeGVK.Group,
		persistentVolumeGVK.Kind,
		o.Spec.VolumeName,
		persistentVolumeGVK.Version,
		"",
		nil,
		referenceArcType,
	)
	if o.Spec.StorageClassName != nil {
		vx.setArcTo(
			storageClassV1GVK.Group,
			storageClassV1GVK.Kind,
			*o.Spec.StorageClassName,
			storageClassV1GVK.Version,
			"",
			nil,
			referenceArcType,
		)
	}
	if o.Spec.DataSource != nil {
		vx.setArcTo(
			ptr.Deref(o.Spec.DataSource.APIGroup, ""),
			o.Spec.DataSource.Kind,
			o.Spec.DataSource.Name,
			"v1", // v1 matches the PersistentVolumeClaim version
			"",
			nil,
			referenceArcType,
		)
	}
	if o.Spec.DataSourceRef != nil {
		vx.setArcTo(
			ptr.Deref(o.Spec.DataSourceRef.APIGroup, ""),
			o.Spec.DataSourceRef.Kind,
			o.Spec.DataSourceRef.Name,
			"v1", // v1 matches the PersistentVolumeClaim version
			ptr.Deref(o.Spec.DataSourceRef.Namespace, ""),
			nil,
			referenceArcType,
		)
	}
	if o.Spec.VolumeAttributesClassName != nil {
		vx.setArcTo(
			volumeAttributesClassV1Beta1GVK.Group,
			volumeAttributesClassV1Beta1GVK.Kind,
			*o.Spec.VolumeAttributesClassName,
			volumeAttributesClassV1Beta1GVK.Version,
			"",
			nil,
			referenceArcType,
		)
	}
	return nil
}
