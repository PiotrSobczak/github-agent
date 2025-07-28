package featureflag

var (
	// Dummy is a feature flag for demonstration and testing purposes.
	Dummy = NewFeatureFlag(
		"dummy",
		false,
	)
)
