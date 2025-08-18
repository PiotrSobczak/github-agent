//go:build generate_mocks

package mock_tunnel_rpc

//go:generate mockgen.sh -source "../../../tunnel/rpc/rpc_grpc.pb.go" -destination "rpc.go" -package "mock_tunnel_rpc" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tunnel/rpc" "ReverseTunnel_ConnectServer,ReverseTunnel_ConnectClient,ReverseTunnelClient"

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock.go" -package "mock_tunnel_rpc"
