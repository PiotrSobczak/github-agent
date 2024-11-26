package rpc

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/prototool"
	"google.golang.org/protobuf/encoding/protojson"
)

func (x *ImpersonationConfig) GetExtraAsMap() map[string][]string {
	extra := x.GetExtra() // nil-safe
	res := make(map[string][]string, len(extra))
	for _, kv := range extra {
		res[kv.Key] = kv.Val
	}
	return res
}

func (x *ImpersonationConfig) IsEmpty() bool {
	if x == nil {
		return true
	}
	return x.Username == "" && len(x.Groups) == 0 && x.Uid == "" && len(x.Extra) == 0
}

func (c *WebSocketTokenClaims) GetExpirationTime() (*jwt.NumericDate, error) {
	return toJWTNumericDate(c.GetRegisteredClaimExpiresAt()), nil
}

func (c *WebSocketTokenClaims) GetIssuedAt() (*jwt.NumericDate, error) {
	return toJWTNumericDate(c.GetRegisteredClaimIssuedAt()), nil
}

func (c *WebSocketTokenClaims) GetNotBefore() (*jwt.NumericDate, error) {
	return toJWTNumericDate(c.GetRegisteredClaimNotBefore()), nil
}

func (c *WebSocketTokenClaims) GetIssuer() (string, error) {
	return c.GetRegisteredClaimIssuer(), nil
}

func (c *WebSocketTokenClaims) GetSubject() (string, error) {
	return c.GetRegisteredClaimSubject(), nil
}

func (c *WebSocketTokenClaims) GetAudience() (jwt.ClaimStrings, error) {
	return c.GetRegisteredClaimAudience(), nil
}

func toJWTNumericDate(t int64) *jwt.NumericDate {
	return jwt.NewNumericDate(time.Unix(t, 0))
}

func (c *WebSocketTokenClaims) MarshalJSON() ([]byte, error) {
	return protojson.Marshal(c)
}

func (c *WebSocketTokenClaims) UnmarshalJSON(b []byte) error {
	return protojson.Unmarshal(b, c)
}

type ValidatingWebSocketTokenClaims struct {
	WebSocketTokenClaims

	Validator        prototool.Validator
	ValidForEndpoint string
}

func (v *ValidatingWebSocketTokenClaims) Validate() error {
	err := v.Validator.Validate(&v.WebSocketTokenClaims)
	if err != nil {
		return err
	}

	if e := v.GetEndpoint(); e != v.ValidForEndpoint {
		return errors.New("token has invalid endpoint")
	}
	return nil
}
