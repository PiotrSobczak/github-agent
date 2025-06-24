package agent_tracker //nolint:staticcheck

import (
	"context"
	"errors"
	"iter"
	"testing"
	"time"

	"buf.build/go/protovalidate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/redistool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/matcher"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/mock_redis"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/mock_tool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/testhelpers"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/tool/testing/testlogger"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/pkg/entity"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	_ ExpiringRegisterer          = &RedisTracker{}
	_ Querier                     = &RedisTracker{}
	_ Tracker                     = &RedisTracker{}
	_ ConnectedAgentkInfoCallback = (&ConnectedAgentkInfoCollector{}).Collect
)

func TestGC_HappyPath(t *testing.T) {
	r, connectedAgents, byAgentID, byProjectID, agentVersions, connectionsByAgentVersion, _, _ := setupTracker(t)

	wasCalled1 := false
	wasCalled2 := false
	wasCalled3 := false
	wasCalled4 := false
	wasCalled5 := false
	wasCalled6 := false

	connectedAgents.EXPECT().
		GC().
		Return(func(_ context.Context) (int, error) {
			wasCalled3 = true
			return 3, nil
		})

	byAgentID.EXPECT().
		GC().
		Return(func(_ context.Context) (int, error) {
			wasCalled2 = true
			return 2, nil
		})

	byProjectID.EXPECT().
		GC().
		Return(func(_ context.Context) (int, error) {
			wasCalled1 = true
			return 1, nil
		})

	gomock.InOrder(
		agentVersions.EXPECT().
			GC().
			Return(func(_ context.Context) (int, error) {
				wasCalled6 = true
				return 4, nil
			}),
		agentVersions.EXPECT().
			Scan(gomock.Any(), agentVersionKey).
			DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
				return func(yield func(redistool.ScanEntry, error) bool) {
					wasCalled4 = true
					yield(redistool.ScanEntry{RawHashKey: "v16.9.0"}, nil)
				}
			}),
		connectionsByAgentVersion.EXPECT().
			GCFor([]string{"v16.9.0"}).
			Return(func(_ context.Context) (int, error) {
				wasCalled5 = true
				return 5, nil
			}),
	)

	assert.Equal(t, 1+2+3+4+5, r.runGC(context.Background()))
	assert.True(t, wasCalled1)
	assert.True(t, wasCalled2)
	assert.True(t, wasCalled3)
	assert.True(t, wasCalled4)
	assert.True(t, wasCalled5)
	assert.True(t, wasCalled6)
}

func TestGC_AllCalledOnError(t *testing.T) {
	r, connectedAgents, byAgentID, byProjectID, agentVersions, connectionsByAgentVersion, rep, _ := setupTracker(t)

	wasCalled1 := false
	wasCalled2 := false
	wasCalled3 := false
	wasCalled4 := false
	wasCalled5 := false
	wasCalled6 := false

	gomock.InOrder(
		connectedAgents.EXPECT().
			GC().
			Return(func(_ context.Context) (int, error) {
				wasCalled3 = true
				return 3, errors.New("err3")
			}),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Failed to GC data in connected_agents Redis hash", matcher.ErrorEq("err3")),
	)

	gomock.InOrder(
		byAgentID.EXPECT().
			GC().
			Return(func(_ context.Context) (int, error) {
				wasCalled2 = true
				return 2, errors.New("err2")
			}),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Failed to GC data in connections_by_agent_id Redis hash", matcher.ErrorEq("err2")),
	)

	gomock.InOrder(
		byProjectID.EXPECT().
			GC().
			Return(func(_ context.Context) (int, error) {
				wasCalled1 = true
				return 1, errors.New("err1")
			}),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Failed to GC data in connections_by_project_id Redis hash", matcher.ErrorEq("err1")),
	)

	err4 := errors.New("err4")
	err5 := errors.New("err5")
	gomock.InOrder(
		agentVersions.EXPECT().
			GC().
			Return(func(_ context.Context) (int, error) {
				wasCalled6 = true
				return 4, nil
			}),
		agentVersions.EXPECT().
			Scan(gomock.Any(), agentVersionKey).
			DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
				return func(yield func(redistool.ScanEntry, error) bool) {
					wasCalled4 = true
					if !yield(redistool.ScanEntry{RawHashKey: "v16.9.0"}, nil) {
						return
					}
					yield(redistool.ScanEntry{}, err4)
				}
			}),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "getAgentVersions: failed to scan redis hash", err4),
		connectionsByAgentVersion.EXPECT().
			GCFor([]string{"v16.9.0"}).
			Return(func(_ context.Context) (int, error) {
				wasCalled5 = true
				return 5, err5
			}),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Failed to GC data in connections_by_agent_version Redis hash", err5),
	)

	assert.Equal(t, 1+2+3+4+5, r.runGC(context.Background()))
	assert.True(t, wasCalled1)
	assert.True(t, wasCalled2)
	assert.True(t, wasCalled3)
	assert.True(t, wasCalled4)
	assert.True(t, wasCalled5)
	assert.True(t, wasCalled6)
}

