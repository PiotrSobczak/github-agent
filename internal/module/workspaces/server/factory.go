package server

import (
	"net"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/modserver"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/workspaces"
)

const (
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 1 * time.Minute
)

type Factory struct {
}

func (f *Factory) New(config *modserver.Config) (modserver.Module, error) {
	listenCfg := config.Config.Workspaces.Listen
	listener := func() (net.Listener, error) {
		return net.Listen(*listenCfg.Network, listenCfg.Address)
	}

	return &module{
		log:      config.Log,
		listener: listener,
		httpServer: &httpServer{
			log:                 config.Log,
			idleTimeout:         idleTimeout,
			listenerGracePeriod: listenCfg.ListenGracePeriod.AsDuration(),
			readHeaderTimeout:   readHeaderTimeout,
			shutdownTimeout:     listenCfg.ShutdownGracePeriod.AsDuration(),
		},
	}, nil
}

func (f *Factory) Name() string {
	return workspaces.ModuleName
}
