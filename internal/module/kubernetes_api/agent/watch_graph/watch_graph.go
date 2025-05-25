package watch_graph //nolint:stylecheck

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/google/cel-go/cel"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/fieldz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/logz"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/util/jsonpath"
	"k8s.io/client-go/util/workqueue"
)

type ArcType byte

const (
	ownerReferenceArcType ArcType = iota
	labelSelectorArcType
	referenceArcType
	transitiveReferenceArcType
	viaReferenceArcType
)

func (at ArcType) String() string {
	switch at {
	case ownerReferenceArcType:
		return "or"
	case labelSelectorArcType:
		return "ls"
	case referenceArcType:
		return "r"
	case transitiveReferenceArcType:
		return "tr"
	case viaReferenceArcType:
		return "via"
	default:
		return "unknown"
	}
}

type gvrInfoLite struct {
	gvr        schema.GroupVersionResource
	namespaced bool
}

type gvrInfo struct {
	gvr        schema.GroupVersionResource
	object     QueryIncludeObject
	namespaced bool
}

type gvrInfos struct {
	infos map[schema.GroupVersionResource]gvrInfo
	// Our little simple replacement for the rest mapper.
	// It contains all mappings that we got from discovery, not only those selected by the queries.
	// Version selected by queries is preferred to other versions of the same group+resource.
	// If no version was selected, the server-preferred version is used.
	gk2info map[schema.GroupKind]gvrInfoLite

	// Is discovery info partial or complete.
	// Partial info may not contain all GVRs because e.g. one of the configured aggregated API servers is offline
	// and hence discovery info for the types it exposes is unavailable at the moment.
	// See https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/apiserver-aggregation/.
	isPartial bool
}

// QueryIncludeObject holds config for object filtering.
type QueryIncludeObject struct {
	LabelSelector            string
	FieldSelector            string
	ObjectSelectorExpression cel.Program        // can be nil
	JSONPath                 *jsonpath.JSONPath // can be nil
}

type QueryInclude struct {
	ResourceSelectorExpression cel.Program // never nil

	Object QueryIncludeObject
}

type QueryExclude struct {
	ResourceSelectorExpression cel.Program // never nil
}

type Namespaces struct {
	Names                    sets.Set[string]
	LabelSelector            string
	FieldSelector            string
	ObjectSelectorExpression cel.Program // can be nil
}

// All checks if all namespaces should be watched.
func (n *Namespaces) All() bool {
	return n.Names.Len() == 0 && n.LabelSelector == "" && n.ObjectSelectorExpression == nil
}

func (n *Namespaces) isFixedList() bool {
	return n.Names.Len() > 0
}

type selectedGVR struct {
	inf  cache.SharedIndexInformer
	stop context.CancelFunc
	wait func()
}

type VertexID struct {
	GVR       schema.GroupVersionResource
	Namespace string
	Name      string
}

type VertexData struct {
	Object   []byte
	JSONPath []byte
}

type ArcData []byte

type Opts struct {
	Log         *slog.Logger
	Queries     []any // Elements are QueryInclude or QueryExclude
	Namespaces  Namespaces
	Roots       *rpc.Roots // can be nil
	RPCAPI      modshared.RPCAPI
	DiscoClient discovery.AggregatedDiscoveryInterface
	Client      dynamic.Interface
	OnWarning   func(Warning)
	Graph       *ObjectGraph[VertexID, ArcType, VertexData, ArcData]
}

type WatchGraph struct {
	opts      Opts
	allNS     bool
	workqueue workqueue.TypedRateLimitingInterface[VertexID]
	wg        wait.Group

	// Fields below are mutable but are only accessed from the Run goroutine.

	selectedNS sets.Set[string]

	// Fields below are protected with the mutex.

	mu            sync.Mutex
	filteredOutNs sets.Set[string]
	selectedGVRs  map[schema.GroupVersionResource]map[string]selectedGVR // GVR -> namespace -> data
	gvrInfos      gvrInfos
}

func New(opts Opts) *WatchGraph {
	return &WatchGraph{
		opts:  opts,
		allNS: opts.Namespaces.All(),
		workqueue: workqueue.NewTypedRateLimitingQueueWithConfig(
			workqueue.DefaultTypedControllerRateLimiter[VertexID](),
			workqueue.TypedRateLimitingQueueConfig[VertexID]{
				Name: "WatchGraph",
			},
		),
		selectedNS:    sets.Set[string]{},
		filteredOutNs: sets.Set[string]{},
		selectedGVRs:  map[schema.GroupVersionResource]map[string]selectedGVR{},
	}
}

