// Package oauth verifies third-party identity proofs with the providers.
package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type Verifier struct {
	googleClientID string
	googleKeys     keyfunc.Keyfunc
	httpClient     *http.Client
	githubUserURL  string
	githubEmailURL string
	logger         *zap.Logger
}

func New(googleClientID string, logger *zap.Logger) (*Verifier, error) {
	return NewWithEndpoints(googleClientID, googleCertsURL, githubUserURL, githubEmailURL, logger)
}

// NewWithEndpoints builds a Verifier against explicit provider endpoints;
// production wires the defaults through New.
func NewWithEndpoints(googleClientID, certsURL, userURL, emailURL string, logger *zap.Logger) (*Verifier, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	if strings.TrimSpace(googleClientID) == "" {
		return nil, fmt.Errorf("oauth: GOOGLE_CLIENT_ID is required")
	}

	keys, err := keyfunc.NewDefaultOverrideCtx(context.Background(), []string{certsURL}, keyfunc.Override{
		HTTPTimeout:     providerTimeout,
		RefreshInterval: time.Hour,
		RefreshErrorHandlerFunc: func(string) func(context.Context, error) {
			return func(_ context.Context, err error) {
				logger.Warn("oauth: google jwks refresh failed", zap.Error(err))
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("oauth: google jwks: %w", err)
	}

	return &Verifier{
		googleClientID: googleClientID,
		googleKeys:     keys,
		httpClient:     &http.Client{Timeout: providerTimeout},
		githubUserURL:  userURL,
		githubEmailURL: emailURL,
		logger:         logger,
	}, nil
}

func (v *Verifier) Verify(ctx context.Context, provider authmodels.Provider, credential string) (authmodels.OAuthProfile, error) {
	switch provider {
	case authmodels.ProviderGoogle:
		return v.verifyGoogle(ctx, credential)
	case authmodels.ProviderGitHub:
		return v.verifyGitHub(ctx, credential)
	default:
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: unsupported provider %q", provider)
	}
}

func (v *Verifier) verifyGoogle(ctx context.Context, idToken string) (authmodels.OAuthProfile, error) {
	claims := new(googleClaims)
	_, err := jwt.ParseWithClaims(idToken, claims, v.googleKeys.KeyfuncCtx(ctx), jwt.WithValidMethods([]string{"RS256"}))
	if err != nil {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: parse google id token: %w", err)
	}

	if !slices.Contains([]string{"https://accounts.google.com", "accounts.google.com"}, claims.Issuer) {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: google id token has unexpected issuer")
	}
	if !slices.Contains(claims.Audience, v.googleClientID) {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: google id token has unexpected audience")
	}
	if claims.Subject == "" || claims.Email == "" {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: google id token is missing subject or email")
	}

	return authmodels.OAuthProfile{
		Provider:          authmodels.ProviderGoogle,
		ProviderAccountID: claims.Subject,
		Email:             claims.Email,
		EmailVerified:     claims.EmailVerified,
		FirstName:         claims.GivenName,
		LastName:          claims.FamilyName,
		Name:              claims.Name,
		AvatarURL:         claims.Picture,
	}, nil
}

func (v *Verifier) verifyGitHub(ctx context.Context, accessToken string) (authmodels.OAuthProfile, error) {
	var user githubUser
	if err := v.fetch(ctx, v.githubUserURL, accessToken, &user); err != nil {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: github user: %w", err)
	}
	if user.ID == 0 {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: github user has no id")
	}

	var emails []githubEmail
	if err := v.fetch(ctx, v.githubEmailURL, accessToken, &emails); err != nil {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: github emails: %w", err)
	}
	email := ""
	for _, candidate := range emails {
		if candidate.Primary && candidate.Verified {
			email = candidate.Email
			break
		}
	}
	if email == "" {
		return authmodels.OAuthProfile{}, fmt.Errorf("oauth: github has no primary verified email")
	}

	firstName, lastName, _ := strings.Cut(user.Name, " ")
	if firstName == "" {
		firstName = user.Login
	}

	return authmodels.OAuthProfile{
		Provider:          authmodels.ProviderGitHub,
		ProviderAccountID: strconv.FormatInt(user.ID, 10),
		Email:             email,
		EmailVerified:     true,
		FirstName:         firstName,
		LastName:          lastName,
		Name:              user.Name,
		AvatarURL:         user.AvatarURL,
		Username:          user.Login,
	}, nil
}

func (v *Verifier) fetch(ctx context.Context, url, accessToken string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "detectai-users")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxProviderBody)).Decode(target)
}
