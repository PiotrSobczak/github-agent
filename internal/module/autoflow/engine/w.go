package engine

import (
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
	"go.temporal.io/sdk/workflow"
)

type flowContext struct {
	ctx              workflow.Context
	activities       *activityState
	workflowIDPrefix string
}

type flowContextOptions struct {
	ctx              workflow.Context
	activities       *activityState
	workflowIDPrefix string
	vars             starlark.StringDict
}

func newFlowContext(opts flowContextOptions) *starlarkstruct.Module {
	fctx := &flowContext{
		ctx:              opts.ctx,
		activities:       opts.activities,
		workflowIDPrefix: opts.workflowIDPrefix,
	}

	w := &starlarkstruct.Module{
		Name: "flowContext",
		Members: starlark.StringDict{
			"http": &starlarkstruct.Module{
				Name: "http",
				Members: starlark.StringDict{
					"do": starlark.NewBuiltin("http_do", fctx.httpDo),
				},
			},
			"vars": &starlarkstruct.Module{
				Name:    "vars",
				Members: opts.vars,
			},
			selectBuiltin:        starlark.NewBuiltin(selectBuiltin, fctx.selectFunc),
			signalBuiltin:        starlark.NewBuiltin(signalBuiltin, fctx.signal),
			signalChannelBuiltin: starlark.NewBuiltin(signalChannelBuiltin, fctx.signalChannel),
			sleepBuiltin:         starlark.NewBuiltin(sleepBuiltin, fctx.sleep),
			timerBuiltin:         starlark.NewBuiltin(timerBuiltin, fctx.timer),
		},
	}
	w.Freeze()
	return w
}
