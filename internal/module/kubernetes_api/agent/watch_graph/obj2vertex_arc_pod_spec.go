package watch_graph //nolint:stylecheck

import (
	corev1 "k8s.io/api/core/v1"
)

func (vx *wgObject2vertex) collectPodSpecV1Arcs(s *corev1.PodSpec, arcType ArcType) *Error {
	err := collectEach(s.Volumes, arcType, vx.collectVolumeV1Arcs)
	if err != nil {
		return err
	}
	err = collectEach(s.InitContainers, arcType, vx.collectContainerV1Arcs)
	if err != nil {
		return err
	}
	err = collectEach(s.Containers, arcType, vx.collectContainerV1Arcs)
	if err != nil {
		return err
	}
	err = collectEach(s.EphemeralContainers, arcType, vx.collectEphemeralContainerV1Arcs)
	if err != nil {
		return err
	}
	return nil
}
