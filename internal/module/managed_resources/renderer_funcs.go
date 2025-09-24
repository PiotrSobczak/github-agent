package managed_resources //nolint:staticcheck

import (
	"html/template"
	"strings"
)

// rendererFuncMap a list of functions to use when rendering templates.
// The functions must be deterministic.
var rendererFuncMap = template.FuncMap{
	"lower":      strings.ToLower,
	"substr":     substr,
	"replace":    replace,
	"trimSuffix": trimSuffix,
	"trimPrefix": trimPrefix,
}

func substr(start, end int, s string) string {
	if start < 0 {
		return s[:end]
	}

	if end < 0 || end > len(s) {
		return s[start:]
	}

	return s[start:end]
}

func replace(o, n, s string) string {
	return strings.ReplaceAll(s, o, n)
}

func trimSuffix(suffix, s string) string {
	return strings.TrimSuffix(s, suffix)
}

func trimPrefix(prefix, s string) string {
	return strings.TrimPrefix(s, prefix)
}
