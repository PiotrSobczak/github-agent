package tunserver

import (
	"context"
	"strconv"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/tool/retry"
	otelmetric "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	// routingHopPrefix is a metadata key prefix that is used for metadata keys that should be consumed by
	// the gateway kas instances and not passed along to agentk.
	routingHopPrefix = "kas-hop-"
	// RoutingAgentIDMetadataKey is used to pass destination agent id in request metadata
	// from the routing kas instance, that is handling the incoming request, to the gateway kas instance,
	// that is forwarding the request to an agentk.
	RoutingAgentIDMetadataKey = routingHopPrefix + "routing-agent-id"

	routingDurationMetricName = "tunnel_routing_duration"
	routingTimeoutMetricName  = "tunnel_routing_timeout_total"

	routerTracerName = "tunnel-router"
)

type FindHandle interface {
	// Get finds a tunnel to an agentk.
	// It waits for a matching tunnel to proxy a connection through. When a matching tunnel is found, it is returned.
	// It returns gRPC status errors only, ready to return from RPC handler.
	Get(ctx context.Context) (Tunnel, error)
	// Done must be called to free resources of this FindHandle instance.
	// ctx is used for tracing only.
	Done(ctx context.Context)
}

type TunnelFinder interface {
	// FindTunnel starts searching for a tunnel to a matching agentk.
	// Found tunnel is:
	// - to an agent with provided id.
	// - supports handling provided gRPC service and method.
	// Tunnel found boolean indicates whether a suitable tunnel is immediately available from the
	// returned FindHandle object.
	FindTunnel(ctx context.Context, agentId int64, service, method string) (bool, FindHandle)
}

// PollGatewayURLsCallback is called periodically with found kas URLs for a particular agent id.
type PollGatewayURLsCallback func(kasUrls []string)

type PollingGatewayURLQuerier interface {
	PollGatewayURLs(ctx context.Context, agentId int64, cb PollGatewayURLsCallback)
	CachedGatewayURLs(agentId int64) []string
}

// Router routes traffic from kas to another kas to agentk.
// routing kas -> gateway kas -> agentk
type Router struct {
	kasPool          grpctool.PoolInterface
	gatewayQuerier   PollingGatewayURLQuerier
	tunnelFinder     TunnelFinder
	ownPrivateApiUrl string
	pollConfig       retry.PollConfigFactory
	// internalServer is the internal gRPC server for use inside of kas.
	// Request handlers can obtain the per-request logger using grpctool.LoggerFromContext(requestContext).
	internalServer grpc.ServiceRegistrar
	// privateApiServer is the gRPC server that other kas instances can talk to.
	// Request handlers can obtain the per-request logger using grpctool.LoggerFromContext(requestContext).
	privateApiServer  grpc.ServiceRegistrar
	tracer            trace.Tracer
	routingDuration   otelmetric.Float64Histogram
	routingTimeout    otelmetric.Int64Counter
	tunnelFindTimeout time.Duration
	tryNewKasInterval time.Duration
}

func NewRouter(kasPool grpctool.PoolInterface, gatewayQuerier PollingGatewayURLQuerier, tunnelFinder TunnelFinder, ownPrivateApiUrl string,
	internalServer, privateApiServer grpc.ServiceRegistrar, pollConfig retry.PollConfigFactory,
	tunnelFindTimeout, tryNewKasInterval time.Duration,
	tp trace.TracerProvider, dm otelmetric.Meter) (*Router, error) {
	routingDuration, timeoutCounter, err := constructKasRoutingMetrics(dm)
	if err != nil {
		return nil, err
	}
	return &Router{
		kasPool:           kasPool,
		gatewayQuerier:    gatewayQuerier,
		tunnelFinder:      tunnelFinder,
		ownPrivateApiUrl:  ownPrivateApiUrl,
		pollConfig:        pollConfig,
		internalServer:    internalServer,
		privateApiServer:  privateApiServer,
		tracer:            tp.Tracer(routerTracerName),
		routingDuration:   routingDuration,
		routingTimeout:    timeoutCounter,
		tunnelFindTimeout: tunnelFindTimeout,
		tryNewKasInterval: tryNewKasInterval,
	}, nil
}

func constructKasRoutingMetrics(dm otelmetric.Meter) (otelmetric.Float64Histogram, otelmetric.Int64Counter, error) {
	hist, err := dm.Float64Histogram(
		routingDurationMetricName,
		otelmetric.WithUnit("s"),
		otelmetric.WithDescription("The time it takes the tunnel router to find a suitable tunnel in seconds"),
		otelmetric.WithExplicitBucketBoundaries(0.001, 0.004, 0.016, 0.064, 0.256, 1.024, 4.096, 16.384),
	)
	if err != nil {
		return nil, nil, err
	}
	timeoutCounter, err := dm.Int64Counter(
		routingTimeoutMetricName,
		otelmetric.WithDescription("The total number of times routing timed out i.e. didn't find a suitable tunnel within allocated time"),
	)
	if err != nil {
		return nil, nil, err
	}
	return hist, timeoutCounter, nil
}

func (r *Router) RegisterTunclientAPI(desc *grpc.ServiceDesc) {
	// 1. Munge the descriptor into the right shape:
	//    - turn all unary calls into streaming calls
	//    - all streaming calls, including the ones from above, are handled by routing handlers
	internalServerDesc := mungeDescriptor(desc, r.routeToGatewayTunserver)
	privateApiServerDesc := mungeDescriptor(desc, r.routeToTunclient)

	// 2. Register on InternalServer gRPC server so that ReverseTunnelClient can be used in kas to send data to
	//    this API within this kas instance. This kas instance then routes the stream to the gateway kas instance.
	r.internalServer.RegisterService(internalServerDesc, nil)

	// 3. Register on PrivateApiServer gRPC server so that this kas instance can act as the gateway kas instance
	//    from above and then route to one of the matching connected agentk instances.
	r.privateApiServer.RegisterService(privateApiServerDesc, nil)
}

func mungeDescriptor(in *grpc.ServiceDesc, handler grpc.StreamHandler) *grpc.ServiceDesc {
	streams := make([]grpc.StreamDesc, 0, len(in.Streams)+len(in.Methods))
	for _, stream := range in.Streams {
		streams = append(streams, grpc.StreamDesc{
			StreamName:    stream.StreamName,
			Handler:       handler,
			ServerStreams: true,
			ClientStreams: true,
		})
	}
	// Turn all methods into streams
	for _, method := range in.Methods {
		streams = append(streams, grpc.StreamDesc{
			StreamName:    method.MethodName,
			Handler:       handler,
			ServerStreams: true,
			ClientStreams: true,
		})
	}
	return &grpc.ServiceDesc{
		ServiceName: in.ServiceName,
		Streams:     streams,
		Metadata:    in.Metadata,
	}
}

func agentIdFromMeta(md metadata.MD) (int64, error) {
	val := md.Get(RoutingAgentIDMetadataKey)
	if len(val) != 1 {
		return 0, status.Errorf(codes.InvalidArgument, "Expecting a single %s, got %d", RoutingAgentIDMetadataKey, len(val))
	}
	agentId, err := strconv.ParseInt(val[0], 10, 64)
	if err != nil {
		return 0, status.Errorf(codes.InvalidArgument, "Invalid %s", RoutingAgentIDMetadataKey)
	}
	return agentId, nil
}
