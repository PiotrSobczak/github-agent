package prototool

import (
	"net/http"
	"net/url"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool"
)

func URLValuesToQueryKV(from url.Values) map[string]*QueryValues {
	if len(from) == 0 {
		return nil
	}
	res := make(map[string]*QueryValues, len(from))
	for key, val := range from {
		res[key] = &QueryValues{
			Value: val,
		}
	}
	return res
}

func QueryKVToURLValues(from map[string]*QueryValues) url.Values {
	query := make(url.Values, len(from))
	for key, val := range from {
		query[key] = val.Value
	}
	return query
}

func HeaderKVToHTTPHeader(from []*HeaderKV) http.Header {
	return tool.SliceToMap[string, string, *HeaderKV, []string, []*HeaderKV, http.Header](
		from,
		func(v *HeaderKV) int {
			return len(v.Value.Value)
		},
		func(kv *HeaderKV, sink []string) []string {
			for _, v := range kv.Value.Value {
				sink = append(sink, string(v))
			}
			return sink
		},
		func(kv *HeaderKV, elem []string) (string, []string) {
			return string(kv.Key), elem
		},
	)
}

func HTTPHeaderToHeaderKV(from http.Header) []*HeaderKV {
	return tool.StringMapToSliceWithBytes[*HeaderKV, http.Header, []*HeaderKV](
		from,
		func(key string, elem [][]byte) *HeaderKV {
			return &HeaderKV{
				Key: []byte(key),
				Value: &HeaderValues{
					Value: elem,
				},
			}
		},
	)
}
