package grpctool

import "testing"

func TestCleanHeader(t *testing.T) {
	cleanHeader(nil) // does not crash
}
