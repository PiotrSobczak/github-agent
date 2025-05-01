package watch_graph //nolint:stylecheck

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
)

var (
	secretGVK = corev1.SchemeGroupVersion.WithKind("Secret")
)

// wgObject2vertex collects vertex and arc data for a Kubernetes object.
// Instances are not reusable.
type wgObject2vertex struct {
	info    gvrInfo
	gk2info func(schema.GroupKind) gvrInfoLite // returns an empty struct if mapping was not found

	// Fields below accumulate results for Get().
	arcSet   arcSet[VertexID, ArcType, ArcData]
	warnings []Warning
}

func (vx *wgObject2vertex) Get(obj *unstructured.Unstructured) (VertexData, arcSet[VertexID, ArcType, ArcData], []Warning, *Error) {
	vd, err := vx.object2vertexData(obj)
	if err != nil {
		return VertexData{}, nil, vx.warnings, err
	}
	err = vx.collectArcs(obj)
	if err != nil {
		return VertexData{}, nil, vx.warnings, err
	}
	return vd, vx.arcSet, vx.warnings, nil
}

func (vx *wgObject2vertex) object2vertexData(obj *unstructured.Unstructured) (VertexData, *Error) {
	o := *obj
	if o.GetObjectKind().GroupVersionKind() == secretGVK {
		// Erase the contents of Secrets.
		o.Object = maps.Clone(o.Object)
		delete(o.Object, "data")
	}

	var vd VertexData
	var err error
	if vx.info.object.JSONPath == nil { // whole object
		vd.Object, err = json.Marshal(o.Object) // directly marshal the object to avoid copying in obj.MarshalJSON().
	} else { // use JSON path
		var results [][]reflect.Value
		results, err = vx.info.object.JSONPath.FindResults(o.Object)
		if err != nil {
			return VertexData{}, &Error{
				Message: err.Error(),
				Code:    InvalidArgument,
			}
		}
		if len(results) != 1 {
			return VertexData{}, &Error{
				Message: fmt.Sprintf("expected exactly one result from JSON path, got %d", len(results)),
				Code:    InternalError,
			}
		}
		res := make([]any, 0, len(results[0]))
		for _, result := range results[0] {
			res = append(res, result.Interface())
		}
		vd.JSONPath, err = json.Marshal(res)
	}
	if err != nil {
		return VertexData{}, &Error{
			Message: err.Error(),
			Code:    InternalError,
		}
	}
	return vd, nil
}

func (vx *wgObject2vertex) collectArcs(obj *unstructured.Unstructured) *Error {
	err := vx.collectOwnerReferencesArcs(obj)
	if err != nil {
		return err
	}
	return vx.collectKindSpecificArcs(obj)
}

func (vx *wgObject2vertex) collectOwnerReferencesArcs(obj *unstructured.Unstructured) *Error {
	refs := obj.GetOwnerReferences()
	if len(refs) == 0 {
		return nil
	}
	if vx.arcSet == nil {
		vx.arcSet = make(arcSet[VertexID, ArcType, ArcData])
	}
	ns := obj.GetNamespace()
	n := obj.GetName()
	for _, ref := range refs {
		err := vx.ownerReference2arc(ref, ns, n)
		if err != nil {
			return err
		}
	}
	return nil
}

func (vx *wgObject2vertex) collectKindSpecificArcs(obj *unstructured.Unstructured) *Error {
	// TODO
	//switch obj.GroupVersionKind() {
	//
	//}
	return nil
}

func (vx *wgObject2vertex) ownerReference2arc(ref metav1.OwnerReference, namespace, name string) *Error {
	gv, err := schema.ParseGroupVersion(ref.APIVersion)
	if err != nil {
		vx.appendWarning(NewObjectProcessingWarning(vx.info.gvr, namespace, name, err.Error()))
		return nil
	}
	gk := schema.GroupKind{Group: gv.Group, Kind: ref.Kind}
	info := vx.gk2info(gk)
	var emptyInfo gvrInfoLite
	if info == emptyInfo {
		vx.appendWarning(NewObjectProcessingWarning(vx.info.gvr, namespace, name,
			fmt.Sprintf("unknown object group/kind in owner reference: %s", gk)))
		return nil
	}
	if info.gvr.Version == "" {
		info.gvr.Version = gv.Version // if we didn't select any versions for that GVR, then use the version from the ref.
	}
	var ns string
	if info.namespaced { // if it's a ref to a namespaced object, then use the namespace of the object (presume same namespace).
		ns = namespace
	}
	var data map[string]any
	data = maybeSet(ptr.Deref(ref.Controller, false), data, "c", true)
	data = maybeSet(ptr.Deref(ref.BlockOwnerDeletion, false), data, "b", true)

	var arcdata ArcData
	if len(data) > 0 {
		arcdata, err = json.Marshal(data)
		if err != nil {
			return &Error{
				Message: err.Error(),
				Code:    InternalError,
			}
		}
	}
	arc2id := ArcToID[VertexID, ArcType]{
		To: VertexID{
			GVR:       info.gvr,
			Namespace: ns,
			Name:      ref.Name,
		},
		ArcType: ownerReferenceArcType,
	}
	vx.arcSet[arc2id] = arcdata

	return nil
}
func (vx *wgObject2vertex) appendWarning(warning Warning) {
	vx.warnings = append(vx.warnings, warning)
}

func maybeSet(cond bool, mp map[string]any, key string, val bool) map[string]any {
	if !cond {
		return mp
	}
	if mp == nil {
		mp = make(map[string]any)
	}
	mp[key] = val
	return mp
}
