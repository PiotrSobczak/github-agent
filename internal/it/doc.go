//go:build generate_mocks

package it

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock_for_test.go" -package "it"
