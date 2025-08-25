package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const GroupName = "rbac.authorization.k8s.io"

var GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1"}
