package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const GroupName = "batch"

var GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1"}
