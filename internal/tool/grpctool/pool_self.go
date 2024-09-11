package grpctool

import (
	"context"
	"errors"

	"google.golang.org/grpc"
)

// PoolSelf is a decorator that uses an in-memory connection to dial self rather than going over network.
type PoolSelf struct {
	delegate PoolInterface
	selfURL  string
	conn     selfPoolConn
}

func NewPoolSelf(delegate PoolInterface, selfURL string, selfConn *grpc.ClientConn) *PoolSelf {
	return &PoolSelf{
		delegate: delegate,
		selfURL:  selfURL,
		conn: selfPoolConn{
			ClientConn: selfConn,
		},
	}
}

func (p *PoolSelf) Dial(ctx context.Context, targetURL string) (PoolConn, error) {
	if targetURL == p.selfURL {
		return &p.conn, nil
	}
	return p.delegate.Dial(ctx, targetURL)
}

func (p *PoolSelf) Close() error {
	return errors.Join(
		p.delegate.Close(),
		p.conn.Close(),
	)
}

type selfPoolConn struct {
	*grpc.ClientConn
}

func (s *selfPoolConn) Done() {
	// noop
}
