package featureflag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeatureFlag_NewFeatureFlag(t *testing.T) {
	// WHEN
	ff := NewFeatureFlag("valid_name", false)

	// THEN
	assert.NotNil(t, ff)
}

func TestFeatureFlag_NewFeatureFlag_InvalidName(t *testing.T) {
	// THEN
	assert.PanicsWithError(t, "invalid feature flag name \"invalid-name\", check the featureflag package for guidance on the feature flag names", func() {
		// WHEN
		NewFeatureFlag("invalid-name", false)
	})
}

func TestSet_IsEnabled(t *testing.T) {
	// GIVEN
	tests := []struct {
		name              string
		set               Set
		ff                *FeatureFlag
		expectedIsEnabled bool
	}{
		{
			name: "empty set, feature flag missing returns default",
			set:  NewSet(nil),
			ff: &FeatureFlag{
				Name:    "dummy",
				Default: true,
			},
			expectedIsEnabled: true,
		},
		{
			name: "feature flag missing returns default",
			set: NewSet(map[string]bool{
				"another": false,
			}),
			ff: &FeatureFlag{
				Name:    "dummy",
				Default: true,
			},
			expectedIsEnabled: true,
		},
		{
			name: "feature flag enabled",
			set: NewSet(map[string]bool{
				"dummy": true,
			}),
			ff: &FeatureFlag{
				Name:    "dummy",
				Default: false,
			},
			expectedIsEnabled: true,
		},
		{
			name: "feature flag disabled",
			set: NewSet(map[string]bool{
				"dummy": false,
			}),
			ff: &FeatureFlag{
				Name:    "dummy",
				Default: true,
			},
			expectedIsEnabled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// WHEN
			actualIsEnabled := tt.set.IsEnabled(tt.ff)
			actualIsDisabled := tt.set.IsDisabled(tt.ff)

			// THEN
			assert.Equal(t, tt.expectedIsEnabled, actualIsEnabled)
			assert.Equal(t, actualIsEnabled, !actualIsDisabled)
		})
	}
}