func TestGetConnectionsByProjectID_HappyPath(t *testing.T) {
	r, _, _, byProjectID, _, _, _, info := setupTracker(t)
	infoBytes, err := proto.Marshal(info)
	require.NoError(t, err)
	byProjectID.EXPECT().
		Scan(gomock.Any(), info.ProjectId).
		DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
			return func(yield func(redistool.ScanEntry, error) bool) {
				keepGoing := yield(redistool.ScanEntry{RawHashKey: "k2", Value: infoBytes}, nil)
				assert.True(t, keepGoing)
			}
		})
	var cbCalled int
	err = r.GetConnectionsByProjectID(context.Background(), info.ProjectId, func(i *ConnectedAgentkInfo) (done bool, err error) {
		cbCalled++
		matcher.AssertProtoEqual(t, i, info)
		return false, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, cbCalled)
}

func TestGetConnectionsByProjectID_ScanError(t *testing.T) {
	r, _, _, byProjectID, _, _, rep, info := setupTracker(t)
	gomock.InOrder(
		byProjectID.EXPECT().
			Scan(gomock.Any(), info.ProjectId).
			DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
				return func(yield func(redistool.ScanEntry, error) bool) {
					keepGoing := yield(redistool.ScanEntry{}, errors.New("intended error"))
					assert.True(t, keepGoing) // ignores error to keep going
				}
			}),
		byProjectID.EXPECT().
			GetName().
			Return("connections_by_project_id"),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Redis connections_by_project_id hash scan", matcher.ErrorEq("intended error")),
	)
	err := r.GetConnectionsByProjectID(context.Background(), info.ProjectId, func(i *ConnectedAgentkInfo) (done bool, err error) {
		require.FailNow(t, "unexpected call")
		return false, nil
	})
	require.NoError(t, err)
}

func TestGetConnectionsByProjectID_UnmarshalError(t *testing.T) {
	r, _, _, byProjectID, _, _, rep, info := setupTracker(t)
	gomock.InOrder(
		byProjectID.EXPECT().
			Scan(gomock.Any(), info.ProjectId).
			DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
				return func(yield func(redistool.ScanEntry, error) bool) {
					keepGoing := yield(redistool.ScanEntry{RawHashKey: "k2", Value: []byte{1, 2, 3}}, nil) // invalid bytes
					assert.True(t, keepGoing)                                                              // ignores error to keep going
				}
			}),
		byProjectID.EXPECT().
			GetName().
			Return("connections_by_project_id"),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Redis connections_by_project_id hash scan: proto.Unmarshal(ConnectedAgentkInfo)", matcher.ErrorIs(proto.Error)),
	)
	err := r.GetConnectionsByProjectID(context.Background(), info.ProjectId, func(i *ConnectedAgentkInfo) (done bool, err error) {
		require.FailNow(t, "unexpected call")
		return false, nil
	})
	require.NoError(t, err)
}

