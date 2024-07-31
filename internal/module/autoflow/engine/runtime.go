package engine

import (
	"context"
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

type loadFlowOptions struct {
	src         source
	projectPath string
	entrypoint  string
	printFunc   func(*starlark.Thread, string)
	nowFunc     func() time.Time
}

// LoadFlow is used from workflows and from activities so must be extra explicit about what inputs it takes
// and what objects it uses.
func (r *runtimeConfig) LoadFlow(ctx context.Context, lfo loadFlowOptions) (*flowState, error) {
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

	return &flowState{
		eventHandlers: oes.handlers,
	}, nil
}
