package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type authService struct {
	users         usersrepo.UserRepository
	sessions      sessionsrepo.SessionRepository
	registrations authrepo.RegistrationRepository
	hasher        password.Hasher
	sessionTTL    time.Duration
	locator       geo.Locator
	logger        *zap.Logger
}

func (s *authService) Register(ctx context.Context, in RegisterInput) (AuthSession, error) {
	email, rawPassword, firstName, lastName, client := in.Email, in.Password, in.FirstName, in.LastName, in.Client
	email = normalizeEmail(email)
	username := usersmodels.NormalizeUsername(in.Username)
	if email == "" || rawPassword == "" || len(rawPassword) > password.MaxPasswordBytes || !usersmodels.ValidUsername(username) {
		return AuthSession{}, services.ErrInvalidInput
	}

	hash, err := s.hasher.Hash(rawPassword)
	if err != nil {
		return AuthSession{}, fmt.Errorf("services: hash password: %w", err)
	}

	user := usersmodels.User{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		FirstName:    nullableString(firstName),
		LastName:     nullableString(lastName),
		PasswordHash: sql.NullString{String: hash, Valid: true},
	}
	session, err := newSession(ctx, user.ID, client, s.locator, s.sessionTTL, s.logger)
	if err != nil {
		return AuthSession{}, err
	}
	if err := s.registrations.RegisterUser(ctx, user, session, uuid.New()); err != nil {
		return AuthSession{}, err
	}

	user.PasswordHash = sql.NullString{}
	return AuthSession{SessionID: session.ID, User: user}, nil
}

func (s *authService) Login(ctx context.Context, in LoginInput) (AuthSession, error) {
	email, rawPassword, client := in.Email, in.Password, in.Client
	email = normalizeEmail(email)
	if email == "" || rawPassword == "" || len(rawPassword) > password.MaxPasswordBytes {
		return AuthSession{}, services.ErrInvalidCredentials
	}

	credentials, err := s.users.GetCredentialsByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return AuthSession{}, services.ErrInvalidCredentials
		}
		return AuthSession{}, err
	}
	if credentials.PasswordHash == "" {
		return AuthSession{}, services.ErrInvalidCredentials
	}

	matches, err := s.hasher.Verify(credentials.PasswordHash, rawPassword)
	if err != nil {
		return AuthSession{}, fmt.Errorf("services: verify password: %w", err)
	}
	if !matches {
		return AuthSession{}, services.ErrInvalidCredentials
	}

	user, err := s.users.GetUserByID(ctx, credentials.UserID)
	if err != nil {
		return AuthSession{}, err
	}

	session, err := newSession(ctx, user.ID, client, s.locator, s.sessionTTL, s.logger)
	if err != nil {
		return AuthSession{}, err
	}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return AuthSession{}, err
	}

	return AuthSession{SessionID: session.ID, User: user}, nil
}

func newSession(ctx context.Context, userID uuid.UUID, client sessionsmodels.ClientInfo, locator geo.Locator, sessionTTL time.Duration, logger *zap.Logger) (sessionsmodels.Session, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	location, err := locator.Locate(ctx, client.IPAddress)
	if err != nil {
		observability.FromContext(ctx, logger).Warn("services: geo lookup failed", zap.Error(err))
	}

	return sessionsmodels.Session{
		ID:             uuid.New(),
		UserID:         userID,
		ExpiresAt:      time.Now().UTC().Add(sessionTTL),
		IPAddress:      client.IPAddress,
		UserAgent:      client.UserAgent,
		Browser:        client.Browser,
		BrowserVersion: client.BrowserVersion,
		OS:             client.OS,
		DeviceType:     client.DeviceType,
		CountryCode:    location.CountryCode,
		City:           location.City,
	}, nil
}
