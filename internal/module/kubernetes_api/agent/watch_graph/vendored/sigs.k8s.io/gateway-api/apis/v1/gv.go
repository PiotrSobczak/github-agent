package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const GroupName = "gateway.networking.k8s.io"

var GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1"}
