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
	return vx.collectPersistentVolumeClaimSpecV1Arcs(&o.Spec, referenceArcType)
}

func (vx *wgObject2vertex) collectPersistentVolumeClaimSpecV1Arcs(spec *corev1.PersistentVolumeClaimSpec, arcType ArcType) *Error {
	vx.setArcTo(
		persistentVolumeGVK.Group,
		persistentVolumeGVK.Kind,
		spec.VolumeName,
		persistentVolumeGVK.Version,
		"",
		nil,
		arcType,
	)
	if spec.StorageClassName != nil {
		vx.setArcTo(
			storageClassV1GVK.Group,
			storageClassV1GVK.Kind,
			*spec.StorageClassName,
			storageClassV1GVK.Version,
			"",
			nil,
			arcType,
		)
	}
	if spec.DataSource != nil {
		vx.setArcTo(
			ptr.Deref(spec.DataSource.APIGroup, ""),
			spec.DataSource.Kind,
			spec.DataSource.Name,
			"v1", // v1 matches the PersistentVolumeClaim version
			"",
			nil,
			arcType,
		)
	}
	if spec.DataSourceRef != nil {
		vx.setArcTo(
			ptr.Deref(spec.DataSourceRef.APIGroup, ""),
			spec.DataSourceRef.Kind,
			spec.DataSourceRef.Name,
			"v1", // v1 matches the PersistentVolumeClaim version
			ptr.Deref(spec.DataSourceRef.Namespace, ""),
			nil,
			arcType,
		)
	}
	if spec.VolumeAttributesClassName != nil {
		vx.setArcTo(
			volumeAttributesClassV1Beta1GVK.Group,
			volumeAttributesClassV1Beta1GVK.Kind,
			*spec.VolumeAttributesClassName,
			volumeAttributesClassV1Beta1GVK.Version,
			"",
			nil,
			arcType,
		)
	}
	return nil
}
