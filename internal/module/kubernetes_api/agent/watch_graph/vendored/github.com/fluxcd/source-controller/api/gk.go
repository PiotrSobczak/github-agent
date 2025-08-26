package api

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	GroupName = "source.toolkit.fluxcd.io"
)

var (
	GitRepositoryGK = gk("GitRepository")
)

func gk(kind string) schema.GroupKind {
	return schema.GroupKind{
		Group: GroupName,
		Kind:  kind,
	}
}
