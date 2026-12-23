package sessions

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
)

// REST holds the plain-HTTP session handlers that stay off GraphQL.
type REST struct {
	sessions sessionsvc.SessionService
}

func NewREST(sessions sessionsvc.SessionService) *REST {
	return &REST{sessions: sessions}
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
