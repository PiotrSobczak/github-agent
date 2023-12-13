package mock_event_tracker

//go:generate mockgen.sh -destination "api.go" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v16/internal/module/event_tracker" "EventTrackerInterface,EventsInterface"
