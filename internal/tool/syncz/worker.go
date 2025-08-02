package syncz

import (
	"context"
)

type Worker interface {
	Run(context.Context)
}

type WorkerFunc func(context.Context)

func (wf WorkerFunc) Run(ctx context.Context) {
	wf(ctx)
}
