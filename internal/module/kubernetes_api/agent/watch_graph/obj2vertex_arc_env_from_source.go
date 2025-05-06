package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectEnvFromSourceV1Arcs(e *corev1.EnvFromSource, arcType ArcType) *Error {
	if e.ConfigMapRef != nil {
		vx.setArcToConfigMap(e.ConfigMapRef.Name, nil, arcType)
	}
	if e.SecretRef != nil {
		vx.setArcToSecret(e.SecretRef.Name, nil, arcType)
	}
	return nil
}
