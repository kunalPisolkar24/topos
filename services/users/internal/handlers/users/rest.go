package users

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/dto"
	authmw "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

// REST holds the plain-HTTP user handlers that stay off GraphQL.
type REST struct {
	users usersvc.UserService
}

func NewREST(users usersvc.UserService) *REST {
	return &REST{users: users}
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
	c.JSON(http.StatusOK, dto.FromUser(user))
}
