package agentkapp

import (
	"context"
	"log/slog"
	"sync"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/logz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/syncz"
)

// agentIDHandler wraps a slog.Handler to add agent key field if agent key is available.
type agentIDHandler struct {
	mu       sync.Mutex
	delegate slog.Handler
	agentID  *syncz.ValueHolder[api.AgentKey] // if nil, agent key has been added to the delegate.
}

func (h *agentIDHandler) Enabled(ctx context.Context, level slog.Level) bool {
	h.mu.Lock()
	d := h.delegate
	h.mu.Unlock()
	return d.Enabled(ctx, level)
}

func (h *agentIDHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	d, agentID := h.tryToGetAgentID()
	d = d.WithAttrs(attrs)
	if agentID == nil { // d already has agent id attr
		return d
	}
	return &agentIDHandler{
		delegate: d,
		agentID:  h.agentID,
	}
}

func (h *agentIDHandler) WithGroup(name string) slog.Handler {
	d, agentID := h.tryToGetAgentID()
	d = d.WithGroup(name)
	if agentID == nil { // d already has agent id attr
		return d
	}
	return &agentIDHandler{
		delegate: d,
		agentID:  h.agentID,
	}
}

func (h *agentIDHandler) Handle(ctx context.Context, r slog.Record) error {
	d, _ := h.tryToGetAgentID()
	return d.Handle(ctx, r)
}

func (h *agentIDHandler) tryToGetAgentID() (slog.Handler, *syncz.ValueHolder[api.AgentKey]) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.agentID == nil {
		return h.delegate, nil
	}
	agentID, ok := h.agentID.TryGet()
	if ok {
		h.delegate = h.delegate.WithAttrs([]slog.Attr{logz.AgentKey(agentID)})
		h.agentID = nil
	}
	return h.delegate, h.agentID
}
