//go:build generate_mocks

package kas

//go:generate mockgen.sh  -destination "mock_for_test.go" -package "kas" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/cmd/kas" "SentryHub"
