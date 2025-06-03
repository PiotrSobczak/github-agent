package kasapp

import (
	"context"
	"fmt"
	"sync"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	agentk2kas_tunnel_router "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/agentk2kas_tunnel/router"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type agentConnPool struct {
	routingConn grpc.ClientConnInterface

	mu      sync.Mutex
	id2conn map[api.AgentKey]grpc.ClientConnInterface
}

func newAgentConnPool(routingConn grpc.ClientConnInterface) *agentConnPool {
	return &agentConnPool{
		routingConn: routingConn,
		id2conn:     make(map[api.AgentKey]grpc.ClientConnInterface),
	}
}

func (p *agentConnPool) Add(agentID api.AgentKey, conn grpc.ClientConnInterface) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.id2conn[agentID]; ok {
		return fmt.Errorf("connection for agent key %s is already registered", agentID)
	}
	p.id2conn[agentID] = conn
	return nil
}

func (p *agentConnPool) Remove(agentID api.AgentKey) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.id2conn, agentID)
}

func (p *agentConnPool) Get(agentID api.AgentKey) grpc.ClientConnInterface {
	p.mu.Lock()
	defer p.mu.Unlock()
	conn, ok := p.id2conn[agentID]
	if ok {
		return conn
	}
	return &routingMetadataWrapper{
		delegate: p.routingConn,
		agentID:  agentID,
	}
}

var (
	_ grpc.ClientConnInterface = (*routingMetadataWrapper)(nil)
)

type routingMetadataWrapper struct {
	delegate grpc.ClientConnInterface
	agentID  api.AgentKey
}

func (w *routingMetadataWrapper) Invoke(ctx context.Context, method string, args any, reply any, opts ...grpc.CallOption) error {
	return w.delegate.Invoke(w.setRoutingMetadata(ctx), method, args, reply, opts...)
}

func (w *routingMetadataWrapper) NewStream(ctx context.Context, desc *grpc.StreamDesc, method string, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	return w.delegate.NewStream(w.setRoutingMetadata(ctx), desc, method, opts...)
}

func (w *routingMetadataWrapper) setRoutingMetadata(ctx context.Context) context.Context {
	md, _ := metadata.FromOutgoingContext(ctx)
	md = agentk2kas_tunnel_router.SetRoutingMetadata(md, w.agentID)
	return metadata.NewOutgoingContext(ctx, md)
}
