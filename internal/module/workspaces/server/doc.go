//go:build generate_mocks

package server

//go:generate mockgen.sh -source "auth_store.go" -destination "auth_store_mock_for_test.go" -package "server"