func TestGetAgentkConnectionsByID_HappyPath(t *testing.T) {
	r, _, byAgentID, _, _, _, _, info := setupTracker(t)
	infoBytes, err := proto.Marshal(info)
	require.NoError(t, err)
	byAgentID.EXPECT().
		Scan(gomock.Any(), info.AgentId).
		DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
			return func(yield func(redistool.ScanEntry, error) bool) {
				keepGoing := yield(redistool.ScanEntry{RawHashKey: "k2", Value: infoBytes}, nil)
				assert.True(t, keepGoing)
			}
		})
	var cbCalled int
	agentKey := api.AgentKey{
		ID:   info.AgentId,
		Type: api.AgentTypeKubernetes,
	}
	err = r.GetAgentkConnectionsByID(context.Background(), agentKey.ID, func(i *ConnectedAgentkInfo) (done bool, err error) {
		cbCalled++
		matcher.AssertProtoEqual(t, i, info)
		return false, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, cbCalled)
}

func TestGetAgentkConnectionsByID_ScanError(t *testing.T) {
	r, _, byAgentID, _, _, _, rep, info := setupTracker(t)
	gomock.InOrder(
		byAgentID.EXPECT().
			Scan(gomock.Any(), info.AgentId).
			DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
				return func(yield func(redistool.ScanEntry, error) bool) {
					keepGoing := yield(redistool.ScanEntry{}, errors.New("intended error"))
					assert.True(t, keepGoing) // ignores error to keep going
				}
			}),
		byAgentID.EXPECT().
			GetName().
			Return("connections_by_agent_id"),
		rep.EXPECT().
			HandleProcessingError(gomock.Any(), gomock.Any(), "Redis connections_by_agent_id hash scan", matcher.ErrorEq("intended error")),
	)
	agentKey := api.AgentKey{
		ID:   info.AgentId,
		Type: api.AgentTypeKubernetes,
	}
	err := r.GetAgentkConnectionsByID(context.Background(), agentKey.ID, func(i *ConnectedAgentkInfo) (done bool, err error) {
		require.FailNow(t, "unexpected call")
		return false, nil
	})
	require.NoError(t, err)
}

func TestGetAgentkConnectionsByID_UnmarshalError(t *testing.T) {
	r, _, byAgentID, _, _, _, rep, info := setupTracker(t)
	byAgentID.EXPECT().
		Scan(gomock.Any(), info.AgentId).
		DoAndReturn(func(ctx context.Context, key int64) iter.Seq2[redistool.ScanEntry, error] {
			return func(yield func(redistool.ScanEntry, error) bool) {
				keepGoing := yield(redistool.ScanEntry{RawHashKey: "k2", Value: []byte{1, 2, 3}}, nil) // invalid bytes
				assert.True(t, keepGoing)                                                              // ignores error to keep going

			}
		})
	byAgentID.EXPECT().
		GetName().
		Return("connections_by_agent_id")
	rep.EXPECT().
		HandleProcessingError(gomock.Any(), gomock.Any(), "Redis connections_by_agent_id hash scan: proto.Unmarshal(ConnectedAgentkInfo)", matcher.ErrorIs(proto.Error))
	agentKey := api.AgentKey{
		ID:   info.AgentId,
		Type: api.AgentTypeKubernetes,
	}
	err := r.GetAgentkConnectionsByID(context.Background(), agentKey.ID, func(i *ConnectedAgentkInfo) (done bool, err error) {
		require.FailNow(t, "unexpected call")
		return false, nil
	})
	require.NoError(t, err)
}

func TestGetConnectedAgentsCount_HappyPath(t *testing.T) {
	r, connectedAgents, _, _, _, _, _, _ := setupTracker(t)
	connectedAgents.EXPECT().
		Len(gomock.Any(), connectedAgentsKey).
		Return(int64(1), nil)
	size, err := r.GetConnectedAgentsCount(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 1, size)
}

