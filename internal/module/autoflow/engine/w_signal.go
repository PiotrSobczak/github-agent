package engine

import (
	"fmt"

	starjson "go.starlark.net/lib/json"
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	signalBuiltin = "signal"
)

func (c *flowContext) signal(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if len(args) > 0 {
		return nil, fmt.Errorf("%s: unexpected positional arguments", fn.Name())
	}

	var (
		workflowID, runID, signalName string
		payload                       starlark.Value = starlark.None
	)

	err := starlark.UnpackArgs(fn.Name(), nil, kwargs,
		"workflow_id", &workflowID,
		"signal_name", &signalName,
		"payload?", &payload,
		"run_id??", &runID,
	)
	if err != nil {
		return nil, err
	}
	payloadJSON, err := starlark.Call(thread, starjson.Module.Members["encode"], starlark.Tuple{payload}, nil)
	if err != nil {
		return nil, err
	}
	f := workflow.SignalExternalWorkflow(c.ctx, c.workflowIDPrefix+workflowID, runID, signalName, &SignalPayload{
		Payload: string(payloadJSON.(starlark.String)),
	})
	err = f.Get(c.ctx, nil)
	switch err.(type) { //nolint:errorlint
	case nil:
		return starlark.True, nil
	case *temporal.UnknownExternalWorkflowExecutionError:
		return starlark.False, nil
	default:
		// TODO inspect other errors?
		return nil, err
	}
}
