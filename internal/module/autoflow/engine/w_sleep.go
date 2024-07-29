package engine

import (
	"time"

	startime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/workflow"
)

const (
	sleepBuiltin = "sleep"
)

func (c *flowContext) sleep(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var d startime.Duration
	err := starlark.UnpackPositionalArgs(fn.Name(), args, kwargs, 1, &d)
	if err != nil {
		return nil, err
	}
	err = workflow.Sleep(c.ctx, time.Duration(d))
	if err != nil {
		return nil, err
	}
	return starlark.None, nil
}
