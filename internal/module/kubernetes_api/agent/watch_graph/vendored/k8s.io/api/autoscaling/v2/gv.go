package v2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	GroupName  = "autoscaling"
	Version    = "v2"
	APIVersion = GroupName + "/" + Version
)

var (
	GroupVersion = schema.GroupVersion{Group: GroupName, Version: Version}

	HorizontalPodAutoscalerTypeMeta = tm("HorizontalPodAutoscaler")
)

func tm(kind string) metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: APIVersion,
		Kind:       kind,
	}
}
