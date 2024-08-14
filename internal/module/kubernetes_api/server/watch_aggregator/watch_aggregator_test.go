package watch_aggregator //nolint:stylecheck

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/bufbuild/protovalidate-go"
	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/httpz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/testing/mock_modshared"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/testing/mock_stdlib"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/testing/testhelpers"
	"go.uber.org/mock/gomock"
	"k8s.io/apimachinery/pkg/util/wait"
)

func TestWatchAggregator_RejectInvalidProtocol(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockResponseWriter := mock_stdlib.NewMockResponseWriterFlusher(ctrl)
	responseHeaders := http.Header{}
	mockConn := mock_stdlib.NewMockConn(ctrl)
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		mockResponseWriter.EXPECT().Header().Return(responseHeaders).AnyTimes(),
		mockResponseWriter.EXPECT().WriteHeader(http.StatusSwitchingProtocols),
		mockResponseWriter.EXPECT().Hijack().Return(mockConn, bufio.NewReadWriter(bufio.NewReader(mockConn), bufio.NewWriter(mockConn)), nil),
		mockResponseWriter.EXPECT().Header().Return(responseHeaders).AnyTimes(),
		mockConn.EXPECT().Write(matchClose(websocket.StatusProtocolError, fmt.Sprintf("protocol unspecified, please use the %q protocol", acceptedSubprotocolName))),
		mockConn.EXPECT().Close().AnyTimes(),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := createWatchRequest(t, ctx)
	r.Header.Set("Sec-Websocket-Protocol", "invalid-protocol")

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, func() (WebSocketInterface, error) {
		return WebSocketAccept(mockResponseWriter, r, []string{})
	}, fakeProxyRequest)

	// THEN
	assert.Nil(t, wa)
}

func TestWatchAggregator_AcceptWebSocket(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockResponseWriter := mock_stdlib.NewMockResponseWriterFlusher(ctrl)
	responseHeaders := http.Header{}
	mockConn := mock_stdlib.NewMockConn(ctrl)
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		mockResponseWriter.EXPECT().Header().Return(responseHeaders).AnyTimes(),
		mockResponseWriter.EXPECT().WriteHeader(http.StatusSwitchingProtocols),
		mockResponseWriter.EXPECT().Hijack().Return(mockConn, bufio.NewReadWriter(bufio.NewReader(mockConn), bufio.NewWriter(mockConn)), nil),
		mockResponseWriter.EXPECT().Header().Return(responseHeaders).AnyTimes(),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := createWatchRequest(t, ctx)

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, func() (WebSocketInterface, error) {
		return WebSocketAccept(mockResponseWriter, r, []string{})
	}, fakeProxyRequest)

	// THEN
	assert.NotNil(t, wa)
}

