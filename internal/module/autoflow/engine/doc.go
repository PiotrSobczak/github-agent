//go:build generate_mocks

package engine

//go:generate mockgen.sh -source "rate_limiter.go" -destination "rate_limiter_mock_for_test.go" -package "engine"
