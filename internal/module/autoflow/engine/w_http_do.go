package engine

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/httpz"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
	"go.temporal.io/sdk/workflow"
)

func (c *flowContext) httpDo(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if len(args) > 0 {
		return nil, fmt.Errorf("%s: unexpected positional arguments", fn.Name())
	}
	var (
		reqURL string
		method = http.MethodGet
		query  *starlark.Dict
		header *starlark.Dict
		body   starlark.Bytes
	)
	err := starlark.UnpackArgs(fn.Name(), nil, kwargs,
		"url", &reqURL,
		"method??", &method,
		"query??", &query,
		"header??", &header,
		"body??", &body,
	)
	if err != nil {
		return nil, err
	}

	headerMap, err := dict2valuesMap(header)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(reqURL)
	if err != nil {
		return nil, err
	}
	values, err := dict2urlValues(query)
	if err != nil {
		return nil, err
	}

	activityCtx := workflow.WithActivityOptions(c.ctx, workflow.ActivityOptions{
		// TODO
		StartToCloseTimeout: 10 * time.Second,
	})
	f := workflow.ExecuteActivity(activityCtx, c.activities.HTTPDoActivity, &HttpDoActivityInput{
		Method: method,
		Url:    httpz.MergeURLPathAndQuery(u, "", values),
		Header: headerMap,
		Body:   []byte(body),
	})
	var output HttpDoActivityOutput
	err = f.Get(c.ctx, &output)
	if err != nil {
		return nil, err
	}

	resHeaders, err := valuesMap2dict(output.Header)
	if err != nil {
		return nil, err
	}
	return &starlarkstruct.Module{
		Name: "http_response",
		Members: starlark.StringDict{
			"status_code": starlark.MakeUint64(uint64(output.StatusCode)),
			"status":      starlark.String(output.Status),
			"header":      resHeaders,
			"body":        starlark.Bytes(output.Body),
		},
	}, err
}

func valuesMap2dict(m map[string]*Values) (*starlark.Dict, error) {
	d := starlark.NewDict(len(m))

	for k, v := range m {
		vals := make([]starlark.Value, 0, len(v.Value))
		for _, val := range v.Value {
			vals = append(vals, starlark.String(val))
		}
		err := d.SetKey(starlark.String(k), starlark.NewList(vals))
		if err != nil {
			return nil, err
		}
	}

	d.Freeze()
	return d, nil
}

func dict2valuesMap(d *starlark.Dict) (map[string]*Values, error) {
	if d == nil || d.Len() == 0 {
		return nil, nil
	}
	// TODO Use more efficient iteration if/when available https://github.com/google/starlark-go/issues/518
	items := d.Items()
	res := make(map[string]*Values, len(items))
	for _, item := range items {
		key, ok := item[0].(starlark.String)
		if !ok {
			return nil, fmt.Errorf("key must be a string, got %T", item[0])
		}

		var resVal []string
		switch val := item[1].(type) {
		case *starlark.List:
			l := val.Len()
			resVal = make([]string, 0, l)
			for i := 0; i < l; i++ {
				listItem := val.Index(i)
				listItemStr, ok := listItem.(starlark.String)
				if !ok {
					return nil, fmt.Errorf("value must be a string, got %T", listItem)
				}
				resVal = append(resVal, string(listItemStr))
			}
		case starlark.String:
			resVal = []string{string(val)}
		default:
			return nil, fmt.Errorf("value must be a string or a list of strings, got %T", item[1])
		}
		res[string(key)] = &Values{Value: resVal}
	}

	return res, nil
}

func dict2urlValues(d *starlark.Dict) (url.Values, error) {
	if d == nil || d.Len() == 0 {
		return nil, nil
	}
	// TODO Use more efficient iteration if/when available https://github.com/google/starlark-go/issues/518
	items := d.Items()
	res := make(url.Values, len(items))
	for _, item := range items {
		key, ok := item[0].(starlark.String)
		if !ok {
			return nil, fmt.Errorf("key must be a string, got %T", item[0])
		}

		var resVal []string
		var err error
		switch val := item[1].(type) { // check for concrete types as we don't want to allow Dict as Sequence
		case *starlark.Set:
			resVal, err = sequenceToStringSlice(val)
			if err != nil {
				return nil, err
			}
		case *starlark.List:
			resVal, err = sequenceToStringSlice(val)
			if err != nil {
				return nil, err
			}
		case starlark.Tuple:
			resVal, err = sequenceToStringSlice(val)
			if err != nil {
				return nil, err
			}
		case starlark.String:
			resVal = []string{string(val)}
		default:
			return nil, fmt.Errorf("value must be a string or a list of strings, got %T", item[1])
		}
		res[string(key)] = resVal
	}

	return res, nil
}

func sequenceToStringSlice(s starlark.Sequence) ([]string, error) {
	l := s.Len()
	res := make([]string, 0, l)
	iter := s.Iterate()
	defer iter.Done()
	var item starlark.Value
	for iter.Next(&item) {
		itemStr, ok := item.(starlark.String)
		if !ok {
			return nil, fmt.Errorf("value must be a string, got %T", item)
		}
		res = append(res, string(itemStr))
	}
	return res, nil
}
