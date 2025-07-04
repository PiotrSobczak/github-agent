package api

import (
	"context"
	"net/http"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/api"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v18/internal/gitlab"
)

const (
	AuthorizeProxyUserAPIPath = "/api/v4/internal/kubernetes/authorize_proxy_user"

	SessionCookieAccessType       AccessType = "session_cookie"
	PersonalAccessTokenAccessType AccessType = "personal_access_token"
)

// AccessType represents the type of the access key when authorizing proxy users.
// These values must match the possible values accepted by the Rails API and
// the ones from api.proto of this package. See AuthorizeProxyUserRequest message.
type AccessType string

func AuthorizeProxyUser(ctx context.Context, client gitlab.ClientInterface, agentKey api.AgentKey, accessType AccessType, accessKey, csrfToken string, opts ...gitlab.DoOption) (*AuthorizeProxyUserResponse, error) {
	auth := &AuthorizeProxyUserResponse{}
	err := client.Do(ctx,
		joinOpts(opts,
			gitlab.WithMethod(http.MethodPost),
			gitlab.WithPath(AuthorizeProxyUserAPIPath),
			gitlab.WithJWT(true),
			gitlab.WithProtoJSONRequestBody(&AuthorizeProxyUserRequest{
				AgentId:    agentKey.ID,
				AccessType: string(accessType),
				AccessKey:  accessKey,
				CsrfToken:  csrfToken,
			}),
			gitlab.WithResponseHandler(gitlab.ProtoJSONResponseHandlerWithStructuredErrReason(auth)),
		)...,
	)
	if err != nil {
		return nil, err
	}
	return auth, nil
}