func TestGetConnectedAgentsCount_LenError(t *testing.T) {
	r, connectedAgents, _, _, _, _, _, _ := setupTracker(t)
	connectedAgents.EXPECT().
		Len(gomock.Any(), connectedAgentsKey).
		Return(int64(0), errors.New("intended error"))
	size, err := r.GetConnectedAgentsCount(context.Background())
	require.Error(t, err)
	assert.Zero(t, size)
}

func TestRedisTracker_Unregister(t *testing.T) {
	// GIVEN
	r, connectedAgents, connectionsByAgentID, connectionsByProjectID, agentVersions, connectionsByAgentVersion, _, _ := setupTracker(t)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	testAgentVersion := "any"
	testConnectionID := int64(123456789)
	info := &DisconnectAgentkInfo{
		AgentMeta: &entity.AgentkMeta{
			Version: testAgentVersion,
		},
		ConnectionId: testConnectionID,
		AgentId:      testhelpers.AgentkKey1.ID,
		ProjectId:    testhelpers.ProjectID,
	}

	// EXPECTS
	connectedAgents.EXPECT().DelEX(gomock.Any(), connectedAgentsKey, testhelpers.AgentkKey1.ID)
	connectionsByAgentID.EXPECT().DelEX(gomock.Any(), testhelpers.AgentkKey1.ID, testConnectionID)
	connectionsByProjectID.EXPECT().DelEX(gomock.Any(), testhelpers.ProjectID, testConnectionID)
	agentVersions.EXPECT().DelEX(gomock.Any(), agentVersionKey, testAgentVersion)
	connectionsByAgentVersion.EXPECT().DelEX(gomock.Any(), testAgentVersion, testConnectionID)

	// WHEN
	err := r.Unregister(ctx, info)

	// THEN
	require.NoError(t, err)
}

func setupTracker(t *testing.T) (*RedisTracker, *mock_redis.MockExpiringHash[int64, int64],
	*mock_redis.MockExpiringHash[int64, int64], *mock_redis.MockExpiringHash[int64, int64],
	*mock_redis.MockExpiringHash[int64, string], *mock_redis.MockExpiringHash[string, int64],
	*mock_tool.MockErrReporter, *ConnectedAgentkInfo) {
	ctrl := gomock.NewController(t)
	rep := mock_tool.NewMockErrReporter(ctrl)
	connectedAgents := mock_redis.NewMockExpiringHash[int64, int64](ctrl)
	byAgentID := mock_redis.NewMockExpiringHash[int64, int64](ctrl)
	byProjectID := mock_redis.NewMockExpiringHash[int64, int64](ctrl)
	agentVersions := mock_redis.NewMockExpiringHash[int64, string](ctrl)
	connectionsByAgentVersion := mock_redis.NewMockExpiringHash[string, int64](ctrl)
	v, err := protovalidate.New()
	require.NoError(t, err)

	tr := &RedisTracker{
		log:                       testlogger.New(t),
		errRep:                    rep,
		validator:                 v,
		gcPeriod:                  time.Minute,
		connectionsByAgentID:      byAgentID,
		connectionsByProjectID:    byProjectID,
		connectedAgents:           connectedAgents,
		agentVersions:             agentVersions,
		connectionsByAgentVersion: connectionsByAgentVersion,
	}
	return tr, connectedAgents, byAgentID, byProjectID, agentVersions, connectionsByAgentVersion, rep, connInfo()
}

func connInfo() *ConnectedAgentkInfo {
	return &ConnectedAgentkInfo{
		AgentMeta: &entity.AgentkMeta{
			Version:      "v1.2.3",
			GitRef:       "0123456789abcdef0123456789abcdef00000000",
			PodNamespace: "ns",
			PodName:      "name",
		},
		ConnectedAt:  timestamppb.Now(),
		ConnectionId: 123,
		AgentId:      345,
		ProjectId:    456,
	}
}
