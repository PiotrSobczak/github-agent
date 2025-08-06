package featureflag

var (
	// K8sAPIProxyResponseHeaderAllowlist defines if the allowlist should be used to filter Kubernetes API proxy response headers
	// Definition: https://gitlab.com/gitlab-org/gitlab/-/blob/master/config/feature_flags/undefined/kas_k8s_api_proxy_response_header_allowlist.yml
	K8sAPIProxyResponseHeaderAllowlist = NewFeatureFlag(
		"k8s_api_proxy_response_header_allowlist",
		false,
	)
)
