package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	GroupName  = ""
	Version    = "v1"
	APIVersion = Version
)

var (
	GroupVersion = schema.GroupVersion{Group: GroupName, Version: Version}

	PodTypeMeta                   = tm("Pod")
	ReplicationControllerTypeMeta = tm("ReplicationController")
	ServiceAccountTypeMeta        = tm("ServiceAccount")
	PersistentVolumeClaimTypeMeta = tm("PersistentVolumeClaim")
	PersistentVolumeTypeMeta      = tm("PersistentVolume")
)

func tm(kind string) metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: APIVersion,
		Kind:       kind,
	}
}