func TestWatchAggregator_ShutdownWithNoWatches(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-ctx.Done()
			return websocket.MessageText, nil, &websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: ""}
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func TestWatchAggregator_StartSingleWatch(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		// Start the watch
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "watch", "watchId": "any", "watchParams": {"version": "v1", "resource": "pods"}}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Shutdown
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-ctx.Done()
			return websocket.MessageText, nil, &websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: ""}
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	mockWatchFactory.EXPECT().new(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, log *slog.Logger, pr ProxyRequest, wr *WatchRequest, wrs watchResponseSender) (watchInterface, error) {
		mockWatch := NewMockwatchInterface(ctrl)
		mockWatch.EXPECT().handle().Do(func() {
			// we started the watch, so we can trigger the shutdown for the test
			auxCancel()
		})
		return mockWatch, nil
	})

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func TestWatchAggregator_ForwardWatchEvent(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		// Start the watch
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "watch", "watchId": "any", "watchParams": {"version": "v1", "resource": "pods"}}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Shutdown
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-ctx.Done()
			return websocket.MessageText, nil, &websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: ""}
		}),
	)

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	gomock.InOrder(
		mockWebSocket.EXPECT().Writer(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, mt websocket.MessageType) (io.WriteCloser, error) {
			mockWriter := mock_stdlib.NewMockWriteCloser(ctrl)
			mockWriter.EXPECT().Write(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				expectedWatchEvent := &watchEvent{
					WatchID: "any",
					Type:    "event",
					Event: &k8sWatchEvent{
						Type:   "ADDED",
						Object: nil,
					},
				}
				expected, err := json.Marshal(expectedWatchEvent)
				require.NoError(t, err)

				assert.Equal(t, expected, b)
				return len(expected), nil
			})
			mockWriter.EXPECT().Close().DoAndReturn(func() error {
				// we can now shutdown the test
				defer auxCancel()
				return nil
			})
			return mockWriter, nil
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	mockWatchFactory.EXPECT().new(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, log *slog.Logger, pr ProxyRequest, wr *WatchRequest, wrs watchResponseSender) (watchInterface, error) {
		mockWatch := NewMockwatchInterface(ctrl)
		mockWatch.EXPECT().handle().Do(func() {
			wrs.sendEvent("any", &k8sWatchEvent{
				Type:   "ADDED",
				Object: nil,
			})
			<-ctx.Done()
		})
		return mockWatch, nil
	})

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func TestWatchAggregator_Unwatch(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	waitUnwatch := make(chan struct{})

	gomock.InOrder(
		// Start the watch
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "watch", "watchId": "any", "watchParams": {"version": "v1", "resource": "pods"}}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Stop the watch
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-waitUnwatch
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "unwatch", "watchId": "any"}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Shutdown
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-ctx.Done()
			return websocket.MessageText, nil, &websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: ""}
		}),
	)

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	gomock.InOrder(
		mockWebSocket.EXPECT().Writer(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, mt websocket.MessageType) (io.WriteCloser, error) {
			mockWriter := mock_stdlib.NewMockWriteCloser(ctrl)
			mockWriter.EXPECT().Write(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				expectedWatchEvent := &watchEvent{
					WatchID: "any",
					Type:    "stop",
				}
				expected, err := json.Marshal(expectedWatchEvent)
				require.NoError(t, err)

				assert.Equal(t, expected, b)
				return len(expected), nil
			})
			mockWriter.EXPECT().Close().DoAndReturn(func() error {
				// we can now shutdown the test
				defer auxCancel()
				return nil
			})
			return mockWriter, nil
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	mockWatchFactory.EXPECT().new(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, log *slog.Logger, pr ProxyRequest, wr *WatchRequest, wrs watchResponseSender) (watchInterface, error) {
		mockWatch := NewMockwatchInterface(ctrl)
		mockWatch.EXPECT().handle().Do(func() {
			close(waitUnwatch)
			<-ctx.Done()
			wrs.sendStop("any")
		})
		return mockWatch, nil
	})

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func TestWatchAggregator_ErrorInvalidWatchType(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
		mockReader := mock_stdlib.NewMockReader(ctrl)
		mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
			d := []byte(`{"type": "invalid", "watchId": "any"}`)
			copy(b, d)
			return len(d), io.EOF
		})
		return websocket.MessageText, mockReader, nil
	})

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	gomock.InOrder(
		mockWebSocket.EXPECT().Writer(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, mt websocket.MessageType) (io.WriteCloser, error) {
			mockWriter := mock_stdlib.NewMockWriteCloser(ctrl)
			mockWriter.EXPECT().Write(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				expectedWatchEvent := &watchEvent{
					WatchID: "any",
					Type:    "error",
					Error: &watchError{
						Type:    watchRequestFailedErrorType,
						Message: `unknown watch type "invalid"`,
					},
				}
				expected, err := json.Marshal(expectedWatchEvent)
				require.NoError(t, err)

				assert.Equal(t, expected, b)
				return len(expected), nil
			})
			mockWriter.EXPECT().Close().DoAndReturn(func() error {
				// we can now shutdown the test
				defer auxCancel()
				return nil
			})
			return mockWriter, nil
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func TestWatchAggregator_ErrorStartWatchSameID(t *testing.T) {
	// GIVEN
	ctrl := gomock.NewController(t)
	mockAPI := mock_modshared.NewMockAPI(ctrl)
	mockWatchFactory := NewMockwatchFactory(ctrl)
	mockWebSocket := NewMockWebSocketInterface(ctrl)
	accept := func() (WebSocketInterface, error) { return mockWebSocket, nil }
	v, err := protovalidate.New()
	require.NoError(t, err)

	gomock.InOrder(
		// Start the watch
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "watch", "watchId": "any", "watchParams": {"version": "v1", "resource": "pods"}}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Start watch with same id
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			mockReader := mock_stdlib.NewMockReader(ctrl)
			mockReader.EXPECT().Read(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				d := []byte(`{"type": "watch", "watchId": "any", "watchParams": {"version": "v1", "resource": "deployments"}}`)
				copy(b, d)
				return len(d), io.EOF
			})
			return websocket.MessageText, mockReader, nil
		}),
		// Shutdown
		mockWebSocket.EXPECT().Reader(gomock.Any()).DoAndReturn(func(ctx context.Context) (websocket.MessageType, io.Reader, error) {
			<-ctx.Done()
			return websocket.MessageText, nil, &websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: ""}
		}),
	)

	auxCtx, auxCancel := context.WithCancel(context.Background())
	defer auxCancel()

	gomock.InOrder(
		mockWebSocket.EXPECT().Writer(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, mt websocket.MessageType) (io.WriteCloser, error) {
			mockWriter := mock_stdlib.NewMockWriteCloser(ctrl)
			mockWriter.EXPECT().Write(gomock.Any()).DoAndReturn(func(b []byte) (int, error) {
				expectedWatchEvent := &watchEvent{
					WatchID: "any",
					Type:    "error",
					Error: &watchError{
						Type:    watchRequestFailedErrorType,
						Message: "a watch with this id is already registered, stop it before starting a new one with the same id",
					},
				}
				expected, err := json.Marshal(expectedWatchEvent)
				require.NoError(t, err)

				assert.Equal(t, expected, b)
				return len(expected), nil
			})
			mockWriter.EXPECT().Close().DoAndReturn(func() error {
				// we can now shutdown the test
				defer auxCancel()
				return nil
			})
			return mockWriter, nil
		}),
		mockWebSocket.EXPECT().Close(gomock.Any(), gomock.Any()),
	)

	mockWatchFactory.EXPECT().new(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, log *slog.Logger, pr ProxyRequest, wr *WatchRequest, wrs watchResponseSender) (watchInterface, error) {
		mockWatch := NewMockwatchInterface(ctrl)
		mockWatch.EXPECT().handle().Do(func() {
			<-ctx.Done()
		})
		return mockWatch, nil
	})

	// WHEN
	wa := newWatchAggregator(mockWatchFactory, testhelpers.NewLogger(t), mockAPI, v, accept, fakeProxyRequest)
	require.NotNil(t, wa)

	var wg wait.Group
	defer wg.Wait()

	wg.StartWithContext(auxCtx, wa.Handle)
}

