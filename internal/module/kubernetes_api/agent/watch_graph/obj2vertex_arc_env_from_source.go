package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectEnvFromSourceV1Arcs(e *corev1.EnvFromSource, arcType ArcType) *Error {
	if e.ConfigMapRef != nil {
		vx.setArcTo(configMapGVK.Group, configMapGVK.Kind, e.ConfigMapRef.Name, configMapGVK.Version, "", nil, arcType)
	}
	if e.SecretRef != nil {
		vx.setArcTo(secretGVK.Group, secretGVK.Kind, e.SecretRef.Name, secretGVK.Version, "", nil, arcType)
	}
	return nil
}
