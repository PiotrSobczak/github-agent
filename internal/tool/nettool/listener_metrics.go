package nettool

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/redis/rueidis"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/errz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/logz"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	_ net.Listener = (*listenerMetricsWrapper)(nil)
	_ net.Conn     = (*connMetricsWrapper)(nil)
)

const (
	connectionsAcceptedTotalMetricName = "connections_accepted_total"
	connectionsClosedTotalMetricName   = "connections_closed_total"

	listenerNameAttr attribute.Key = "listener_name"
)

type ListenerMetrics struct {
	log            *slog.Logger
	meter          metric.Meter
	redis          rueidis.Client
	redisKeyPrefix string
	errRep         errz.ErrReporter
	accepted       metric.Int64ObservableCounter
	closed         metric.Int64ObservableCounter
}

func NewListenerMetrics(log *slog.Logger, m metric.Meter, redis rueidis.Client, redisKeyPrefix string, errRep errz.ErrReporter) (*ListenerMetrics, error) {
	lm := &ListenerMetrics{
		log:            log,
		meter:          m,
		redis:          redis,
		redisKeyPrefix: redisKeyPrefix,
		errRep:         errRep,
	}
	var err error
	lm.accepted, err = m.Int64ObservableCounter(connectionsAcceptedTotalMetricName,
		metric.WithDescription("Total number of accepted connections"),
	)
	if err != nil {
		return nil, err
	}
	lm.closed, err = m.Int64ObservableCounter(connectionsClosedTotalMetricName,
		metric.WithDescription("Total number of closed connections"),
	)
	if err != nil {
		return nil, err
	}
	return lm, nil
}

func (m *ListenerMetrics) Wrap(name string, l net.Listener) (net.Listener, error) {
	wrapper := &listenerMetricsWrapper{
		Listener:  l,
		log:       m.log.With(logz.ListenerName(name)),
		redis:     m.redis,
		errRep:    m.errRep,
		acceptKey: fmt.Sprintf("%s:conn_accepted:%s", m.redisKeyPrefix, name),
		closeKey:  fmt.Sprintf("%s:conn_closed:%s", m.redisKeyPrefix, name),
		accepted:  m.accepted,
		closed:    m.closed,
		observeOpts: []metric.ObserveOption{
			metric.WithAttributeSet(attribute.NewSet(listenerNameAttr.String(name))),
		},
	}
	_, err := m.meter.RegisterCallback(wrapper.observe, m.accepted, m.closed)
	if err != nil {
		return nil, err
	}
	return wrapper, nil
}

type listenerMetricsWrapper struct {
	net.Listener
	log         *slog.Logger
	redis       rueidis.Client
	errRep      errz.ErrReporter
	acceptKey   string
	closeKey    string
	accepted    metric.Int64ObservableCounter
	closed      metric.Int64ObservableCounter
	observeOpts []metric.ObserveOption
}

func (w *listenerMetricsWrapper) Accept() (net.Conn, error) {
	conn, err := w.Listener.Accept()
	if err != nil {
		return nil, err
	}
	incrCmd := w.redis.B().Incr().Key(w.acceptKey).Build()                // if this EVER overflows, just delete the key in Redis.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second) // Don't want to block accept for too long.
	defer cancel()
	err = w.redis.Do(ctx, incrCmd).Error()
	if err != nil {
		w.errRep.HandleProcessingError(context.Background(), w.log, "conn accept counter: Redis INCR failed", err)
		// continue
	}
	return &connMetricsWrapper{
		Conn:      conn,
		closeOnce: sync.OnceFunc(w.closeConn), // only want to increment metrics once
	}, nil
}

func (w *listenerMetricsWrapper) closeConn() {
	incrCmd := w.redis.B().Incr().Key(w.closeKey).Build()                 // if this EVER overflows, just delete the key in Redis.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second) // Don't want to block close for too long.
	defer cancel()
	err := w.redis.Do(ctx, incrCmd).Error()
	if err != nil {
		w.errRep.HandleProcessingError(context.Background(), w.log, "conn close counter: Redis INCR failed", err)
	}
}

func (w *listenerMetricsWrapper) observe(ctx context.Context, o metric.Observer) error {
	mgetCmd := w.redis.B().Mget().Key(w.acceptKey, w.closeKey).Build()
	vals, err := w.redis.Do(ctx, mgetCmd).AsIntSlice()
	if err != nil {
		w.errRep.HandleProcessingError(ctx, w.log, "conn metrics counter: Redis MGET failed", err)
		return nil // don't need to bubble this one up
	}
	if len(vals) != 2 {
		w.errRep.HandleProcessingError(ctx, w.log, "conn metrics counter: unexpected size of Redis MGET response",
			fmt.Errorf("expected 2, got %d", len(vals)))
		return nil // don't need to bubble this one up
	}
	o.ObserveInt64(w.accepted, vals[0], w.observeOpts...)
	o.ObserveInt64(w.closed, vals[1], w.observeOpts...)
	return nil
}

type connMetricsWrapper struct {
	net.Conn
	closeOnce func()
}

func (w *connMetricsWrapper) Close() error {
	w.closeOnce()
	return w.Conn.Close()
}
