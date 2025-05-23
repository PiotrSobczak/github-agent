package watch_graph //nolint:stylecheck

import (
	"context"
	"fmt"

	"github.com/google/cel-go/common/types"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/util/workqueue"
)

type worker struct {
	graph     *ObjectGraph[VertexID, ArcType, VertexData, ArcData]
	workqueue workqueue.TypedRateLimitingInterface[VertexID]
	id2object func(VertexID) (*unstructured.Unstructured, *Error)
	gvr2info  func(schema.GroupVersionResource) gvrInfo
	gk2info   func(schema.GroupKind) gvrInfoLite
	onError   func(Error)
	onWarning func(Warning)
}

func (g *worker) run(ctx context.Context) {
	for g.processNextItemInWorkqueue(ctx) {
	}
}

// processNextItem processes the next item in the work queue.
// It returns false when the work queue was shutdown otherwise true (even for errors so that the loop continues)
func (g *worker) processNextItemInWorkqueue(ctx context.Context) bool {
	// get next item to process
	key, shutdown := g.workqueue.Get()
	if shutdown {
		return false
	}

	g.processItemInWorkqueue(ctx, key)
	return true
}

func (g *worker) processItemInWorkqueue(ctx context.Context, key VertexID) {
	defer g.workqueue.Done(key)

	success, err := g.processObject(ctx, key)
	if err != nil {
		g.workqueue.Forget(key)
		g.onError(*err)
		return
	}
	if success {
		g.workqueue.Forget(key)
	} else {
		// put back into work queue to handle transient errors
		g.workqueue.AddRateLimited(key)
	}
}

func (g *worker) processObject(ctx context.Context, vid VertexID) (bool /*success*/, *Error) {
	obj, err := g.id2object(vid)
	if err != nil {
		return false, err
	}
	if obj == nil {
		g.graph.DeleteVertex(vid)
		return true, nil
	}
	info := g.gvr2info(vid.GVR)
	var emptyInfo gvrInfo
	if info == emptyInfo {
		g.graph.DeleteVertex(vid)
		// This shouldn't happen normally. Maybe we have outdated discovery info?
		g.onWarning(NewObjectProcessingWarning(vid.GVR, vid.Namespace, vid.Name, "Unknown GVR for an existing object"))
		// Reschedule since it's an unknown resource that might be known at some point.
		return false, nil
	}
	add := true
	if info.object.ObjectSelectorExpression != nil {
		val, _, err := info.object.ObjectSelectorExpression.ContextEval(ctx, objectToEvalVars(obj, vid.GVR))
		if err != nil {
			return false, &Error{
				Message: fmt.Sprintf("query.include: object selector expression failed for %s %s/%s: %v", vid.GVR, vid.Namespace, vid.Name, err),
				Code:    InvalidArgument,
			}
		}
		add = bool(val.(types.Bool))
	}
	if add {
		vx := wgObject2vertex{
			info:    info,
			gk2info: g.gk2info,
		}
		vd, arcs, gWarns, gErr := vx.Get(obj)
		for _, gWarn := range gWarns {
			g.onWarning(gWarn)
		}
		if gErr != nil {
			return false, gErr
		}
		g.graph.SetVertex(vid, vd, arcs)
	} else {
		g.graph.DeleteVertex(vid)
	}
	return true, nil
}
