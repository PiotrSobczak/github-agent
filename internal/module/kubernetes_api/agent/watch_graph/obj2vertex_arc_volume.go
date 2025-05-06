package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectVolumeV1Arcs(v *corev1.Volume, arcType ArcType) *Error {
	// Only a single field is set.
	switch {
	case v.PersistentVolumeClaim != nil:
		vx.setArcTo(
			persistentVolumeClaimGVK.Group,
			persistentVolumeClaimGVK.Kind,
			v.PersistentVolumeClaim.ClaimName,
			persistentVolumeClaimGVK.Version,
			"",
			nil,
			arcType,
		)
	case v.Secret != nil:
		vx.setArcToSecret(v.Secret.SecretName, nil, arcType)
	case v.ConfigMap != nil:
		vx.setArcToConfigMap(v.ConfigMap.Name, nil, arcType)
	case v.Projected != nil:
		for i := range v.Projected.Sources {
			vx.collectVolumeProjectionV1Arcs(&v.Projected.Sources[i], arcType) // don't copy
		}
	case v.CSI != nil:
		if v.CSI.NodePublishSecretRef != nil {
			vx.setArcToSecret(v.CSI.NodePublishSecretRef.Name, nil, arcType)
		}
	case v.Ephemeral != nil:
		vx.collectPersistentVolumeClaimSpecV1Arcs(&v.Ephemeral.VolumeClaimTemplate.Spec, transitiveReferenceArcType)
	}
	return nil
}

func (vx *wgObject2vertex) collectVolumeProjectionV1Arcs(p *corev1.VolumeProjection, arcType ArcType) {
	switch {
	case p.Secret != nil:
		vx.setArcToSecret(p.Secret.Name, nil, arcType)
	case p.ConfigMap != nil:
		vx.setArcToConfigMap(p.ConfigMap.Name, nil, arcType)
	case p.ClusterTrustBundle != nil:
		if p.ClusterTrustBundle.Name != nil {
			vx.setArcTo(
				clusterTrustBundleV1Alpha1GVK.Group,
				clusterTrustBundleV1Alpha1GVK.Kind,
				*p.ClusterTrustBundle.Name,
				clusterTrustBundleV1Alpha1GVK.Version,
				"",
				nil,
				arcType,
			)
		}
	}
}
