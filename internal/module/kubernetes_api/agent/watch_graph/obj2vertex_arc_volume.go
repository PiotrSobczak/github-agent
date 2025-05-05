package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectVolumeV1Arcs(v *corev1.Volume, arcType ArcType) *Error {
	if v.Secret != nil {
		vx.setArcTo(secretGVK.Group, secretGVK.Kind, v.Secret.SecretName, secretGVK.Version, "", nil, arcType)
	} else if v.ConfigMap != nil {
		vx.setArcTo(configMapGVK.Group, configMapGVK.Kind, v.ConfigMap.Name, configMapGVK.Version, "", nil, arcType)
	}
	return nil
}
