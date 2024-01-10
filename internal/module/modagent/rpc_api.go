package modagent

import (
	"context"

	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware/v2"
	"google.golang.org/grpc"
)

type rpcAPIKeyType int

const (
	rpcAPIKey rpcAPIKeyType = iota
)

type RPCapiFactory func(ctx context.Context, method string) RPCapi

func InjectRpcApi(ctx context.Context, rpcAPI RPCapi) context.Context {
	return context.WithValue(ctx, rpcAPIKey, rpcAPI)
}

func RpcApiFromContext(ctx context.Context) RPCapi {
	rpcAPI, ok := ctx.Value(rpcAPIKey).(RPCapi)
	if !ok {
		// This is a programmer error, so panic.
		panic("modagent.RPCAPI not attached to context. Make sure you are using interceptors")
	}
	return rpcAPI
}

// UnaryRpcApiInterceptor returns a new unary server interceptor that augments connection context with a RPCapi.
func UnaryRpcApiInterceptor(factory RPCapiFactory) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		return handler(augmentContextWithRpcApi(ctx, info.FullMethod, factory), req)
	}
}

// StreamRpcApiInterceptor returns a new stream server interceptor that augments connection context with a RPCapi.
func StreamRpcApiInterceptor(factory RPCapiFactory) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		wrapper := grpc_middleware.WrapServerStream(ss)
		wrapper.WrappedContext = augmentContextWithRpcApi(wrapper.WrappedContext, info.FullMethod, factory)
		return handler(srv, wrapper)
	}
}

func augmentContextWithRpcApi(ctx context.Context, method string, factory RPCapiFactory) context.Context {
	return InjectRpcApi(ctx, factory(ctx, method))
}
