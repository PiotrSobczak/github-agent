package engine

import (
	"time"

	startime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/workflow"
)

const (
	timerBuiltin = "timer"
)

// TODO figure out how to ensure timers are canceled and/or can be canceled by the user.
func (c *flowContext) timer(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var d startime.Duration
	err := starlark.UnpackPositionalArgs(fn.Name(), args, kwargs, 1, &d)
	if err != nil {
		return nil, err
	}
	return &future{
		ctx:    c.ctx,
		future: workflow.NewTimer(c.ctx, time.Duration(d)),
	}, nil
}
