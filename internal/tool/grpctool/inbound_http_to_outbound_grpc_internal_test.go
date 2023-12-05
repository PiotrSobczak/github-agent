package grpctool

import "testing"

func TestCleanHeader(t *testing.T) {
	cleanHeader(nil) // does not crash
}

func TestHeaderFromHttpRequestHeader(t *testing.T) {
	headerFromHttpRequestHeader(nil) // does not crash
}
