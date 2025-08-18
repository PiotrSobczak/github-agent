//go:build generate_mocks

package mock_agent2kas_router

//go:generate mockgen.sh -source "../../../module/agent2kas_tunnel/router/registry.go" -destination "registry.go" -package "mock_agent2kas_router"

//go:generate mockgen.sh -source "../../../module/agent2kas_tunnel/router/tracker.go" -destination "tracker.go" -package "mock_agent2kas_router"
