package kasapp

import (
	"bytes"
	"errors"
	"log/slog"
	"path"
	"runtime/debug"
	"runtime/pprof"
	"time"

	"github.com/getsentry/sentry-go"
)

type stacktraceCollector struct {
	log          *slog.Logger
	hub          *sentry.Hub
	interval     time.Duration
	start        time.Time
	k8sProxyPath []byte
}

func startStacktraceCollector(log *slog.Logger, hub *sentry.Hub, interval time.Duration) {
	var gomodPath string
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		// we should always have the build info available, but lets still account for it.
		// It's not a big deal if the path is not available, the kubernetes_api module path
		// should be unique enough already.
		gomodPath = buildInfo.Main.Path
	}
	k8sProxyPath := path.Join(gomodPath, "internal/module/kubernetes_api/server.(*kubernetesAPIProxy).proxy")

	s := &stacktraceCollector{
		log:          log,
		hub:          hub,
		interval:     interval,
		start:        time.Now().UTC(),
		k8sProxyPath: []byte(k8sProxyPath),
	}
	s.Start()
}

func (s *stacktraceCollector) Start() {
	time.AfterFunc(s.interval, s.capture)
}

func (s *stacktraceCollector) capture() {
	defer s.Start() // restart for periodic capturing

	var b bytes.Buffer
	_ = pprof.Lookup("goroutine").WriteTo(&b, 1)
	goroutines := b.Bytes()

	if bytes.Contains(goroutines, s.k8sProxyPath) {
		s.log.Debug("Captured goroutines that contained frames of the Kubernetes API proxy module which are expected. Not sending goroutines to Sentry")
		return
	}

	delayedBySec := time.Since(s.start) / time.Second
	s.log.Warn("Capturing goroutines because of delayed shutdown", slog.Time("start", s.start), slog.Int64("delayed_by_sec", int64(delayedBySec)))

	e := sentry.NewEvent()
	e.Level = sentry.LevelWarning
	e.SetException(errors.New("delayed shutdown"), -1)
	e.Attachments = []*sentry.Attachment{
		{
			Filename:    "goroutines.txt",
			ContentType: "text/plain",
			Payload:     goroutines,
		},
	}
	e.Extra = map[string]any{
		"start":          s.start,
		"delayed_by_sec": delayedBySec,
	}
	s.hub.CaptureEvent(e)
}
