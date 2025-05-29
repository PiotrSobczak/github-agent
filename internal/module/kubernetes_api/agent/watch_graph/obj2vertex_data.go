package watch_graph //nolint:staticcheck

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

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
