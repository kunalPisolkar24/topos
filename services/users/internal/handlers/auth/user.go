package auth

import (
	"context"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	authintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

type UserHandler struct {
	users services.UserService
	usage services.UsageService
	oauth services.OAuthService
}

var _ userconnect.UserServiceHandler = (*UserHandler)(nil)

func NewUser(deps UserDependencies) *UserHandler {
	return &UserHandler{users: deps.Users, usage: deps.Usage, oauth: deps.OAuth}
}

func (u *UserHandler) GetUsage(ctx context.Context, req *Request[GetUsageRequest]) (*Response[Usage], error) {
	if u.usage == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	view, err := u.usage.Usage(ctx, userID)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(usageProto(view)), nil
}

func (u *UserHandler) GetMe(ctx context.Context, req *Request[GetMeRequest]) (*Response[User], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	user, err := u.users.GetMe(ctx, userID)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(userProto(user)), nil
}

func (u *UserHandler) Logout(ctx context.Context, req *Request[LogoutRequest]) (*Response[Empty], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	id, err := authintercept.SessionID(req.Header())
	if err != nil {
		return nil, err
	}
	if err := u.users.Logout(ctx, userID, id); err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&Empty{}), nil
}

func (u *UserHandler) LogoutAll(ctx context.Context, req *Request[LogoutAllRequest]) (*Response[Empty], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	if err := u.users.LogoutAll(ctx, userID); err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&Empty{}), nil
}

func (u *UserHandler) ListSessions(ctx context.Context, req *Request[ListSessionsRequest]) (*Response[ListSessionsResponse], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	currentID, _ := authintercept.SessionID(req.Header())
	sessions, err := u.users.ListSessions(ctx, userID, currentID)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	items := make([]*Session, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, sessionProto(session, currentID))
	}
	return connect.NewResponse(&ListSessionsResponse{Sessions: items}), nil
}

func (u *UserHandler) RevokeSession(ctx context.Context, req *Request[RevokeSessionRequest]) (*Response[Empty], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	id, err := uuid.Parse(req.Msg.GetSessionId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid session id"))
	}
	if err := u.users.RevokeSession(ctx, userID, id); err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&Empty{}), nil
}

func (u *UserHandler) UpdateProfile(ctx context.Context, req *Request[UpdateProfileRequest]) (*Response[User], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	user, err := u.users.UpdateProfile(ctx, userID, req.Msg.GetFirstName(), req.Msg.GetLastName())
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(userProto(user)), nil
}

func (u *UserHandler) ListLinkedAccounts(ctx context.Context, req *Request[ListLinkedAccountsRequest]) (*Response[ListLinkedAccountsResponse], error) {
	if u.oauth == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	linked, err := u.oauth.ListLinkedAccounts(ctx, userID)
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&ListLinkedAccountsResponse{Accounts: linkedAccountsProto(linked)}), nil
}

func (u *UserHandler) LinkOAuthAccount(ctx context.Context, req *Request[LinkOAuthAccountRequest]) (*Response[ListLinkedAccountsResponse], error) {
	if u.oauth == nil {
		return nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return nil, apierrors.Unauthenticated()
	}
	provider, credential, err := oauthCredential(req.Msg.GetProvider(), req.Msg.GetIdToken(), req.Msg.GetAccessToken())
	if err != nil {
		return nil, err
	}
	linked, err := u.oauth.Link(ctx, services.LinkInput{UserID: userID, Provider: provider, Credential: credential})
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&ListLinkedAccountsResponse{Accounts: linkedAccountsProto(linked)}), nil
}

func (u *UserHandler) Cleanup(ctx context.Context, req *Request[CleanupRequest]) (*Response[CleanupResponse], error) {
	if u.users == nil {
		return nil, apierrors.Unimplemented()
	}
	deleted, err := u.users.Cleanup(ctx, int(req.Msg.GetBatchLimit()))
	if err != nil {
		return nil, apierrors.ConnectError(err)
	}
	return connect.NewResponse(&CleanupResponse{Deleted: int32(deleted)}), nil
}
