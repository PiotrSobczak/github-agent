//go:build generate_mocks

package agent

//go:generate mockgen.sh -source "profiler_runner.go" -destination "mock_profiler_runner_test.go" -package "agent" "ProfilerRunner"
