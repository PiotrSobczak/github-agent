package modshared

import (
	"context"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/errz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/fieldz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/retry"
	"go.uber.org/zap"
)

type ModuleStartStopPhase byte

const (
	_ ModuleStartStopPhase = iota
	// ModuleStartBeforeServers is the default choice.
	ModuleStartBeforeServers
	// ModuleStartAfterServers should be used when module uses own API server connection.
	// This includes the use of kas connection because in kas->agentk routing mode kas is contacted via own API sever.
	ModuleStartAfterServers
)

const (
	NoAgentID int64 = 0
)

type Factory interface {
	// Name returns module's name.
	Name() string
	// StartStopPhase defines when to start and stop module during the program lifecycle.
	StartStopPhase() ModuleStartStopPhase
}

// API provides the API for the module to use.
type API interface {
	// HandleProcessingError can be used to handle errors occurring while processing a request.
	// If err is a (or wraps a) errz.UserError, it might be handled specially.
	HandleProcessingError(ctx context.Context, log *zap.Logger, msg string, err error, fields ...fieldz.Field)
}

// RPCAPI provides the API for the module's gRPC handlers to use.
type RPCAPI interface {
	// Log returns a logger to use in the context of the request being processed.
	Log() *zap.Logger
	// HandleProcessingError can be used to handle errors occurring while processing a request.
	// If err is a (or wraps a) errz.UserError, it might be handled specially.
	HandleProcessingError(log *zap.Logger, msg string, err error, fields ...fieldz.Field)
	// HandleIOError can be used to handle I/O error produced by gRPC Send(), Recv() methods or any other I/O error.
	// It returns an error, compatible with gRPC status package.
	HandleIOError(log *zap.Logger, msg string, err error) error
	// PollWithBackoff runs f every duration given by BackoffManager.
	//
	// PollWithBackoff should be used by the top-level polling, so that it can be gracefully interrupted
	// by the server when necessary. E.g. when stream is nearing it's max connection age or program needs to
	// be shut down.
	// If sliding is true, the period is computed after f runs. If it is false then
	// period includes the runtime for f.
	// It returns when:
	// - stream's context is canceled or max connection age has been reached. nil is returned in this case.
	// - f returns Done. error from f is returned in this case.
	PollWithBackoff(cfg retry.PollConfig, f retry.PollWithBackoffFunc) error
}

func APIToErrReporter(api API) errz.ErrReporter {
	return &errReporter{
		API: api,
	}
}

type errReporter struct {
	API API
}

func (r *errReporter) HandleProcessingError(ctx context.Context, log *zap.Logger, msg string, err error, fields ...fieldz.Field) {
	r.API.HandleProcessingError(ctx, log, msg, err, fields...)
}
