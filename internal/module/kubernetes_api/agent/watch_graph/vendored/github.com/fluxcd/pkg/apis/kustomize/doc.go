//go:build generate_no_junk_types

package kustomize

//go:generate no_junk.sh -config-file no_junk_config.json -output-file kustomize.no_junk.go -output-pkg gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/github.com/fluxcd/pkg/apis/kustomize
