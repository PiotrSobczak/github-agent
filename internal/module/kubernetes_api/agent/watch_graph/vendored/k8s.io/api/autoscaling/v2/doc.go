//go:build generate_no_junk_types

package v2

//go:generate no_junk.sh -config-file no_junk_config.json -output-file autoscaling_v2.no_junk.go -output-pkg gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/module/kubernetes_api/agent/watch_graph/vendored/k8s.io/api/autoscaling/v2
