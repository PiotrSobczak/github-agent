package server

import (
	"context"
	"fmt"
	"slices"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
)

type objManager struct {
	client       dynamic.Interface
	mapper       meta.RESTMapper
	fieldManager string
}

func (m *objManager) Apply(ctx context.Context, objs []*unstructured.Unstructured) ([]*unstructured.Unstructured, error) {
	objs = slices.Clone(objs)
	sortNamespacedAfterClusterScoped(objs)
	applied := make([]*unstructured.Unstructured, 0, len(objs))
	for _, obj := range objs {
		gvk := obj.GetObjectKind().GroupVersionKind()
		mapping, err := m.mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if err != nil {
			return nil, fmt.Errorf("mapper: %w", err)
		}
		resp, err := m.client.
			Resource(mapping.Resource).
			Namespace(obj.GetNamespace()). // it's ok if this is an empty string
			Apply(ctx, obj.GetName(), obj, metav1.ApplyOptions{
				Force:        true,
				FieldManager: m.fieldManager,
			})
		if err != nil {
			return nil, fmt.Errorf("apply: %w", err)
		}
		applied = append(applied, resp)
	}
	return applied, nil
}

func sortNamespacedAfterClusterScoped(objs []*unstructured.Unstructured) {
	slices.SortFunc(objs, func(a, b *unstructured.Unstructured) int {
		aEmpty := a.GetNamespace() == ""
		bEmpty := b.GetNamespace() == ""
		switch {
		case aEmpty && !bEmpty:
			return -1
		case !aEmpty && bEmpty:
			return 1
		default:
			return 0
		}
	})
}
