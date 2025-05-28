package agent_registrar //nolint:staticcheck

import "time"

const (
	ModuleName              = "agent_registrar"
	RegisterAttemptInterval = 5 * time.Minute
)
