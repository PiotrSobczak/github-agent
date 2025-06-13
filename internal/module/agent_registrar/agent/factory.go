package agent

import (
	"time"
)

const (
	RegisterInitBackoff   = 10 * time.Second
	RegisterMaxBackoff    = 5 * time.Minute
	RegisterResetDuration = 10 * time.Minute
	RegisterBackoffFactor = 2.0
	RegisterJitter        = 5.0
)
