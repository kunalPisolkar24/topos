package auth

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type userIDContextKey struct{}
type sessionIDContextKey struct{}
type headerContextKey struct{}
type remoteAddrContextKey struct{}

func UserIDFrom(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(uuid.UUID)
	return userID, ok
}

func SessionIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(sessionIDContextKey{}).(uuid.UUID)
	return id, ok
}

// WithRequestContext carries the HTTP header and peer address into a
// context that outlives the Gin handler (the GraphQL field middleware).
func WithRequestContext(ctx context.Context, header http.Header, remoteAddr string) context.Context {
	ctx = context.WithValue(ctx, headerContextKey{}, header)
	return context.WithValue(ctx, remoteAddrContextKey{}, remoteAddr)
}

func HeaderFrom(ctx context.Context) http.Header {
	header, _ := ctx.Value(headerContextKey{}).(http.Header)
	return header
}

func RemoteAddrFrom(ctx context.Context) string {
	addr, _ := ctx.Value(remoteAddrContextKey{}).(string)
	return addr
}

// HeaderMiddleware stores the request header and peer address on the
// context for the GraphQL field middleware that runs after Gin.
func HeaderMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := WithRequestContext(c.Request.Context(), c.Request.Header, c.Request.RemoteAddr)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
