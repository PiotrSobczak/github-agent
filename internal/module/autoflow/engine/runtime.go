package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	starjson "go.starlark.net/lib/json"
	starmath "go.starlark.net/lib/math"
	startime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const (
	timeBuiltin = "time"
	jsonBuiltin = "json"
	mathBuiltin = "math"
)

// runtimeConfig holds static stateless definitions for all Flow programs.
type runtimeConfig struct {
	fileOpts    *syntax.FileOptions
	predeclared starlark.StringDict
}

func newRuntimeConfig() *runtimeConfig {
	fileOpts := &syntax.FileOptions{
		Set:             true,
		While:           true,
		TopLevelControl: true,
		GlobalReassign:  false,
		Recursion:       false,
	}

	return &runtimeConfig{
		fileOpts: fileOpts,
		predeclared: starlark.StringDict{
			timeBuiltin: startime.Module,
			jsonBuiltin: starjson.Module,
			mathBuiltin: starmath.Module,
			//attrBuiltin:    attrInstance,
			onEventBuiltin: starlark.NewBuiltin(onEventBuiltin, onEventBuiltinFunc),
			sourceBuiltin:  starlark.NewBuiltin(sourceBuiltin, sourceBuiltinFunc),
		},
	}
}

type runtime struct {
	opts runtimeOptions
	state *runtimeState
}

type runtimeState struct {
	eventHandlers map[string][]eventHandler
}

func newRuntimeFromSource(ctx context.Context, opts runtimeOptions) (*runtime, error) {
	rc := newRuntimeConfig()
	state, err := rc.loadFlow(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &runtime{opts: opts, state: state}, nil
}

type runtimeOptions struct {
	src         source
	projectPath string
	entrypoint  string
	printFunc   func(*starlark.Thread, string)
	nowFunc     func() time.Time
}

// loadFlow is used from workflows and from activities so must be extra explicit about what inputs it takes
// and what objects it uses.
func (r *runtimeConfig) loadFlow(ctx context.Context, lfo runtimeOptions) (*runtimeState, error) {
	oes := &onEventState{
		handlers: map[string][]eventHandler{},
	}
	opts := loaderOptions{
		Source:      lfo.src,
		Print:       lfo.printFunc,
		Now:         lfo.nowFunc,
		Predeclared: r.predeclared,
		Locals: map[string]any{
			localOnEventState: oes,
			localSource:       lfo.src,
		},
		FileOptions: r.fileOpts,
	}
	_, err := opts.Load(ctx, lfo.projectPath, lfo.entrypoint)
	if err != nil {
		return nil, err
	}

	return &runtimeState{
		eventHandlers: oes.handlers,
	}, nil
}

func (r *runtime) ExtractEventHandlers(typ string) []eventHandler {
	return r.state.eventHandlers[typ]
}

func (r *runtime) EvaluateEventHandlerIds(typ string, event *starlark.Dict) ([]string, error) {
	eh := r.ExtractEventHandlers(typ)
	handlers := make([]string, 0, len(eh))
	for i, h := range eh {
		id := ""
		switch idStar := h.workflowID.(type) {
		case starlark.String:
			id = string(idStar)
		case *starlark.Function:
			thread := &starlark.Thread{
				Name:  fmt.Sprintf("Construct workflow ID for handler %d", i),
				Print: r.opts.printFunc,
				Load: func(thread *starlark.Thread, module string) (starlark.StringDict, error) {
					// load() can only be a top-level statement so cannot occur while running a Starlark function.
					return nil, fmt.Errorf("unexpected load(%s) call", module)
				},
			}
			startime.SetNow(thread, func() (time.Time, error) {
				return r.opts.nowFunc(), nil
			})
			ret, err := starlark.Call(thread, idStar, starlark.Tuple{event}, nil)
			if err != nil {
				return nil, err
			}
			idStr, ok := ret.(starlark.String)
			if !ok {
				return nil, fmt.Errorf("workflow_id must return a string, got %T", ret)
			}
			id = string(idStr)
		default:
			return nil, fmt.Errorf("unexpected workflow_id type: %T", h.workflowID)
		}
		handlers = append(handlers, id)
	}
	return handlers, nil
}

func (r *runtime) Execute(eventType string, eventHandlerID uint32, args starlark.Tuple) error {
	handlers := r.ExtractEventHandlers(eventType)
	if int(eventHandlerID) >= len(handlers) {
		return fmt.Errorf("internal error: want to run handler %d, but loaded only %d", eventHandlerID, len(handlers))
	}

	thread := &starlark.Thread{
		Name:  fmt.Sprintf("Handler %d", eventHandlerID),
		Print: r.opts.printFunc,
		Load: func(thread *starlark.Thread, module string) (starlark.StringDict, error) {
			// load() can only be a top-level statement so cannot occur while running a Starlark function.
			return nil, fmt.Errorf("unexpected load(%s) call", module)
		},
	}
	startime.SetNow(thread, func() (time.Time, error) {
		return r.opts.nowFunc(), nil
	})
	h := handlers[eventHandlerID]

	ret, err := starlark.Call(thread, h.handler, args, nil)
	if err != nil {
		return fmt.Errorf("handler failed: %w", err)
	}
	if ret != starlark.None {
		return errors.New("handler must not return anything")
	}
	return nil
}
