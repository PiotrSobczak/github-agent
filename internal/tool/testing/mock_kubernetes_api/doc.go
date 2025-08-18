//go:build generate_mocks

package mock_kubernetes_api

//go:generate mockgen.sh -source "../../../module/kubernetes_api/rpc/rpc_grpc.pb.go" -destination "rpc.go" -package "mock_kubernetes_api"

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock.go" -package "mock_kubernetes_api"
