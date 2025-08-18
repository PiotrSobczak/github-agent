//go:build generate_mocks

package mock_event_tracker

//go:generate mockgen.sh -destination "api.go" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/event_tracker" "EventTrackerInterface,EventsInterface"
