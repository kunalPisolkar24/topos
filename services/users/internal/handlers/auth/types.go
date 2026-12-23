package auth

import (
	"connectrpc.com/connect"
	authv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	Empty                      = emptypb.Empty
	Request[T any]             = connect.Request[T]
	Response[T any]            = connect.Response[T]
	AuthSession                = authv1.AuthSession
	LoginRequest               = authv1.LoginRequest
	RegisterRequest            = authv1.RegisterRequest
	CleanupRequest             = userv1.CleanupRequest
	CleanupResponse            = userv1.CleanupResponse
	GetMeRequest               = userv1.GetMeRequest
	GetUsageRequest            = userv1.GetUsageRequest
	LinkOAuthAccountRequest    = userv1.LinkOAuthAccountRequest
	LinkedAccount              = userv1.LinkedAccount
	ListLinkedAccountsRequest  = userv1.ListLinkedAccountsRequest
	ListLinkedAccountsResponse = userv1.ListLinkedAccountsResponse
	ListSessionsRequest        = userv1.ListSessionsRequest
	ListSessionsResponse       = userv1.ListSessionsResponse
	LogoutAllRequest           = userv1.LogoutAllRequest
	LogoutRequest              = userv1.LogoutRequest
	OAuthProvider              = userv1.OAuthProvider
	OAuthSignInRequest         = userv1.OAuthSignInRequest
	RevokeSessionRequest       = userv1.RevokeSessionRequest
	Session                    = userv1.Session
	UpdateProfileRequest       = userv1.UpdateProfileRequest
	Usage                      = userv1.Usage
	User                       = userv1.User
)
