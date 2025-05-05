package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectEnvVarV1Arcs(v *corev1.EnvVar, arcType ArcType) *Error {
	if v.ValueFrom == nil {
		return nil
	}
	if v.ValueFrom.ConfigMapKeyRef != nil {
		vx.setArcTo(configMapGVK.Group, configMapGVK.Kind, v.ValueFrom.ConfigMapKeyRef.Name, configMapGVK.Version, "", nil, arcType)
	}
	if v.ValueFrom.SecretKeyRef != nil {
		vx.setArcTo(secretGVK.Group, secretGVK.Kind, v.ValueFrom.SecretKeyRef.Name, secretGVK.Version, "", nil, arcType)
	}
	return nil
}
