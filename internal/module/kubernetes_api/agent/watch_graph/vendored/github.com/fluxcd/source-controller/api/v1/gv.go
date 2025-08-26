package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const GroupName = "source.toolkit.fluxcd.io"

var GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1"}
