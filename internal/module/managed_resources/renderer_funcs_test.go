package managed_resources //nolint:staticcheck

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRendererFuncMap_Interface(t *testing.T) {
	// GIVEN
	expectedFuncs := []string{"lower", "substr", "replace", "trimSuffix", "trimPrefix"}

	for _, funcName := range expectedFuncs {
		// THEN
		assert.Contains(t, rendererFuncMap, funcName)
	}
}

func TestRendererFunc_substr(t *testing.T) {
	// GIVEN
	tests := []struct {
		name     string
		start    int
		end      int
		input    string
		expected string
	}{
		{"normal case", 1, 4, "hello", "ell"},
		{"negative start", -1, 3, "hello", "hel"},
		{"negative end", 1, -1, "hello", "ello"},
		{"end out of bounds", 1, 10, "hello", "ello"},
		{"start equals end", 2, 2, "hello", ""},
		{"empty string", 0, 1, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// WHEN
			actual := substr(tt.start, tt.end, tt.input)

			// THEN
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestRendererFunc_replace(t *testing.T) {
	// GIVEN
	tests := []struct {
		name     string
		old      string
		new      string
		input    string
		expected string
	}{
		{"simple replace", "o", "0", "hello", "hell0"},
		{"multiple occurrences", "l", "x", "hello", "hexxo"},
		{"no match", "z", "x", "hello", "hello"},
		{"empty does insert", "", "x", "hello", "xhxexlxlxox"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// WHEN
			actual := replace(tt.old, tt.new, tt.input)

			// THEN
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestRendererFunc_trimSuffix(t *testing.T) {
	// GIVEN
	tests := []struct {
		name     string
		suffix   string
		input    string
		expected string
	}{
		{"trim existing suffix", ".txt", "file.txt", "file"},
		{"no matching suffix", ".doc", "file.txt", "file.txt"},
		{"empty suffix", "", "hello", "hello"},
		{"suffix longer than string", "verylongstring", "hi", "hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// WHEN
			actual := trimSuffix(tt.suffix, tt.input)

			// THEN
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestRendererFunc_trimPrefix(t *testing.T) {
	// GIVEN
	tests := []struct {
		name     string
		prefix   string
		input    string
		expected string
	}{
		{"trim existing prefix", "pre_", "pre_fix", "fix"},
		{"no matching prefix", "post_", "pre_fix", "pre_fix"},
		{"empty prefix", "", "hello", "hello"},
		{"prefix longer than string", "verylongstring", "hi", "hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// WHEN
			actual := trimPrefix(tt.prefix, tt.input)

			// THEN
			assert.Equal(t, tt.expected, actual)
		})
	}
}
