package gitlab

import (
	"net/http"
	"strconv"
	"strings"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/featureflag"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/httpz"
)

func WithFeatureFlags(s *featureflag.Set) ResponseHeaderHandler {
	return func(h http.Header) {
		var ffs map[string]bool
		for v := range httpz.HeaderValues(h, httpz.GitlabFeatureFlagHeader) {
			name, value, found := strings.Cut(v, "=")
			if !found {
				continue
			}

			b, err := strconv.ParseBool(value)
			if err != nil {
				continue // we fallback to the default
			}
			if ffs == nil {
				ffs = make(map[string]bool)
			}
			ffs[name] = b
		}
		*s = featureflag.NewSet(ffs)
	}
}
