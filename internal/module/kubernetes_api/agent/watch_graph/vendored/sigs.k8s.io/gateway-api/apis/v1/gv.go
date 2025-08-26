package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	GroupName  = "gateway.networking.k8s.io"
	Version    = "v1"
	APIVersion = GroupName + "/" + Version
)

var (
	GroupVersion = schema.GroupVersion{Group: GroupName, Version: Version}

	GatewayTypeMeta      = tm("Gateway")
	GatewayClassTypeMeta = tm("GatewayClass")
	HTTPRouteTypeMeta    = tm("HTTPRoute")
	GRPCRouteTypeMeta    = tm("GRPCRoute")
)

func tm(kind string) metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: APIVersion,
		Kind:       kind,
	}
}
