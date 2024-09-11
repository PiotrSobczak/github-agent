package nettool

import (
	"net"
	"sync"
)

var (
	_ net.Listener = (*OnceCloseListener)(nil)
)

// OnceCloseListener wraps a net.Listener, protecting it from
// multiple Close calls.
type OnceCloseListener struct {
	net.Listener
	once     sync.Once
	closeErr error
}

func (oc *OnceCloseListener) Close() error {
	oc.once.Do(oc.close)
	return oc.closeErr
}

func (oc *OnceCloseListener) close() {
	oc.closeErr = oc.Listener.Close()
}
