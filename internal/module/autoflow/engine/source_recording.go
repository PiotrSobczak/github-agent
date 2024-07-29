package engine

import (
	"context"

	"go.starlark.net/starlark"
)

var (
	_ source = (*recordingSource)(nil)
)

type recordingSource struct {
	delegate source
	modules  []*ModuleSource
}

func newRecordingSource(delegate source) *recordingSource {
	return &recordingSource{
		delegate: delegate,
	}
}

func (r *recordingSource) SetupThreadLocal(thread *starlark.Thread, projectPath string) {
	r.delegate.SetupThreadLocal(thread, projectPath)
}

func (r *recordingSource) RecordSource(thread *starlark.Thread, name, projectPath, fullGitRef string) error {
	return r.delegate.RecordSource(thread, name, projectPath, fullGitRef)
}

func (r *recordingSource) LoadFile(ctx context.Context, thread *starlark.Thread, ref moduleRef) ([]byte, error) {
	data, err := r.delegate.LoadFile(ctx, thread, ref)
	if err != nil {
		return nil, err
	}
	r.modules = append(r.modules, &ModuleSource{
		SourceName: ref.SourceName,
		File:       ref.File,
		Data:       data,
	})
	return data, nil
}
