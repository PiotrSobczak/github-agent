package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	startime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

// workflowState holds shared state that is used by all Temporal workflows.
type workflowState struct {
	universe   *universe
	activities *activityState
	vars       starlark.StringDict
}

func (w *workflowState) HandleEventWorkflow(ctx workflow.Context, params *EventWFParams) error {
	activityCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		// TODO
		StartToCloseTimeout: 10 * time.Second,
	})

	f := workflow.ExecuteActivity(activityCtx, w.activities.LoadAllEventHandlersActivity, &LoadAllEventHandlersParams{
		Event:       params.Event,
		FlowProject: params.FlowProject,
		Entrypoint:  params.Entrypoint,
	})
	var res LoadAllEventHandlersResult
	err := f.Get(ctx, &res)
	if err != nil {
		//logger.Error("Activity failed.", "Error", err)
		// TODO
		return err
	}

	nHandlers := len(res.Handlers)
	log := workflow.GetLogger(ctx)
	if nHandlers == 0 {
		log.Debug("No handlers registered for event type",
			"event_type", params.Event.Type)
		return nil
	}
	log.Debug(fmt.Sprintf("Starting %d child workflows for registered event handlers", nHandlers),
		"event_type", params.Event.Type)

	// We spawn a child workflow for each event handler, but we don't want to block this workflow until those handlers
	// finish executing as that may take an arbitrary amount of time. So we:
	// 1. Set ParentClosePolicy to PARENT_CLOSE_POLICY_ABANDON to avoid canceling child workflows when
	//    parent (i.e. this workflow) exits.
	// 2. Run ExecuteChildWorkflow() for each handler.
	// 3. Wait for all child workflows to emit ChildWorkflowExecutionStarted event. Must wait for the event, otherwise
	//    child workflows don't start.

	futures := make([]workflow.Future, 0, nHandlers)
	workflowIDPrefix := fmt.Sprintf("project_%d/", params.FlowProject.Id)
	for handler, h := range res.Handlers {
		id := h.WorkflowId
		if id != "" {
			id = workflowIDPrefix + id
		}
		childCtx := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
			// TODO
			WorkflowID:        id,
			ParentClosePolicy: enumspb.PARENT_CLOSE_POLICY_ABANDON,
		})
		fut := workflow.ExecuteChildWorkflow(childCtx, w.RunEventHandlerWorkflow, &RunEventHandlerWFParams{
			Event:            params.Event,
			FlowProject:      params.FlowProject,
			Entrypoint:       params.Entrypoint,
			Modules:          res.Modules,
			Handler:          uint32(handler),
			WorkflowIdPrefix: workflowIDPrefix,
		})
		futures = append(futures, fut.GetChildWorkflowExecution())
	}
	for _, fut := range futures {
		err = fut.Get(ctx, nil)
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *workflowState) RunEventHandlerWorkflow(ctx workflow.Context, params *RunEventHandlerWFParams) error {
	src := &preloadedSource{
		modules: params.Modules,
	}
	pr := w.print(ctx)
	nowFunc := func() time.Time {
		return workflow.Now(ctx)
	}
	st, err := w.universe.LoadFlow(context.Background(), loadFlowOptions{
		src:         src,
		projectPath: params.FlowProject.FullPath,
		entrypoint:  params.Entrypoint,
		printFunc:   pr,
		nowFunc:     nowFunc,
	})
	if err != nil {
		return fmt.Errorf("failed to load flow: %w", err)
	}

	handlers := st.eventHandlers[params.Event.Type]

	if int(params.Handler) >= len(handlers) {
		return fmt.Errorf("internal error: want to run handler %d, but loaded only %d", params.Handler, len(handlers))
	}

	thread := &starlark.Thread{
		Name:  fmt.Sprintf("Handler %d", params.Handler),
		Print: pr,
		Load: func(thread *starlark.Thread, module string) (starlark.StringDict, error) {
			// load() can only be a top-level statement so cannot occur while running a Starlark function.
			return nil, fmt.Errorf("unexpected load(%s) call", module)
		},
	}
	startime.SetNow(thread, func() (time.Time, error) {
		return nowFunc(), nil
	})
	h := handlers[params.Handler]
	wf := newFlowContext(flowContextOptions{
		ctx:              ctx,
		activities:       w.activities,
		workflowIDPrefix: params.WorkflowIdPrefix,
		vars:             w.vars,
	})
	e, err := eventToDict(params.Event)
	if err != nil {
		return fmt.Errorf("eventToDict: %w", err)
	}
	args := starlark.Tuple{wf, e}

	ret, err := starlark.Call(thread, h.handler, args, nil)
	if err != nil {
		return fmt.Errorf("handler failed: %w", err)
	}
	if ret != starlark.None {
		return errors.New("handler must not return anything")
	}

	return nil
}

func (w *workflowState) print(ctx workflow.Context) func(*starlark.Thread, string) {
	log := workflow.GetLogger(ctx)
	return func(thread *starlark.Thread, msg string) {
		log.Info(msg)
	}
}