func (g *WatchGraph) Run(ctx context.Context) *Error {
	defer g.wg.Wait()
	defer g.workqueue.ShutDownWithDrain()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := ctx.Done()
	var nsAddCh chan string
	var nsDelCh chan string
	errCh := make(chan Error) // fatal errors
	gvrCh := make(chan gvrInfos)
	onError := func(err Error) {
		select {
		case <-done:
		case errCh <- err:
		}
	}
	onWarn := func(warn Warning) {
		g.opts.RPCAPI.HandleProcessingError(g.opts.Log, "Graph API warning", errors.New(warn.Message),
			fieldz.Attributes(warn.Attributes))
		g.opts.OnWarning(warn)
	}
	isFilteredOutNamespace := func(ns string) bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.filteredOutNs.Has(ns)
	}
	if !g.allNS {
		nsAddCh = make(chan string)
		nsDelCh = make(chan string)
		wgn := wgNamespaces{
			namespaces: g.opts.Namespaces,
			client:     g.opts.Client,
			onNsAdd: func(ns string) {
				g.mu.Lock()
				g.filteredOutNs.Delete(ns)
				g.mu.Unlock()
				select {
				case <-done:
				case nsAddCh <- ns:
				}
			},
			onNsDel: func(ns string) {
				select {
				case <-done:
				case nsDelCh <- ns:
				}
			},
			onFilterOut: func(ns string) {
				g.mu.Lock()
				defer g.mu.Unlock()
				g.filteredOutNs.Insert(ns)
			},
			onError: onError,
			onWarn:  onWarn,
		}
		g.wg.StartWithContext(ctx, wgn.Run)
		if g.opts.Namespaces.isFixedList() { // do we have an explicit list?
			isFilteredOutNamespaceCheckSet := isFilteredOutNamespace
			isFilteredOutNamespace = func(ns string) bool {
				if !g.opts.Namespaces.Names.Has(ns) { // Not in the select list
					return true
				}
				return isFilteredOutNamespaceCheckSet(ns)
			}
		}
	}

	g.wg.Start(func() {
		d := wgDiscovery{
			log:         g.opts.Log,
			queries:     g.opts.Queries,
			discoClient: g.opts.DiscoClient,
			onDiscovery: func(infos gvrInfos) {
				select {
				case <-done:
				case gvrCh <- infos:
				}
			},
			onError: onError,
			onWarn:  onWarn,
		}
		d.Run(ctx)
	})

	w := worker{
		graph:                  g.opts.Graph,
		workqueue:              g.workqueue,
		id2object:              g.id2object,
		gvr2info:               g.gvr2info,
		gk2info:                g.gk2info,
		isFilteredOutNamespace: isFilteredOutNamespace,
		onError:                onError,
		onWarning:              onWarn,
	}

	initialDiscoveryDone := false
	for {
		select {
		case <-done:
			return nil
		case ns := <-nsAddCh:
			g.handleNamespaceAdd(ctx, ns)
		case ns := <-nsDelCh:
			g.handleNamespaceDel(ns)
		case gvr := <-gvrCh:
			g.handleGVRUpdate(ctx, gvr)
			if !initialDiscoveryDone {
				initialDiscoveryDone = true
				g.wg.StartWithContext(ctx, w.run) // start worker after we've got discovery info the first time
			}
		case err := <-errCh:
			return &err
		}
	}
}

func (g *WatchGraph) id2object(vid VertexID) (*unstructured.Unstructured, *Error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	nsToLookup := metav1.NamespaceAll
	if vid.Namespace != "" && !g.allNS { // it's a namespaced object and we are not watching all namespaces
		nsToLookup = vid.Namespace
	}
	s, ok := g.selectedGVRs[vid.GVR][nsToLookup]
	if !ok {
		return nil, nil
	}
	// Informers use cache.DeletionHandlingMetaNamespaceKeyFunc which uses cache.ObjectName{}.String() to construct
	// key. So we do the same here.
	on := cache.ObjectName{
		Namespace: vid.Namespace,
		Name:      vid.Name,
	}
	key := on.String()
	obj, exists, err := s.inf.GetStore().GetByKey(key)
	if err != nil {
		return nil, &Error{
			Message: fmt.Sprintf("error getting object by key %s from informer: %v", key, err),
			Code:    InternalError,
		}
	}
	if !exists {
		return nil, nil
	}
	return obj.(*unstructured.Unstructured), nil
}

// gvr2info returns an empty object if info was not found.
func (g *WatchGraph) gvr2info(gvr schema.GroupVersionResource) gvrInfo {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.gvrInfos.infos[gvr]
}

// gk2info returns an empty object if info was not found.
func (g *WatchGraph) gk2info(gk schema.GroupKind) gvrInfoLite {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.gvrInfos.gk2info[gk]
}

