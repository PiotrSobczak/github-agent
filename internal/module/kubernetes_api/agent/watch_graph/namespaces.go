package watch_graph //nolint:stylecheck

import (
	"context"
	"fmt"
	"time"

	"github.com/google/cel-go/common/types"
	k8errors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/tools/cache"
)

const (
	namespacePollPeriod = 10 * time.Second
)

var (
	nsGVR = schema.GroupVersionResource{
		Group:    "",
		Version:  "v1",
		Resource: "namespaces",
	}
)

type wgNamespaces struct {
	namespaces       Namespaces
	client           dynamic.Interface
	nsAddCh, nsDelCh chan<- string
	errCh            chan<- Error
	warnCh           chan<- Warning
}

func (n *wgNamespaces) Run(ctx context.Context) {
	if len(n.namespaces.Names) > 0 {
		n.pollNamespaces(ctx)
	} else {
		n.watchNamespaces(ctx)
	}
}

// pollNamespaces polls the specified namespaces.
// There is no watch for a single object, and we don't want to establish a cluster-wide namespace watch as that
// would require watch permissions on all namespaces.
func (n *wgNamespaces) pollNamespaces(ctx context.Context) {
	sent := make(sets.Set[string])
	n.doPollNamespaces(ctx, sent)
	t := time.NewTicker(namespacePollPeriod)
	defer t.Stop()
	done := ctx.Done()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			n.doPollNamespaces(ctx, sent)
		}
	}
}

func (n *wgNamespaces) doPollNamespaces(ctx context.Context, sent sets.Set[string]) {
	nsClient := n.client.Resource(nsGVR)
	for _, ns := range n.namespaces.Names {
		res, err := nsClient.Get(ctx, ns, metav1.GetOptions{})
		switch {
		case err == nil:
			n.maybeSendNs(ctx, sent, res)
		case k8errors.IsNotFound(err):
			n.maybeSendDeleteNs(ctx, sent, ns)
		default:
			gWarn := Warning{
				Type:    namespaceListFailedWarnType,
				Message: fmt.Sprintf("failed to get namespace %q: %v", ns, err),
				Attributes: map[string]any{
					"ns": ns,
				},
			}
			select {
			case <-ctx.Done():
				return
			case n.warnCh <- gWarn:
			}
		}
	}
}

func (n *wgNamespaces) watchNamespaces(ctx context.Context) {
	sent := make(sets.Set[string])
	done := ctx.Done()
	nsInf := newInformer(n.client, nsGVR, metav1.NamespaceNone, n.namespaces.LabelSelector, n.namespaces.FieldSelector) //nolint:contextcheck
	_, err := nsInf.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj any) {
			n.maybeSendNs(ctx, sent, obj.(*unstructured.Unstructured))
		},
		UpdateFunc: func(oldObj, newObj any) {
			n.maybeSendNs(ctx, sent, newObj.(*unstructured.Unstructured))
		},
		DeleteFunc: func(obj any) {
			var nsUnstr *unstructured.Unstructured
			switch ns := obj.(type) {
			case *unstructured.Unstructured:
				nsUnstr = ns
			case cache.DeletedFinalStateUnknown:
				nsUnstr = ns.Obj.(*unstructured.Unstructured)
			default:
				gErr := Error{
					Message: fmt.Sprintf("unexpected object type: %T", obj),
					Code:    InternalError,
				}
				select {
				case <-done:
				case n.errCh <- gErr:
				}
				return
			}
			name := nsUnstr.GetName()
			n.maybeSendDeleteNs(ctx, sent, name)
		},
	})
	if err != nil { // cannot happen
		gErr := Error{
			Message: fmt.Sprintf("nsInf.AddEventHandler: %v", err),
			Code:    InternalError,
		}
		select {
		case <-done:
		case n.errCh <- gErr:
		}
		return
	}
	//nsInf.HasSynced() // TODO handle stuck sync
	nsInf.Run(done)
}

func (n *wgNamespaces) maybeSendNs(ctx context.Context, sent sets.Set[string], ns *unstructured.Unstructured) {
	selectedByExpression := true // empty/missing expression matches everything
	if n.namespaces.ObjectSelectorExpression != nil {
		val, _, err := n.namespaces.ObjectSelectorExpression.ContextEval(ctx, objectToEvalVars(ns, nsGVR))
		if err != nil {
			gErr := Error{
				Message: fmt.Sprintf("namespaces: object selector expression: %v", err),
				Code:    InvalidArgument,
			}
			select {
			case <-ctx.Done():
			case n.errCh <- gErr:
			}
			return
		}
		selectedByExpression = bool(val.(types.Bool))
	}

	name := ns.GetName()
	has := sent.Has(name)
	var ch chan<- string

	switch {
	case selectedByExpression && !has: // want but don't have yet - add
		sent.Insert(name)
		ch = n.nsAddCh
	case !selectedByExpression && has: // don't want but have already - remove
		sent.Delete(name)
		ch = n.nsDelCh
	default:
		return
	}
	select {
	case <-ctx.Done():
	case ch <- name:
	}
}

func (n *wgNamespaces) maybeSendDeleteNs(ctx context.Context, sent sets.Set[string], name string) {
	if !sent.Has(name) {
		return // we never sent this namespace, no need to send del message
	}
	sent.Delete(name)
	select {
	case <-ctx.Done():
	case n.nsDelCh <- name:
	}
}
