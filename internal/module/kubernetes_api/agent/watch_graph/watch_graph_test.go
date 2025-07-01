package watch_graph //nolint:staticcheck

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArcAttrs(t *testing.T) {
	var a ArcAttrs
	assert.True(t, a.IsZero())
}