func (g *WatchGraph) handleGVRUpdate(ctx context.Context, infos gvrInfos) {
	toStop := g.selectedGVRs
	func() {
		g.mu.Lock()
		defer g.mu.Unlock()

		// Start/stop informers as necessary.
		newSelectedGVRs := make(map[schema.GroupVersionResource]map[string]selectedGVR, len(infos.infos))
		for gvr, info := range infos.infos {
			existingData, ok := toStop[gvr]
			if ok { // no changes, keep everything as-is, just move
				newSelectedGVRs[gvr] = existingData
				delete(toStop, gvr) // remove from current set
			} else { // new GVR! Need to start informers for all/selected namespaces.
				if !info.namespaced || g.allNS {
					newSelectedGVRs[gvr] = map[string]selectedGVR{
						metav1.NamespaceAll: g.startInformerForNamespacedGVR(ctx, info, metav1.NamespaceAll),
					}
				} else {
					newSelectedGVRs[gvr] = make(map[string]selectedGVR, g.selectedNS.Len())
					for ns := range g.selectedNS {
						newSelectedGVRs[gvr][ns] = g.startInformerForNamespacedGVR(ctx, info, ns)
					}
				}
			}
		}
		g.gvrInfos = infos
		g.selectedGVRs = newSelectedGVRs
	}()
	var waits []func()
	for _, ns2data := range toStop {
		for _, data := range ns2data {
			data.stop()
			waits = append(waits, data.wait)
		}
	}
	for _, w := range waits {
		w()
	}
}

func (g *WatchGraph) startInformerForNamespacedGVR(ctx context.Context, info gvrInfo, ns string) selectedGVR {
	infCtx, infCancel := context.WithCancel(ctx)
	nsInf := newInformer(g.opts.Client, info.gvr, ns, info.object.LabelSelector, info.object.FieldSelector) //nolint:contextcheck
	_, err := nsInf.AddEventHandler(&resourceEventHandler{
		workqueue: g.workqueue,
		gvr:       info.gvr,
	})
	if err != nil { // cannot happen
		panic(err)
	}
	//nsInf.HasSynced() // TODO handle stuck sync
	var waitWg sync.WaitGroup
	waitWg.Add(1)
	g.wg.Start(func() {
		defer waitWg.Done()
		nsInf.Run(infCtx.Done())
	})
	return selectedGVR{
		inf:  nsInf,
		stop: infCancel,
		wait: waitWg.Wait,
	}
}

func (g *WatchGraph) handleNamespaceAdd(ctx context.Context, ns string) {
	g.opts.Log.Debug("Watch namespace", logz.K8sObjectName(ns))
	g.selectedNS[ns] = struct{}{}

	for _, info := range g.gvrInfos.infos {
		if !info.namespaced {
			continue
		}
		g.selectedGVRs[info.gvr][ns] = g.startInformerForNamespacedGVR(ctx, info, ns)
	}
}

func (g *WatchGraph) handleNamespaceDel(ns string) {
	if _, ok := g.selectedNS[ns]; !ok {
		// we are either:
		// - watching all namespaces, so no per-namespace informers.
		// - not watching the namespace being deleted.
		return
	}
	g.opts.Log.Debug("Unwatch namespace", logz.K8sObjectName(ns))
	delete(g.selectedNS, ns)

	waits := make([]func(), 0, len(g.selectedGVRs))
	for _, ns2data := range g.selectedGVRs {
		data, ok := ns2data[ns]
		if !ok { // This must be a cluster-scoped resource
			continue
		}
		delete(ns2data, ns)
		data.stop()
		waits = append(waits, data.wait)
	}
	for _, w := range waits {
		w()
	}
}

func newInformer(client dynamic.Interface, gvr schema.GroupVersionResource, namespace, labelSelector, fieldSelector string) cache.SharedIndexInformer {
	nsClient := client.Resource(gvr).Namespace(namespace)
	return cache.NewSharedIndexInformerWithOptions(
		&cache.ListWatch{
			ListFunc: func(opts metav1.ListOptions) (runtime.Object, error) {
				opts.LabelSelector = labelSelector
				opts.FieldSelector = fieldSelector
				return nsClient.List(context.Background(), opts) // Do not use ctx here
			},
			WatchFunc: func(opts metav1.ListOptions) (watch.Interface, error) {
				opts.LabelSelector = labelSelector
				opts.FieldSelector = fieldSelector
				return nsClient.Watch(context.Background(), opts) // Do not use ctx - watch will be closed via Close()
			},
		},
		&unstructured.Unstructured{},
		cache.SharedIndexInformerOptions{
			ObjectDescription: gvr.String(),
		},
	)
}

func objectToEvalVars(obj *unstructured.Unstructured, gvr schema.GroupVersionResource) map[string]any {
	return map[string]any{
		"obj":         obj.Object,
		"group":       gvr.Group,
		"version":     gvr.Version,
		"resource":    gvr.Resource,
		"namespace":   obj.GetNamespace(),
		"name":        obj.GetName(),
		"labels":      obj.GetLabels(),
		"annotations": obj.GetAnnotations(),
	}
}