func fakeProxyRequest(http.ResponseWriter, *http.Request) (*grpctool.ErrResp, bool) {
	return nil, false
}

func createWatchRequest(t *testing.T, ctx context.Context) *http.Request {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "/watch", http.NoBody)
	require.NoError(t, err)
	key := make([]byte, 16)
	_, err = rand.Read(key)
	require.NoError(t, err)
	r.Header.Set(httpz.UpgradeHeader, "websocket")
	r.Header.Set(httpz.ConnectionHeader, "upgrade")
	r.Header.Set("Sec-WebSocket-Version", "13")
	r.Header.Set("Sec-WebSocket-Key", base64.StdEncoding.EncodeToString(key))
	r.Header.Add("Sec-Websocket-Protocol", acceptedSubprotocolName)
	return r
}

const (
	websocketCloseOpCode byte = 8
	websocketFin         byte = 1 << 7
)

type closeMatcher struct {
	statusCode websocket.StatusCode
	reason     string
}

func (m closeMatcher) String() string {
	return string(m.bytes())
}

func (m closeMatcher) bytes() []byte {
	// see https://datatracker.ietf.org/doc/html/rfc6455#section-5.2
	buf := make([]byte, 4+len(m.reason))
	buf[0] = websocketFin | websocketCloseOpCode
	buf[1] = byte(2 + len(m.reason))
	binary.BigEndian.PutUint16(buf[2:], uint16(m.statusCode))
	copy(buf[4:], []byte(m.reason))
	return buf
}

func (m closeMatcher) Matches(v any) bool {
	actual := v.([]byte)
	expected := m.bytes()

	return bytes.Equal(actual, expected)
}

func matchClose(statusCode websocket.StatusCode, reason string) gomock.Matcher {
	return closeMatcher{statusCode, reason}
}
