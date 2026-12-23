package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// Authenticate resolves the X-Session-Id header to a user: the session
// lookup is the cache-aside read every protected operation pays first.
func Authenticate(ctx context.Context, header http.Header, sessions SessionLookup, telemetry observability.Telemetry) (context.Context, error) {
	refuse := func(err error) (context.Context, error) {
		recordAuthRefusal(telemetry, observability.AuthRefusalSession)
		return nil, err
	}
	id, err := SessionID(header)
	if err != nil {
		return refuse(apierrors.ErrUnauthenticated)
	}
	if sessions == nil {
		return refuse(apierrors.ErrUnauthenticated)
	}

	lookup, err := sessions.GetSessionByID(ctx, id)
	if err != nil {
		if errors.Is(err, models.ErrInvalidToken) || errors.Is(err, models.ErrNotFound) {
			return refuse(apierrors.ErrUnauthenticated)
		}
		return nil, err
	}
	if lookup.Session.RevokedAt.Valid || !lookup.Session.ExpiresAt.After(time.Now()) {
		return refuse(apierrors.ErrUnauthenticated)
	}

	ctx = context.WithValue(ctx, userIDContextKey{}, lookup.Session.UserID)
	ctx = context.WithValue(ctx, sessionIDContextKey{}, lookup.Session.ID)
	return ctx, nil
}

// SessionMiddleware authenticates the session header for REST routes.
func SessionMiddleware(sessions SessionLookup, telemetry observability.Telemetry) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, err := Authenticate(c.Request.Context(), c.Request.Header, sessions, telemetry)
		if err != nil {
			apierrors.WriteREST(c.Writer, err)
			c.Abort()
			return
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
