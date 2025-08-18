//go:build generate_mocks

package flow

//go:generate mockgen.sh -source "event_handler_context.go" -destination "event_handler_context_mock_for_test.go" -package "flow"

//go:generate mockgen.sh -source "builtins.go" -destination "builtins_mock_for_test.go" -package "flow"
