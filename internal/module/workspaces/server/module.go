package server

import (
	"context"
	"log/slog"
	"net"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/workspaces"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/logz"
)

type module struct {
	log        *slog.Logger
	listener   func() (net.Listener, error)
	httpServer *httpServer
}

func (m *module) Run(ctx context.Context) error {
	lis, err := m.listener()
	if err != nil {
		return err
	}

	// Error is ignored because m.httpServer.Run() closes the listener and a second close always produces an error.
	defer lis.Close() //nolint:errcheck

	m.log.Info("Workspaces HTTP server is up",
		logz.NetNetworkFromAddr(lis.Addr()),
		logz.NetAddressFromAddr(lis.Addr()),
	)

	return m.httpServer.Run(ctx, lis)
}

func (m *module) Name() string {
	return workspaces.ModuleName
}
