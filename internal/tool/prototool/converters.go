package prototool

import (
	"net/http"
	"net/url"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool"
)

func URLValuesToValuesMap(from url.Values) map[string]*QueryValues {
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

func ValuesMapToURLValues(from map[string]*QueryValues) url.Values {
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
	totalBytes := 0
	var bytesPool []byte // slice to back all slices
	return tool.MapToSlice[string, []byte, []string, *HeaderKV, http.Header, []*HeaderKV](
		from,
		func(vals []string) int {
			for _, v := range vals {
				totalBytes += len(v)
			}
			return len(vals)
		},
		func(vals []string, sink [][]byte) [][]byte {
			if bytesPool == nil {
				bytesPool = make([]byte, 0, totalBytes)
			}
			for _, val := range vals {
				bytesPool = append(bytesPool, []byte(val)...)                  // turn string into []byte and copy into the pooled storage slice
				sink = append(sink, bytesPool[:len(bytesPool):len(bytesPool)]) // add the copied slice to the sink
				bytesPool = bytesPool[len(bytesPool):]                         // remove used space from the pooled storage slice
			}
			return sink
		},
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
