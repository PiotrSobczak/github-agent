package watch_graph //nolint:stylecheck

import (
	"context"
	"fmt"

	"github.com/google/cel-go/common/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/util/workqueue"
)

type worker struct {
	graph     *ObjectGraph[VertexID, ArcType, VertexData, ArcData]
	workqueue workqueue.TypedRateLimitingInterface[VertexID]
	id2object func(VertexID) (*unstructured.Unstructured, *Error)
	gvr2info  func(schema.GroupVersionResource) gvrInfo
	gk2info   func(schema.GroupKind) gvrInfoLite // returns an empty struct if mapping was not found
	// isFilteredOutNamespace checks if a namespace was explicitly filtered out and will not be selected.
	isFilteredOutNamespace func(string) bool
	onError                func(Error)
	onWarning              func(Warning)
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
	if !add { // Delete
		g.graph.DeleteVertex(vid)
		return true, nil
	}
	// Add
	vx := wgObject2vertex{
		info: info,
	}
	vd, arcsGK, gWarns, gErr := vx.Get(obj)
	for _, gWarn := range gWarns {
		g.onWarning(gWarn)
	}
	if gErr != nil {
		return false, gErr
	}
	success, arcs := g.convertArcs(vid, arcsGK)
	g.graph.SetVertex(vid, vd, arcs)
	return success, nil
}

func (g *worker) convertArcs(vid VertexID, arcsGK arcSet[vertexGKID, ArcType, ArcData]) (bool, arcSet[VertexID, ArcType, ArcData]) {
	if len(arcsGK) == 0 { // really want to reduce allocations here - do not allocate empty maps.
		return true, nil
	}
	success := true
	arcs := make(arcSet[VertexID, ArcType, ArcData], len(arcsGK))
	for arc2id, data := range arcsGK {
		info := g.gk2info(arc2id.To.GK)
		var emptyInfo gvrInfoLite
		if info == emptyInfo {
			success = false
			msg := fmt.Sprintf("Unknown GK in a reference (gk=%s, name=%s)", arc2id.To.GK, arc2id.To.Name)
			g.onWarning(NewObjectProcessingWarning(vid.GVR, vid.Namespace, vid.Name, msg))
			continue // unknown GK, reschedule
		}
		if info.gvr.Version == "" {
			continue // ignoring this arc since that GR was not selected
		}
		ns := metav1.NamespaceNone
		if info.namespaced { // if it's a ref to a namespaced object
			if arc2id.To.NamespaceOverride != "" {
				ns = arc2id.To.NamespaceOverride
			} else {
				if vid.Namespace == "" { // this shouldn't happen, this is an assertion to catch bugs.
					// Regardless of the reason, we don't want to use an empty namespace for a namespaced object, so... let's have this assertion.
					msg := fmt.Sprintf("Cannot determine namespace for an object (gk=%s, name=%s) referenced from a cluster-scoped object", arc2id.To.GK, arc2id.To.Name)
					g.onWarning(NewObjectProcessingWarning(vid.GVR, vid.Namespace, vid.Name, msg))
					// We don't set success to false here because retrying wouldn't change anything. Just skip the arc.
					continue
				}
				ns = vid.Namespace // then use the namespace of the object (presume same namespace).
			}
			filteredOut := g.isFilteredOutNamespace(ns)
			if filteredOut {
				// The caller is not interested in this namespace, skip the arc.
				continue
			}
		}
		newArc2id := ArcToID[VertexID, ArcType]{
			To: VertexID{
				GVR:       info.gvr,
				Namespace: ns,
				Name:      arc2id.To.Name,
			},
			ArcType: arc2id.ArcType,
		}
		arcs[newArc2id] = data
	}
	return success, arcs
}
