package engine

import (
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/workflow"
)

const (
	signalChannelBuiltin = "signal_channel"
)

func (c *flowContext) signalChannel(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var signalName starlark.String
	err := starlark.UnpackPositionalArgs(fn.Name(), args, kwargs, 1, &signalName)
	if err != nil {
		return nil, err
	}

	sc := workflow.GetSignalChannel(c.ctx, string(signalName))
	return newReceiveChannel(c.ctx, sc), nil
}
