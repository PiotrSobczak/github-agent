package fieldz

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
)

const (
	AgentKeyFieldName        = "agent_key"
	LastConnectedAtFieldName = "recently_connected_at"
	SecondsAgoFieldName      = "seconds_ago"
	AttributesFieldName      = "attrs"
	ResponseHeadersFieldName = "header_name"

	// maxResponseHeaders defines the maximum number of response headers to allow.
	maxResponseHeaders = 20
	// responseHeaderFieldPrefix defines a prefix for all header keys.
	responseHeaderFieldPrefix = "header_"
)

// Field represents a single key value pair for logging and error tracking purposes.
type Field struct {
	Key   string
	Value any
}

func (f *Field) IsEmpty() bool {
	return f.Key == "" && f.Value == nil
}

func New(key string, value any) Field {
	return Field{Key: key, Value: value}
}

func ToMap(fields []Field) map[string]any {
	m := make(map[string]any, len(fields))
	for _, field := range fields {
		if field.IsEmpty() {
			continue
		}
		m[field.Key] = field.Value
	}
	return m
}

func AgentKey(agentKey api.AgentKey) Field {
	return Field{Key: AgentKeyFieldName, Value: agentKey}
}

func LastConnectedAt(timestamp time.Time) Field {
	return Field{Key: LastConnectedAtFieldName, Value: timestamp.UTC()}
}

func SecondsAgo(duration time.Duration) Field {
	return Field{Key: SecondsAgoFieldName, Value: duration}
}

func Attributes(attrs map[string]any) Field {
	if len(attrs) == 0 {
		return Field{}
	}
	var dataStr string
	data, err := json.Marshal(attrs)
	if err != nil {
		dataStr = err.Error()
	} else {
		dataStr = string(data)
	}
	return Field{Key: AttributesFieldName, Value: dataStr}
}

func ResponseHeaders(h http.Header) []Field {
	if len(h) == 0 {
		return nil
	}

	fs := make([]Field, 0, min(len(h), maxResponseHeaders))
	for k, v := range h {
		if len(fs) >= maxResponseHeaders {
			break
		}

		fs = append(fs, Field{Key: fmt.Sprintf("%s%s", responseHeaderFieldPrefix, k), Value: v})
	}
	return fs
}
