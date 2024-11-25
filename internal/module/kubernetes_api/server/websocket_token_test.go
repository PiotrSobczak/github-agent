package server

import (
	"testing"

	"github.com/bufbuild/protovalidate-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/jwttool"
)

func TestWebSocketToken_SuccessfulGenerateVerify(t *testing.T) {
	// GIVEN
	wt := setup(t, "test")
	testAgentID := int64(42)
	testImpConfig := &rpc.ImpersonationConfig{
		Username: "any-username",
		Groups:   []string{"any-group"},
		Uid:      "any-uid",
	}

	// WHEN
	token, err := wt.generate("any-url", "any-origin", testAgentID, testImpConfig)
	require.NoError(t, err)
	agentID, impConfig, err := wt.verify(token, "any-url", "any-origin")
	require.NoError(t, err)

	// THEN
	assert.Equal(t, testAgentID, agentID)
	assert.EqualExportedValues(t, testImpConfig, impConfig)
}

func TestWebSocketToken_InvalidToken(t *testing.T) {
	// GIVEN
	wt := setup(t, "test")

	tests := []struct {
		name            string
		generateURL     string
		generateOrigin  string
		generateAgentID int64
		verifyURL       string
		verifyOrigin    string
		expectedError   string
	}{
		{
			name:            "wrong url (used as subject)",
			generateURL:     "some-url",
			generateAgentID: 42,
			verifyURL:       "another-url",
			expectedError:   "token has invalid claims: token has invalid subject",
		},
		{
			name:            "wrong origin (used as audience)",
			generateOrigin:  "some-origin",
			generateAgentID: 42,
			verifyOrigin:    "another-origin",
			expectedError:   "token has invalid claims: token has invalid audience",
		},
		{
			name:            "invalid agent id",
			generateAgentID: 0,
			expectedError:   "token has invalid claims: validation error:\n - agent_id: value must be greater than 0 [int64.gt]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testImpConfig := &rpc.ImpersonationConfig{
				Username: "any-username",
				Groups:   []string{"any-group"},
				Uid:      "any-uid",
			}

			// WHEN
			token, err := wt.generate(tt.generateURL, tt.generateOrigin, tt.generateAgentID, testImpConfig)
			require.NoError(t, err)
			_, _, err = wt.verify(token, tt.verifyURL, tt.verifyOrigin)

			// THEN
			assert.EqualError(t, err, tt.expectedError)
		})
	}
}

func TestWebSocketToken_InvalidSignature(t *testing.T) {
	// GIVEN
	wtGenerate := setup(t, "some-secret")
	wtVerify := setup(t, "another-secret")

	// WHEN
	token, err := wtGenerate.generate("any-url", "any-origin", 42, nil)
	require.NoError(t, err)
	_, _, err = wtVerify.verify(token, "any-url", "any-origin")

	// THEN
	assert.EqualError(t, err, "token signature is invalid: signature is invalid")
}

func TestWebSocketToken_InvalidEmptyToken(t *testing.T) {
	// GIVEN
	wt := setup(t, "any-secret")

	// WHEN
	_, _, err := wt.verify("", "any-url", "any-origin")

	// THEN
	assert.EqualError(t, err, "token is malformed: token contains an invalid number of segments")
}

func setup(t *testing.T, secret string) webSocketToken {
	v, err := protovalidate.New()
	require.NoError(t, err)
	wt := webSocketToken{
		validator:        v,
		jwtSigningMethod: jwttool.SigningMethodHS3_512,
		jwtSecret:        []byte(secret),
	}
	return wt
}
