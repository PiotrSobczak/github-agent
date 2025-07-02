package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/google/cel-go/cel"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modshared"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/logz"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/util/jsonpath"
)

const (
	maxBatchSize = 128
)

func (s *server) WatchGraph(req *rpc.WatchGraphRequest, srv grpc.ServerStreamingServer[rpc.WatchGraphResponse]) error {
	actionCh := make(chan *rpc.Action, maxBatchSize)
	warnCh := make(chan *rpc.Warning, maxBatchSize)
	errCh := make(chan *watch_graph.Error)
	ctx := srv.Context()
	done := ctx.Done()

	g, err := s.watchGraphConstruct(ctx, req,
		func(action *rpc.Action) {
			select {
			case <-done:
			case actionCh <- action:
			}
		},
		func(warn *rpc.Warning) {
			select {
			case <-done:
			case warnCh <- warn:
			}
		},
	)
	if err != nil {
		rpcapi := modshared.RPCAPIFromContext(ctx)
		rpcapi.Log().Error("Watch graph call failed", logz.Error(err))
		return err
	}

	var wg wait.Group
	defer wg.Wait()
	wg.Start(func() {
		runErr := g.Run(ctx)
		if runErr != nil {
			select {
			case <-done:
			case errCh <- runErr:
			}
		}
	})

	return s.watchGraphStreamResponse(ctx, actionCh, warnCh, errCh, srv)
}

// watchGraphConstruct returns gRPC-status-compatible error.
func (s *server) watchGraphConstruct(ctx context.Context, req *rpc.WatchGraphRequest,
	onAction func(*rpc.Action), onWarn func(*rpc.Warning)) (*watch_graph.WatchGraph, error) {

	queries, err := s.watchGraphConstructQueries(req.Queries)
	if err != nil {
		return nil, err
	}
	ns, err := s.watchGraphConstructNamespaces(req.Namespaces)
	if err != nil {
		return nil, err
	}
	restConfig, err := s.watchGraphConstructRESTConfig(req.ImpConfig)
	if err != nil {
		return nil, err
	}
	client, err := dynamic.NewForConfig(restConfig)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "RESTClientFor(): %v", err)
	}
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(restConfig)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "NewDiscoveryClientForConfig(): %v", err)
	}

	rpcapi := modshared.RPCAPIFromContext(ctx)
	log := rpcapi.Log()

	toJSON := func(v any) ([]byte, bool) {
		data, errMarshal := json.Marshal(v)
		if errMarshal != nil {
			rpcapi.HandleProcessingError(log, "JSON marshal error", errMarshal)
			onWarn(&rpc.Warning{
				Type:    watch_graph.InternalErrorWarnType,
				Message: fmt.Sprintf("JSON marshal error: %v", errMarshal),
			})
			return nil, false
		}
		return data, true
	}

	return watch_graph.New(watch_graph.Opts{
		Log:         log,
		Queries:     queries,
		Namespaces:  ns,
		Roots:       req.Roots,
		RPCAPI:      rpcapi,
		DiscoClient: discoveryClient,
		Client:      client,
		OnWarning: func(w watch_graph.Warning) {
			var attrs []byte
			if len(w.Attributes) > 0 {
				attrs, _ = toJSON(w.Attributes) // continue on error anyway
			}
			onWarn(&rpc.Warning{
				Type:       w.Type,
				Message:    w.Message,
				Attributes: attrs,
			})
		},
		Graph: watch_graph.NewObjectGraph(watch_graph.ObjectGraphOpts[watch_graph.VertexID, watch_graph.ArcType, watch_graph.VertexData, watch_graph.ArcAttrs]{
			IsVertexDataEqual: func(a, b watch_graph.VertexData) bool {
				return bytes.Equal(a.Object, b.Object) && bytes.Equal(a.JSONPath, b.JSONPath)
			},
			IsArcDataEqual: func(a, b watch_graph.ArcAttrs) bool {
				return a == b
			},
			OnSetVertex: func(vid watch_graph.VertexID, vd watch_graph.VertexData) {
				onAction(&rpc.Action{
					Action: &rpc.Action_SetVertex_{
						SetVertex: &rpc.Action_SetVertex{
							Vertex:   vid2actionVertex(vid),
							Object:   vd.Object,
							JsonPath: vd.JSONPath,
						},
					},
				})
			},
			OnDeleteVertex: func(vid watch_graph.VertexID) {
				onAction(&rpc.Action{
					Action: &rpc.Action_DeleteVertex_{
						DeleteVertex: &rpc.Action_DeleteVertex{
							Vertex: vid2actionVertex(vid),
						},
					},
				})
			},
			OnSetArc: func(from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType], data watch_graph.ArcAttrs) {
				var arcData []byte
				if !data.IsZero() {
					var ok bool
					arcData, ok = toJSON(data)
					if !ok {
						return
					}
				}
				onAction(&rpc.Action{
					Action: &rpc.Action_SetArc_{
						SetArc: &rpc.Action_SetArc{
							Source:      vid2actionVertex(from),
							Destination: vid2actionVertex(to.To),
							Type:        to.ArcType.String(),
							Attributes:  arcData,
						},
					},
				})
			},
			OnDeleteArc: func(from watch_graph.VertexID, to watch_graph.ArcToID[watch_graph.VertexID, watch_graph.ArcType]) {
				onAction(&rpc.Action{
					Action: &rpc.Action_DeleteArc_{
						DeleteArc: &rpc.Action_DeleteArc{
							Source:      vid2actionVertex(from),
							Destination: vid2actionVertex(to.To),
							Type:        to.ArcType.String(),
						},
					},
				})
			},
		}),
	}), nil
}

