//go:build generate_mocks

package agent

//go:generate mockgen.sh -source "api_for_mocks.go" -destination "mock_for_test.go" -package "agent"

//go:generate mockgen.sh -source "reconcile_trigger.go" -destination "mock_reconciler_trigger_for_test.go" -package "agent"

//go:generate mockgen.sh -source "client.go" -destination "mock_client_for_test.go" -package "agent"

//go:generate mockgen.sh -source "../rpc/rpc_grpc.pb.go" -destination "mock_rpc_for_test.go" -package "agent"

//go:generate mockgen.sh -source "module.go" -destination "mock_module_for_test.go" -package "agent"
