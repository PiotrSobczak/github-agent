package watch_graph //nolint:staticcheck
import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	InfSyncFailedWarnType          = "INFORMER_SYNC_FAILED"
	DiscoFailedWarnType            = "DISCOVERY_FAILED"
	NamespaceListFailedWarnType    = "NAMESPACE_LIST_FAILED"
	ObjectProcessingFailedWarnType = "OBJECT_PROCESSING_FAILED"
	InternalErrorWarnType          = "INTERNAL_ERROR"
)

type Warning struct {
	Type       string
	Message    string
	Attributes map[string]any
}

func NewObjectProcessingWarning(gvr schema.GroupVersionResource, namespace, name, message string) Warning {
	attrs := map[string]any{
		"g": gvr.Group,
		"v": gvr.Version,
		"r": gvr.Resource,
		"n": name,
	}
	if namespace != "" {
		attrs["ns"] = namespace
	}
	return Warning{
		Type:       ObjectProcessingFailedWarnType,
		Message:    message,
		Attributes: attrs,
	}
}
