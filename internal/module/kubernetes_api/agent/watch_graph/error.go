package watch_graph //nolint:stylecheck

type ErrorCode byte

const (
	_ ErrorCode = iota
	InvalidArgument
	Unavailable
	InternalError
)

type Error struct {
	Message string
	Code    ErrorCode
}
