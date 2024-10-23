package mock_prototool

import (
	"bytes"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/prototool"
	"google.golang.org/protobuf/testing/protocmp"
)

func EquateHeaderKV() cmp.Option {
	return cmp.Options{
		protocmp.SortRepeated(sortHeaderKV), // sort when *prototool.HeaderKV is part of a proto message
		cmpopts.SortSlices(sortHeaderKV),    // sort when *prototool.HeaderKV is not part of a proto message
	}
}

func sortHeaderKV(x, y *prototool.HeaderKV) bool {
	if x == y { // both nil or equal pointers
		return false // not less
	}
	if x == nil && y != nil {
		return true // nil < non-nil
	}
	if x != nil && y == nil {
		return false // not less
	}
	return bytes.Compare(x.Key, y.Key) == -1
}

func NewHeaderKV(key string, values ...string) *prototool.HeaderKV {
	v := make([][]byte, 0, len(values))
	for _, val := range values {
		v = append(v, []byte(val))
	}
	return &prototool.HeaderKV{
		Key: []byte(key),
		Value: &prototool.HeaderValues{
			Value: v,
		},
	}
}
