package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectEnvVarV1Arcs(v *corev1.EnvVar, arcType ArcType) *Error {
	if v.ValueFrom == nil {
		return nil
	}
	if v.ValueFrom.ConfigMapKeyRef != nil {
		vx.setArcToConfigMap(v.ValueFrom.ConfigMapKeyRef.Name, nil, arcType)
	}
	if v.ValueFrom.SecretKeyRef != nil {
		vx.setArcToSecret(v.ValueFrom.SecretKeyRef.Name, nil, arcType)
	}
	return nil
}
