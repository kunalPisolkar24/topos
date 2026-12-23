// Package auth implements the auth and user Connect service surfaces.
package auth

import (
	"context"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	client "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/client"

	"connectrpc.com/connect"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
)

type AuthHandler struct {
	auth  services.AuthService
	oauth services.OAuthService
}

var _ authconnect.AuthServiceHandler = (*AuthHandler)(nil)

func NewAuth(deps Dependencies) *AuthHandler {
	return &AuthHandler{auth: deps.Auth, oauth: deps.OAuth}
}

func (a *AuthHandler) Register(ctx context.Context, req *Request[RegisterRequest]) (*Response[AuthSession], error) {
	if a.auth == nil {
		return nil, apierrors.Unimplemented()
	}
	msg := req.Msg
	session, err := a.auth.Register(ctx, services.RegisterInput{Email: msg.GetEmail(), Password: msg.GetPassword(), Username: msg.GetUsername(), FirstName: msg.GetFirstName(), LastName: msg.GetLastName(), Client: client.ClientInfoFrom(ctx)})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(authSessionProto(session)), nil
}

func (a *AuthHandler) Login(ctx context.Context, req *Request[LoginRequest]) (*Response[AuthSession], error) {
	if a.auth == nil {
		return nil, apierrors.Unimplemented()
	}
	session, err := a.auth.Login(ctx, services.LoginInput{Email: req.Msg.GetEmail(), Password: req.Msg.GetPassword(), Client: client.ClientInfoFrom(ctx)})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(authSessionProto(session)), nil
}

func (a *AuthHandler) OAuthSignIn(ctx context.Context, req *Request[OAuthSignInRequest]) (*Response[AuthSession], error) {
	if a.oauth == nil {
		return nil, apierrors.Unimplemented()
	}

	provider, credential, err := oauthInput(req.Msg)
	if err != nil {
		return nil, err
	}
	session, err := a.oauth.SignIn(ctx, services.SignInInput{Provider: provider, Credential: credential, Client: client.ClientInfoFrom(ctx)})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(authSessionProto(session)), nil
}

func oauthInput(req *OAuthSignInRequest) (authmodels.Provider, string, error) {
	if req == nil {
		return "", "", connect.NewError(connect.CodeInvalidArgument, errors.New("invalid argument"))
	}
	return oauthCredential(req.GetProvider(), req.GetIdToken(), req.GetAccessToken())
}

func oauthCredential(provider OAuthProvider, idToken, accessToken string) (authmodels.Provider, string, error) {
	switch provider {
	case OAuthProvider_OAUTH_PROVIDER_GOOGLE:
		if idToken != "" {
			return authmodels.ProviderGoogle, idToken, nil
		}
	case OAuthProvider_OAUTH_PROVIDER_GITHUB:
		if accessToken != "" {
			return authmodels.ProviderGitHub, accessToken, nil
		}
	}
	return "", "", connect.NewError(connect.CodeInvalidArgument, errors.New("invalid argument"))
}
