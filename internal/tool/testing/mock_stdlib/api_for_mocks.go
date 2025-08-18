package mock_stdlib

import (
	"net/http"
)

type ResponseWriterFlusher interface {
	http.ResponseWriter
	http.Flusher
	http.Hijacker
}
