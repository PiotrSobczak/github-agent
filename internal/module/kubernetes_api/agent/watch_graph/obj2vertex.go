package watch_graph //nolint:staticcheck

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type vertexGKID struct {
	GK schema.GroupKind
	// The namespace to use if object is namespaced and the source object's namespace should not be used.
	NamespaceOverride string
	Name              string
}

// wgObject2vertex collects vertex and arc data for a Kubernetes object.
// Instances are not reusable.
type wgObject2vertex struct {
	gvr  schema.GroupVersionResource
	info gvrInfo

	// Fields below accumulate results for Get().
	ns       string // empty or namespace of the object
	name     string // name of the object
	arcSet   ArcSetWithData[vertexGKID, ArcType, ArcAttrs]
	warnings []Warning
}

func (vx *wgObject2vertex) Get(obj *unstructured.Unstructured) (VertexData, ArcSetWithData[vertexGKID, ArcType, ArcAttrs], []Warning, *Error) {
	// 1. Must set ns and name first since they are used to construct warnings
	vx.ns = obj.GetNamespace()
	vx.name = obj.GetName()

	// 2. Collect arcs
	err := vx.collectArcs(obj)
	if err != nil {
		return VertexData{}, nil, vx.warnings, err
	}

	// 3. Collect vertex data
	vd := vx.object2vertexData(obj)

	return vd, vx.arcSet, vx.warnings, nil
}

func (vx *wgObject2vertex) appendWarning(warning Warning) {
	vx.warnings = append(vx.warnings, warning)
}

func (vx *wgObject2vertex) appendObjectProcessingWarning(message string) {
	vx.appendWarning(NewObjectProcessingWarning(vx.gvr, vx.ns, vx.name, message))
}
