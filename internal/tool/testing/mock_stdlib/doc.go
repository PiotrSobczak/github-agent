//go:build generate_mocks

// Package mock_stdlib contains Go standard library mocks
package mock_stdlib

//go:generate mockgen.sh -destination "net_http_custom.go" -package "mock_stdlib" "gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/mock_stdlib" "ResponseWriterFlusher"

//go:generate mockgen.sh -destination "net.go" -package "mock_stdlib" "net" "Conn"

//go:generate mockgen.sh -destination "net_http.go" -package "mock_stdlib" "net/http" "RoundTripper"

//go:generate mockgen.sh -destination "io.go" -package "mock_stdlib" "io" "Reader,WriteCloser"
