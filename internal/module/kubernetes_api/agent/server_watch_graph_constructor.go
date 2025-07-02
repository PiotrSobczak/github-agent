package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/fieldz"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
)

type watchGraphConstructor struct {
	log         *slog.Logger
	queries     []any // Elements are QueryInclude or QueryExclude
	namespaces  watch_graph.Namespaces
	roots       *rpc.Roots // can be nil
	rpcAPI      modshared.RPCAPI
	discoClient discovery.AggregatedDiscoveryInterface
	client      dynamic.Interface
	onAction    func(*rpc.Action)
	onWarn      func(*rpc.Warning)
}

func (c *watchGraphConstructor) New() *watch_graph.WatchGraph {
	return watch_graph.New(watch_graph.Opts{
		Log:         c.log,
		Queries:     c.queries,
		Namespaces:  c.namespaces,
		Roots:       c.roots,
		DiscoClient: c.discoClient,
		Client:      c.client,
		OnWarning:   c.onWarning,
		Graph: watch_graph.NewObjectGraph(watch_graph.ObjectGraphOpts[watch_graph.VertexID, watch_graph.ArcType, watch_graph.VertexData, watch_graph.ArcAttrs]{
			IsVertexDataEqual: func(a, b watch_graph.VertexData) bool {
				return reflect.DeepEqual(a.Object, b.Object) && reflect.DeepEqual(a.JSONPath, b.JSONPath)
			},
			IsArcDataEqual: func(a, b watch_graph.ArcAttrs) bool {
				return a == b
			},
			OnSetVertex:    c.onSetVertex,
			OnDeleteVertex: c.onDeleteVertex,
			OnSetArc:       c.onSetArc,
			OnDeleteArc:    c.onDeleteArc,
		}),
	})
}

func (c *watchGraphConstructor) onWarning(w watch_graph.Warning) {
	var attrs []byte
	if !w.Attributes.IsZero() {
		attrs, _ = c.toJSON(w.Attributes) // continue on error anyway
	}
	c.rpcAPI.HandleProcessingError(c.log, "Graph API warning", errors.New(w.Message), attributes(attrs))
	c.onWarn(&rpc.Warning{
		Type:       w.Type,
		Message:    w.Message,
		Attributes: attrs,
	})
}

func (c *watchGraphConstructor) toJSON(v any) ([]byte, bool) {
	data, errMarshal := json.Marshal(v)
	if errMarshal != nil {
		c.rpcAPI.HandleProcessingError(c.log, "JSON marshal error", errMarshal)
		c.onWarn(&rpc.Warning{
			Type:    watch_graph.InternalErrorWarnType,
			Message: fmt.Sprintf("JSON marshal error: %v", errMarshal),
		})
		return nil, false
	}
	return data, true
}

func (c *watchGraphConstructor) onSetVertex(vid watch_graph.VertexID, vd watch_graph.VertexData) {
	var objData, jsonPathData []byte
	var ok bool
	switch {
	case len(vd.Object) > 0:
		objData, ok = c.toJSON(vd.Object)
		if !ok {
			return
		}
	case len(vd.JSONPath) > 0:
		jsonPathData, ok = c.toJSON(vd.JSONPath)
		if !ok {
			return
		}
	}
	c.onAction(&rpc.Action{
		Action: &rpc.Action_SetVertex_{
			SetVertex: &rpc.Action_SetVertex{
				Vertex:   vid2actionVertex(vid),
				Object:   objData,
				JsonPath: jsonPathData,
			},
		},
	})
}

func (c *watchGraphConstructor) onDeleteVertex(vid watch_graph.VertexID) {
	c.onAction(&rpc.Action{
		Action: &rpc.Action_DeleteVertex_{
			DeleteVertex: &rpc.Action_DeleteVertex{
				Vertex: vid2actionVertex(vid),
			},
		},
	})
}

func (c *watchGraphConstructor) onSetArc(from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType], data watch_graph.ArcAttrs) {
	var arcData []byte
	if !data.IsZero() {
		var ok bool
		arcData, ok = c.toJSON(data)
		if !ok {
			return
		}
	}
	c.onAction(&rpc.Action{
		Action: &rpc.Action_SetArc_{
			SetArc: &rpc.Action_SetArc{
				Source:      vid2actionVertex(from),
				Destination: vid2actionVertex(to.To),
				Type:        to.ArcType.String(),
				Attributes:  arcData,
			},
		},
	})
}

func (c *watchGraphConstructor) onDeleteArc(from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType]) {
	c.onAction(&rpc.Action{
		Action: &rpc.Action_DeleteArc_{
			DeleteArc: &rpc.Action_DeleteArc{
				Source:      vid2actionVertex(from),
				Destination: vid2actionVertex(to.To),
				Type:        to.ArcType.String(),
			},
		},
	})
}

func vid2actionVertex(vid watch_graph.VertexID) *rpc.Action_Vertex {
	return &rpc.Action_Vertex{
		Group:     vid.GVR.Group,
		Version:   vid.GVR.Version,
		Resource:  vid.GVR.Resource,
		Namespace: vid.Namespace,
		Name:      vid.Name,
	}
}

func attributes(attrs []byte) fieldz.Field {
	if len(attrs) == 0 {
		return fieldz.Field{}
	}
	return fieldz.Field{Key: fieldz.AttributesFieldName, Value: string(attrs)}
}
