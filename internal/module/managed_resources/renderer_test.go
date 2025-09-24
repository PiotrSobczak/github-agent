package managed_resources //nolint:staticcheck

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestRendered_renderObject(t *testing.T) {
	// GIVEN
	template := []byte(`
apiVersion: v1
kind: Namespace
metadata:
  name: '{{ .environment.slug }}-{{ .project.id }}-{{ .agent.id }}'
`)
	expectedRendered := []byte(`
apiVersion: v1
kind: Namespace
metadata:
  name: 'any-slug-1-2'
`)

	// WHEN
	u, err := renderObject(template, map[string]any{
		"environment": map[string]any{
			"slug": "any-slug",
		},
		"project": map[string]any{
			"id": 1,
		},
		"agent": map[string]any{
			"id": 2,
		},
	})
	require.NoError(t, err)

	// THEN
	actualRendered, err := yaml.Marshal(u.Object)
	require.NoError(t, err)

	assert.YAMLEq(t, string(expectedRendered), string(actualRendered))
}

func TestRendered_renderObject_funcs(t *testing.T) {
	// GIVEN
	template := []byte(`
apiVersion: v1
kind: Namespace
metadata:
  name: '{{ .environment.slug | lower }}-{{ .project.id }}-{{ .agent.id }}'
`)
	expectedRendered := []byte(`
apiVersion: v1
kind: Namespace
metadata:
  name: 'any-slug-1-2'
`)

	// WHEN
	u, err := renderObject(template, map[string]any{
		"environment": map[string]any{
			"slug": "ANY-SLUG",
		},
		"project": map[string]any{
			"id": 1,
		},
		"agent": map[string]any{
			"id": 2,
		},
	})
	require.NoError(t, err)

	// THEN
	actualRendered, err := yaml.Marshal(u.Object)
	require.NoError(t, err)

	assert.YAMLEq(t, string(expectedRendered), string(actualRendered))
}
