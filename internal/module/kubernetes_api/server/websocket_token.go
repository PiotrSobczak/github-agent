package server

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/module/kubernetes_api/rpc"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/prototool"
)

const (
	webSocketTokenRequestParamName = "kas-websocket-token-request" //nolint:gosec
)

type webSocketToken struct {
	validator        prototool.Validator
	jwtSigningMethod jwt.SigningMethod
	jwtSecret        []byte
}

func (t *webSocketToken) generate(url string, origin string, agentID int64, impConfig *rpc.ImpersonationConfig) (string, error) {
	now := time.Now()
	claims := &rpc.WebSocketTokenClaims{
		// Registered Claims
		RegisteredClaimIssuer:    api.JWTKAS,
		RegisteredClaimSubject:   url,
		RegisteredClaimAudience:  []string{origin},
		RegisteredClaimExpiresAt: now.Add(5 * time.Second).Unix(),
		RegisteredClaimNotBefore: now.Add(-5 * time.Second).Unix(),
		RegisteredClaimIssuedAt:  now.Unix(),

		// Private Claims
		AgentId:             agentID,
		ImpersonationConfig: impConfig,
	}
	token, err := jwt.NewWithClaims(t.jwtSigningMethod, claims).SignedString(t.jwtSecret)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (t *webSocketToken) verify(token string, url string, origin string) (int64 /* agent id */, *rpc.ImpersonationConfig, error) {
	claims := &rpc.ValidatingWebSocketTokenClaims{Validator: t.validator}
	_, err := jwt.ParseWithClaims(
		token,
		claims,
		func(*jwt.Token) (any, error) {
			return t.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{t.jwtSigningMethod.Alg()}),
		jwt.WithIssuer(api.JWTKAS),
		jwt.WithSubject(url),
		jwt.WithAudience(origin),
	)

	if err != nil {
		return 0, nil, err
	}

	return claims.AgentId, claims.ImpersonationConfig, nil
}
