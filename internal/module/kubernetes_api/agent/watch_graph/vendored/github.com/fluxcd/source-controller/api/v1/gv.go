package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	GroupName  = "source.toolkit.fluxcd.io"
	Version    = "v1"
	APIVersion = GroupName + "/" + Version
)

var (
	GroupVersion = schema.GroupVersion{Group: GroupName, Version: Version}

	GitRepositoryTypeMeta  = tm("GitRepository")
	OCIRepositoryTypeMeta  = tm("OCIRepository")
	HelmRepositoryTypeMeta = tm("HelmRepository")
	HelmChartTypeMeta      = tm("HelmChart")
	BucketTypeMeta         = tm("Bucket")
)

func tm(kind string) metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: APIVersion,
		Kind:       kind,
	}
}
