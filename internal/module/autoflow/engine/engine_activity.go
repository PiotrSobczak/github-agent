package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/errz"
	startime "go.starlark.net/lib/time"
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/activity"
)

// activityState holds shared state that is used by all Temporal activities.
type activityState struct {
	source   source
	httpRT   http.RoundTripper
}

type RepoInfoCacheKey struct {
	// TODO identity must be part of the cache key
	ProjectID string
}

func (a *activityState) LoadAllEventHandlersActivity(ctx context.Context, input *LoadAllEventHandlersActivityInput) (*LoadAllEventHandlersActivityOutput, error) {
	recSrc := newRecordingSource(a.source)
	printFunc := a.print(ctx)
	nowFunc := time.Now
	runtime := newRuntimeConfig()
	st, err := runtime.LoadFlow(ctx, loadFlowOptions{
		src:         recSrc,
		projectPath: input.FlowProject.FullPath,
		entrypoint:  input.Entrypoint,
		printFunc:   printFunc,
		nowFunc:     nowFunc,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load flow: %w", err)
	}

	eh := st.eventHandlers[input.Event.Type]
	handlers := make([]*HandlerInfo, 0, len(eh))
	var eventDict *starlark.Dict
	for i, h := range eh {
		id := ""
		switch idStar := h.workflowID.(type) {
		case starlark.String:
			id = string(idStar)
		case *starlark.Function:
			thread := &starlark.Thread{
				Name:  fmt.Sprintf("Construct workflow ID for handler %d", i),
				Print: printFunc,
				Load: func(thread *starlark.Thread, module string) (starlark.StringDict, error) {
					// load() can only be a top-level statement so cannot occur while running a Starlark function.
					return nil, fmt.Errorf("unexpected load(%s) call", module)
				},
			}
			startime.SetNow(thread, func() (time.Time, error) {
				return nowFunc(), nil
			})
			if eventDict == nil {
				eventDict, err = eventToDict(input.Event)
				if err != nil {
					return nil, err
				}
			}
			ret, err := starlark.Call(thread, idStar, starlark.Tuple{eventDict}, nil)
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
		handlers = append(handlers, &HandlerInfo{
			WorkflowId: id,
		})
	}

	return &LoadAllEventHandlersActivityOutput{
		Handlers: handlers,
		Modules:  recSrc.modules,
	}, nil
}

func (a *activityState) HTTPDoActivity(ctx context.Context, input *HttpDoActivityInput) (output *HttpDoActivityOutput, retErr error) {
	var body io.Reader
	if len(input.Body) > 0 {
		body = bytes.NewReader(input.Body)
	}
	// TODO protect against server-side request forgery.
	req, err := http.NewRequestWithContext(ctx, input.Method, input.Url, body)
	if err != nil {
		return nil, err
	}
	req.Header = valuesMapToHTTPHeader(input.Header)
	resp, err := a.httpRT.RoundTrip(req) //nolint:bodyclose
	if err != nil {
		return nil, err
	}
	defer errz.SafeClose(resp.Body, &retErr)
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &HttpDoActivityOutput{
		StatusCode: uint32(resp.StatusCode),
		Status:     resp.Status,
		Header:     httpHeaderToValuesMap(resp.Header),
		Body:       data,
	}, nil
}

func (a *activityState) print(ctx context.Context) func(*starlark.Thread, string) {
	log := activity.GetLogger(ctx)
	return func(thread *starlark.Thread, msg string) {
		log.Info(msg)
	}
}
