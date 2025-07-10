package agent

import (
	"log/slog"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
)

// inspector is just an alias to shorten the type name without introducing a new type (so that it matches the GraphInspector interface).
type inspector = watch_graph.GraphInspector[watch_graph.VertexID, watch_graph.ArcType, watch_graph.ArcAttrs]

type watchGraphActionEmittingObserver struct {
	log      *slog.Logger
	rpcAPI   modshared.RPCAPI
	onAction func(*rpc.Action)
	toJSON   func(any) ([]byte, bool)
}

func (o *watchGraphActionEmittingObserver) OnSetVertex(insp inspector, vid watch_graph.VertexID, vd watch_graph.VertexData) {
	var objData, jsonPathData []byte
	var ok bool
	switch {
	case len(vd.Object) > 0:
		objData, ok = o.toJSON(vd.Object)
		if !ok {
			return
		}
	case len(vd.JSONPath) > 0:
		jsonPathData, ok = o.toJSON(vd.JSONPath)
		if !ok {
			return
		}
	}
	o.onAction(&rpc.Action{
		Action: &rpc.Action_SetVertex_{
			SetVertex: &rpc.Action_SetVertex{
				Vertex:   vid2actionVertex(vid),
				Object:   objData,
				JsonPath: jsonPathData,
			},
		},
	})
}

func (o *watchGraphActionEmittingObserver) OnDeleteVertex(insp inspector, vid watch_graph.VertexID) {
	o.onAction(&rpc.Action{
		Action: &rpc.Action_DeleteVertex_{
			DeleteVertex: &rpc.Action_DeleteVertex{
				Vertex: vid2actionVertex(vid),
			},
		},
	})
}

func (o *watchGraphActionEmittingObserver) OnSetArc(insp inspector, from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType], data watch_graph.ArcAttrs) {
	var arcData []byte
	if !data.IsZero() {
		var ok bool
		arcData, ok = o.toJSON(data)
		if !ok {
			return
		}
	}
	o.onAction(&rpc.Action{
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

func (o *watchGraphActionEmittingObserver) OnDeleteArc(insp inspector, from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType]) {
	o.onAction(&rpc.Action{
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
