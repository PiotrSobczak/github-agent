package server

import (
	"context"
	"fmt"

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
	clusterScoped, namespaced := splitNamespacedAndClusterScoped(objs)

	// Must dry run and then apply Namespace, etc so that namespaced resources pass their dry run (namespace has to exist)
	clusterScoped, err := m.dryApply(ctx, clusterScoped)
	if err != nil {
		return nil, err
	}

	namespaced, err = m.dryApply(ctx, namespaced)
	if err != nil {
		return nil, err
	}

	return append(clusterScoped, namespaced...), nil
}

func (m *objManager) dryApply(ctx context.Context, objs []*unstructured.Unstructured) ([]*unstructured.Unstructured, error) {
	_, err := m.apply(ctx, objs, true)
	if err != nil {
		return nil, fmt.Errorf("dry run: %w", err)
	}

	return m.apply(ctx, objs, false)
}

func (m *objManager) apply(ctx context.Context, objs []*unstructured.Unstructured, dryRun bool) ([]*unstructured.Unstructured, error) {
	var dryRunObjs []string

	if dryRun {
		dryRunObjs = []string{metav1.DryRunAll}
	}

	applied := make([]*unstructured.Unstructured, 0, len(objs))
	for _, obj := range objs {
		gvk := obj.GetObjectKind().GroupVersionKind()
		mapping, err := m.mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if err != nil {
			return nil, fmt.Errorf("mapper: %w", err)
		}
		ns := obj.GetNamespace()
		name := obj.GetName()
		resp, err := m.client.
			Resource(mapping.Resource).
			Namespace(ns). // it's ok if this is an empty string
			Apply(ctx, name, obj, metav1.ApplyOptions{
				Force:        true,
				FieldManager: m.fieldManager,
				DryRun:       dryRunObjs,
			})
		if err != nil {
			return nil, fmt.Errorf("apply gvk=%s, ns=%s, name=%s: %w", gvk, ns, name, err)
		}
		applied = append(applied, resp)
	}
	return applied, nil
}

func splitNamespacedAndClusterScoped(objs []*unstructured.Unstructured) ([]*unstructured.Unstructured, []*unstructured.Unstructured) {
	var clusterScoped []*unstructured.Unstructured
	var namespaced []*unstructured.Unstructured
	for _, obj := range objs {
		if obj.GetNamespace() == "" {
			clusterScoped = append(clusterScoped, obj)
		} else {
			namespaced = append(namespaced, obj)
		}
	}
	return clusterScoped, namespaced
}
