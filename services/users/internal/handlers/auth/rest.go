package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	authmw "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

// REST holds the plain-HTTP handlers that stay off GraphQL: the
// high-frequency profile read and the session cleanup sweep.
type REST struct {
	users    usersvc.UserService
	sessions sessionsvc.SessionService
}

func NewREST(users usersvc.UserService, sessions sessionsvc.SessionService) *REST {
	return &REST{users: users, sessions: sessions}
}

// Me returns the authenticated caller's user details.
func (r *REST) Me(c *gin.Context) {
	if r.users == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	userID, ok := authmw.UserIDFrom(c.Request.Context())
	if !ok {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnauthenticated)
		return
	}
	user, err := r.users.GetMe(c.Request.Context(), userID)
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}

// Cleanup deletes one batch of expired sessions.
func (r *REST) Cleanup(c *gin.Context) {
	if r.sessions == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	var req cleanupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrInvalidArgument)
		return
	}
	deleted, err := r.sessions.Cleanup(c.Request.Context(), req.BatchLimit)
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}
