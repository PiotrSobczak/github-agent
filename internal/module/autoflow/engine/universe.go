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

// Universe holds static stateless definitions for all Flow programs.
type universe struct {
	fileOpts    *syntax.FileOptions
	predeclared starlark.StringDict
}

func newUniverse(fileOpts *syntax.FileOptions) *universe {
	return &universe{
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
func (u *universe) LoadFlow(ctx context.Context, lfo loadFlowOptions) (*flowState, error) {
	oes := &onEventState{
		handlers: map[string][]eventHandler{},
	}
	opts := loaderOptions{
		Source:      lfo.src,
		Print:       lfo.printFunc,
		Now:         lfo.nowFunc,
		Predeclared: u.predeclared,
		Locals: map[string]any{
			localOnEventState: oes,
			localSource:       lfo.src,
		},
		FileOptions: u.fileOpts,
	}
	_, err := opts.Load(ctx, lfo.projectPath, lfo.entrypoint)
	if err != nil {
		return nil, err
	}

	return &flowState{
		eventHandlers: oes.handlers,
	}, nil
}
