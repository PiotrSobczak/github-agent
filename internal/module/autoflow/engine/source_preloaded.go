package engine

import (
	"context"
	"fmt"

	"go.starlark.net/starlark"
)

var (
	_ source = (*preloadedSource)(nil)
)

type preloadedSource struct {
	modules []*ModuleSource
}

func (p *preloadedSource) SetupThreadLocal(thread *starlark.Thread, projectPath string) {
}

func (p *preloadedSource) RecordSource(thread *starlark.Thread, name, projectPath, fullGitRef string) error {
	return nil
}

func (p *preloadedSource) LoadFile(ctx context.Context, thread *starlark.Thread, ref moduleRef) ([]byte, error) {
	for _, module := range p.modules {
		if ref.sourceName == module.SourceName && ref.file == module.File {
			return module.Data, nil
		}
	}
	return nil, fmt.Errorf("unknown module: %s", ref)
}
