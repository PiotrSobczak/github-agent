package featureflag

import (
	"fmt"
	"regexp"
)

// Feature flags must contain at least 2 characters. Can only contain lowercase letters,
// digits, and '_'. They must start with a letter, and cannot end with '_'.
// Feature flag name would be used to construct the corresponding metadata key, so:
//   - Only characters allowed by grpc metadata keys can be used and uppercase letters
//     would be normalized to lowercase, see
//     https://pkg.go.dev/google.golang.org/grpc/metadata#New
//   - It is critical that feature flags don't contain a dash, because the client converts
//     dashes to underscores when converting a feature flag's name to the metadata key,
//     and vice versa. The name wouldn't round-trip in case it had underscores and must
//     thus use dashes instead.
var ffNameRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]$`)

type FeatureFlag struct {
	Name    string
	Default bool
}

type Set struct {
	ffs map[string]bool
}

func NewFeatureFlag(name string, defaultValue bool) *FeatureFlag {
	if !ffNameRegexp.MatchString(name) {
		panic(fmt.Errorf("invalid feature flag name %q, check the featureflag package for guidance on the feature flag names", name))
	}

	return &FeatureFlag{
		Name:    name,
		Default: defaultValue,
	}
}

func NewSet(ffs map[string]bool) Set {
	return Set{ffs: ffs}
}

func (s Set) IsEnabled(ff *FeatureFlag) bool {
	enabled, ok := s.ffs[ff.Name]
	if !ok {
		// we don't know about this feature flag,
		// thus we return the configured default
		return ff.Default
	}

	return enabled
}

func (s Set) IsDisabled(ff *FeatureFlag) bool {
	return !s.IsEnabled(ff)
}
