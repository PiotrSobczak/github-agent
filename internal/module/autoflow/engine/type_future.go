package engine

import (
	"fmt"

	"go.starlark.net/starlark"
	"go.temporal.io/sdk/workflow"
)

const (
	futureName = "future"
	futureType = "future"
)

var (
	_ starlark.Callable = (*future)(nil)
)

// TODO implement IsReady() bool?
// TODO implement a way to get with a timeout? Or just use selector?

type future struct {
	ctx    workflow.Context
	future workflow.Future
}

func (f *future) String() string {
	return fmt.Sprintf("<%s>", f.Name())
}

func (f *future) Type() string {
	return futureType
}

func (f *future) Freeze() {
}

func (f *future) Truth() starlark.Bool {
	return starlark.True
}

func (f *future) Hash() (uint32, error) {
	return 0, fmt.Errorf("unhashable: %s", f.Type())
}

func (f *future) Name() string {
	return futureName
}

func (f *future) CallInternal(thread *starlark.Thread, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if len(args) > 0 {
		return nil, fmt.Errorf("%s: unexpected positional arguments", f.Name())
	}
	if len(kwargs) > 0 {
		return nil, fmt.Errorf("%s: unexpected keyword arguments", f.Name())
	}
	//var res starlark.Value
	err := f.future.Get(f.ctx, nil) // TODO support getting values out of it
	if err != nil {
		return nil, err
	}
	return starlark.None, nil
}
