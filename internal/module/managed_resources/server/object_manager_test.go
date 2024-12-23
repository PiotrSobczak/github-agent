package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestSortNamespacedAfterClusterScoped(t *testing.T) {
	objs := []*unstructured.Unstructured{
		{
			Object: map[string]any{
				"metadata": map[string]any{
					"namespace": "123",
				},
			},
		},
		{},
	}

	sortNamespacedAfterClusterScoped(objs)

	assert.Empty(t, objs[0].GetNamespace())
	assert.NotEmpty(t, objs[1].GetNamespace())
}
