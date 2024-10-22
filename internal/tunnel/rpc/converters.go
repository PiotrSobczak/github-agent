package rpc

import (
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool"
	"google.golang.org/grpc/metadata"
)

func MetadataKVToMeta(from []*MetadataKV) metadata.MD {
	return tool.SliceToMap[string, string, *MetadataKV, []string, []*MetadataKV, metadata.MD](
		from,
		func(v *MetadataKV) int {
			return len(v.Value.Value)
		},
		func(kv *MetadataKV, sink []string) []string {
			for _, v := range kv.Value.Value {
				sink = append(sink, string(v))
			}
			return sink
		},
		func(kv *MetadataKV, elem []string) (string, []string) {
			return string(kv.Key), elem
		},
	)
}

func MetaToMetadataKV(from metadata.MD) []*MetadataKV {
	totalBytes := 0
	var bytesPool []byte // slice to back all slices
	return tool.MapToSlice[string, []byte, []string, *MetadataKV, metadata.MD, []*MetadataKV](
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
		func(key string, elem [][]byte) *MetadataKV {
			return &MetadataKV{
				Key: []byte(key),
				Value: &MetadataValues{
					Value: elem,
				},
			}
		},
	)
}
