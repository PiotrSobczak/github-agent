package grpctool

import "testing"

func TestCleanHeader(t *testing.T) {
	cleanHeader(nil) // does not crash
}

func TestHeaderFromHTTPRequestHeader(t *testing.T) {
	headerFromHTTPRequestHeader(nil) // does not crash
}