// watchGraphConstructRESTConfig returns gRPC-status-compatible error.
func (s *server) watchGraphConstructRESTConfig(impConfig *kubernetes_api.ImpersonationConfig) (*rest.Config, error) {
	restConfig := s.restConfig
	restImp := !isEmptyImpersonationConfig(restConfig.Impersonate)
	cfgImp := !impConfig.IsEmpty()
	switch {
	case !restImp && !cfgImp:
		// No impersonation
	case restImp && !cfgImp:
		// Impersonation is configured in the rest config
	case !restImp && cfgImp:
		// Impersonation is configured in the agent config
		restConfig = rest.CopyConfig(restConfig) // copy to avoid mutating a shared config object
		restConfig.Impersonate.UserName = impConfig.Username
		restConfig.Impersonate.UID = impConfig.Uid
		restConfig.Impersonate.Groups = impConfig.Groups
		restConfig.Impersonate.Extra = impConfig.GetExtraAsMap()
	default:
		// Nested impersonation support https://gitlab.com/gitlab-org/gitlab/-/issues/338664
		return nil, status.Error(codes.FailedPrecondition, "Nested impersonation is not supported - agent is already configured to impersonate an identity")
	}
	return restConfig, nil
}

// watchGraphConstructQueries returns gRPC-status-compatible error.
func (s *server) watchGraphConstructQueries(queries []*rpc.Query) ([]any, error) {
	res := make([]any, 0, len(queries))
	for queryPos, query := range queries {
		add, err := s.watchGraphConstructQuery(query)
		if err != nil {
			return nil, grpctool.AugmentErrorMessage(codes.InvalidArgument, fmt.Sprintf("queries[%d]", queryPos), err)
		}
		res = append(res, add)
	}
	return res, nil
}

func (s *server) watchGraphConstructQuery(query *rpc.Query) (any, error) {
	switch q := query.Query.(type) {
	case *rpc.Query_Include_:
		resourceSelectorProg, err := watchGraphPrepareCELProgram(s.resEnv, q.Include.ResourceSelectorExpression)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "resource selector expression: %v", err)
		}
		object := q.Include.GetObject()                                                                          // nil-safe
		objSelectorProg, err := watchGraphMaybePrepareCELProgram(s.objEnv, object.GetObjectSelectorExpression()) // nil-safe
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "object selector expression: %v", err)
		}
		jsonPathStr := object.GetJsonPath() // nil-safe
		var jsonPathParser *jsonpath.JSONPath
		if jsonPathStr != "" {
			jsonPathParser = jsonpath.New("")
			err = jsonPathParser.Parse("{" + jsonPathStr + "}")
			if err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "JSON path: %v", err)
			}
		}
		return watch_graph.QueryInclude{
			ResourceSelectorExpression: resourceSelectorProg,
			Object: watch_graph.QueryIncludeObject{
				LabelSelector:            object.GetLabelSelector(), // nil-safe
				FieldSelector:            object.GetFieldSelector(), // nil-safe
				ObjectSelectorExpression: objSelectorProg,
				JSONPath:                 jsonPathParser,
			},
		}, nil
	case *rpc.Query_Exclude_:
		resourceSelectorProg, err := watchGraphPrepareCELProgram(s.resEnv, q.Exclude.ResourceSelectorExpression)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "resource selector expression: %v", err)
		}
		return watch_graph.QueryExclude{
			ResourceSelectorExpression: resourceSelectorProg,
		}, nil
	default:
		// Should never happen
		return nil, status.Errorf(codes.Internal, "unexpected query type: %T", query.Query)
	}
}

