package v2

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const GroupName = "helm.toolkit.fluxcd.io"

var GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v2"}
