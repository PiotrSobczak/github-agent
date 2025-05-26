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
	namespaces                    Namespaces
	client                        dynamic.Interface
	onNsAdd, onNsDel, onFilterOut func(string)
	onError                       func(Error)
	onWarn                        func(Warning)
}

func (n *wgNamespaces) Run(ctx context.Context) {
	if n.namespaces.isFixedList() {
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
	for ns := range n.namespaces.Names {
		res, err := nsClient.Get(ctx, ns, metav1.GetOptions{})
		switch {
		case err == nil:
			n.maybeSendNs(ctx, sent, res)
		case k8errors.IsNotFound(err):
			n.maybeSendDeleteNs(sent, ns)
		default:
			n.onWarn(Warning{
				Type:    namespaceListFailedWarnType,
				Message: fmt.Sprintf("failed to get namespace %q: %v", ns, err),
				Attributes: map[string]any{
					"ns": ns,
				},
			})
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
				n.onError(Error{
					Message: fmt.Sprintf("unexpected object type: %T", obj),
					Code:    InternalError,
				})
				return
			}
			name := nsUnstr.GetName()
			n.maybeSendDeleteNs(sent, name)
		},
	})
	if err != nil { // cannot happen
		n.onError(Error{
			Message: fmt.Sprintf("nsInf.AddEventHandler: %v", err),
			Code:    InternalError,
		})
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
			n.onError(Error{
				Message: fmt.Sprintf("namespaces: object selector expression: %v", err),
				Code:    InvalidArgument,
			})
			return
		}
		selectedByExpression = bool(val.(types.Bool))
	}

	name := ns.GetName()

	if selectedByExpression {
		n.maybeSendAddNs(sent, name)
	} else {
		n.maybeSendDeleteNs(sent, name)
	}
}

func (n *wgNamespaces) maybeSendAddNs(sent sets.Set[string], name string) {
	if sent.Has(name) {
		return // we've sent this namespace already
	}
	sent.Insert(name)
	n.onNsAdd(name)
}

func (n *wgNamespaces) maybeSendDeleteNs(sent sets.Set[string], name string) {
	n.onFilterOut(name) // ensure we have it in the filtered out list
	if !sent.Has(name) {
		return // we never sent this namespace, no need to send del message
	}
	sent.Delete(name)
	n.onNsDel(name)
}