// watchGraphConstructNamespaces returns gRPC-status-compatible error.
func (s *server) watchGraphConstructNamespaces(rns *rpc.Namespaces) (watch_graph.Namespaces, error) {
	if rns == nil {
		return watch_graph.Namespaces{}, nil
	}
	program, err := watchGraphMaybePrepareCELProgram(s.objEnv, rns.ObjectSelectorExpression)
	if err != nil {
		return watch_graph.Namespaces{}, status.Errorf(codes.InvalidArgument, "namespaces object selector expression: %v", err)
	}

	return watch_graph.Namespaces{
		Names:                    sets.New(rns.Names...),
		LabelSelector:            rns.LabelSelector,
		FieldSelector:            rns.FieldSelector,
		ObjectSelectorExpression: program,
	}, nil
}

func (s *server) watchGraphStreamResponse(ctx context.Context, actionCh <-chan *rpc.Action, warnCh <-chan *rpc.Warning,
	errCh <-chan *watch_graph.Error, srv grpc.ServerStreamingServer[rpc.WatchGraphResponse]) error {
	resp := &rpc.WatchGraphResponse{}
	done := ctx.Done()
	for {
		select { // get the first thing to send
		case <-done:
			return nil
		case err := <-errCh:
			return graphError2grpcError(err)
		case action := <-actionCh:
			resp.Actions = append(resp.Actions, action)
		case err := <-warnCh:
			resp.Warnings = append(resp.Warnings, err)
		}
		shouldRunGosched := true
		// Try to get more things to send - batch send.
	batch:
		for len(resp.Actions)+len(resp.Warnings) < maxBatchSize {
			select {
			case <-done:
				// The client doesn't care about the buffered actions/warnings, they can be safely discarded.
				return nil
			case err := <-errCh:
				return graphError2grpcError(err)
			case action := <-actionCh:
				resp.Actions = append(resp.Actions, action)
				shouldRunGosched = true
			case warn := <-warnCh:
				resp.Warnings = append(resp.Warnings, warn)
				shouldRunGosched = true
			default:
				if shouldRunGosched {
					shouldRunGosched = false
					runtime.Gosched() // let the producer put more things into the channels to increase batch size
					continue
				}
				break batch
			}
		}
		err := srv.Send(resp)
		if err != nil {
			return err
		}
		clear(resp.Actions) // remove object references to help GC
		clear(resp.Warnings)
		resp.Actions = resp.Actions[:0] // start from the beginning
		resp.Warnings = resp.Warnings[:0]
	}
}

func graphError2grpcError(err *watch_graph.Error) error {
	var code codes.Code
	switch err.Code {
	case watch_graph.InvalidArgument:
		code = codes.InvalidArgument
	case watch_graph.Unavailable:
		code = codes.Unavailable
	case watch_graph.InternalError:
		code = codes.Internal
	default:
		code = codes.Unknown
	}
	return status.Error(code, err.Message)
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

func watchGraphMaybePrepareCELProgram(env *cel.Env, celExpr string) (cel.Program, error) {
	if celExpr == "" {
		return nil, nil
	}
	return watchGraphPrepareCELProgram(env, celExpr)
}

func watchGraphPrepareCELProgram(env *cel.Env, celExpr string) (cel.Program, error) {
	return cel2program(env, celExpr, cel.BoolType)
}

func cel2program(env *cel.Env, celExpr string, expectedOutput *cel.Type) (cel.Program, error) {
	ast, iss := env.Parse(celExpr)
	err := iss.Err()
	if err != nil {
		return nil, err
	}
	checkedAST, iss := env.Check(ast)
	err = iss.Err()
	if err != nil {
		return nil, err
	}
	outputType := checkedAST.OutputType()
	if outputType != expectedOutput {
		return nil, fmt.Errorf("expected %q got %s", expectedOutput, outputType)
	}
	return env.Program(
		checkedAST,
		cel.InterruptCheckFrequency(100),
		cel.EvalOptions(cel.OptOptimize),
	)
}
