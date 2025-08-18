//go:build generate_mocks

package server

//go:generate mockgen.sh -destination "keyfunc_mock_test.go" -package "server" "github.com/MicahParks/keyfunc/v3" "Keyfunc"
